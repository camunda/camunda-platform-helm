// Copyright 2026 Camunda Services GmbH
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//      http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package deployer

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"scripts/camunda-core/pkg/helm"
	"scripts/camunda-core/pkg/kube"
	"scripts/camunda-core/pkg/logging"
	"scripts/deploy-camunda/pkg/types"
	"sort"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"
	"gopkg.in/yaml.v3"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
)

// Package-level function variables for helm operations. These default to the
// real implementations but can be swapped in tests to avoid shelling out to
// the helm binary.
var (
	helmRunCapturing = helm.RunCaptureStderr
	helmRepoAdd      = helm.RepoAdd
	helmRepoUpdate   = helm.RepoUpdate
	helmWaitFlag     = helm.WaitFlag
)

// helmUpgradeRetryDelay is the wait between retry attempts for transient API-server errors.
// Exposed as a var so tests can set it to zero without sleeping.
var helmUpgradeRetryDelay = 10 * time.Second

// helmRunWithRetry calls helmRunCapturing and retries once when helm reports a transient
// Kubernetes API-server error (e.g. 500 during pre-flight resource lookup).
// helm upgrade --install is idempotent, so retrying is always safe. We only retry on
// transient stderr patterns to avoid doubling the helm --timeout on genuine failures.
func helmRunWithRetry(ctx context.Context, args []string) (string, error) {
	for attempt := 1; attempt <= 2; attempt++ {
		stderr, err := helmRunCapturing(ctx, args, "")
		if err == nil {
			return stderr, nil
		}
		if attempt == 1 && helm.IsTransientHelmError(stderr) {
			logging.Logger.Warn().
				Err(err).
				Dur("retryDelay", helmUpgradeRetryDelay).
				Msg("helm upgrade --install hit a transient error, retrying")
			select {
			case <-ctx.Done():
				return stderr, err
			case <-time.After(helmUpgradeRetryDelay):
			}
			continue
		}
		return stderr, err
	}
	// unreachable
	return "", nil
}

// HelmError is a structured error for helm command failures that separates
// the high-level failure reason from the full command details. This allows
// consumers to display a short summary or the full details as needed.
type HelmError struct {
	// Reason is a short description of what failed (e.g. "helm upgrade --install failed")
	Reason string
	// Command is the full helm command that was executed
	Command string
	// Cause is the underlying error (e.g. exit status 1)
	Cause error
}

func (e *HelmError) Error() string {
	return fmt.Sprintf("%s: %v", e.Reason, e.Cause)
}

func (e *HelmError) Unwrap() error {
	return e.Cause
}

// ShortCommand returns the command with long file paths shortened to just their
// base filenames for readability. Full paths in -f values file args and chart
// paths are replaced with just the filename.
func (e *HelmError) ShortCommand() string {
	return shortenPaths(e.Command)
}

// shortenPaths replaces long absolute/relative file paths with just basenames.
// It handles both -f <path> patterns and standalone long paths.
func shortenPaths(cmd string) string {
	parts := strings.Fields(cmd)
	for i := range parts {
		// Shorten -f value file paths
		if i > 0 && parts[i-1] == "-f" && len(parts[i]) > 0 && (parts[i][0] == '/' || strings.Contains(parts[i], "/")) {
			parts[i] = filepath.Base(parts[i])
			continue
		}
		// Shorten chart path arguments (absolute paths that aren't flags)
		if len(parts[i]) > 0 && parts[i][0] == '/' && !strings.HasPrefix(parts[i], "--") && strings.Contains(parts[i], "/") {
			parts[i] = filepath.Base(parts[i])
		}
	}
	return strings.Join(parts, " ")
}

// upgradeInstall builds and executes helm upgrade --install with deployer's opinionated policies
func upgradeInstall(ctx context.Context, o types.Options) error {
	var args []string
	if o.Chart != "" {
		args = []string{
			"upgrade", "--install",
			o.ReleaseName,
			o.Chart,
			"-n", o.Namespace,
		}
	} else {
		args = []string{
			"upgrade", "--install",
			o.ReleaseName,
			filepath.Clean(o.ChartPath),
			"-n", o.Namespace,
		}
	}

	// When using a repository chart name, allow pinning the chart version
	if o.Chart != "" && strings.TrimSpace(o.Version) != "" {
		args = append(args, "--version", o.Version)
	}

	// Deployer policy: always create namespace
	args = append(args, "--create-namespace")

	// Kubernetes connection
	args = append(args, composeKubeArgs(o.Kubeconfig, o.KubeContext)...)

	// Deployment behavior
	if o.Wait {
		args = append(args, helmWaitFlag(ctx))
	}
	if o.Atomic {
		args = append(args, "--atomic")
	}
	if o.Timeout > 0 {
		args = append(args, "--timeout", fmt.Sprintf("%ds", int(o.Timeout.Seconds())))
	}

	args = appendHelmValueArgs(args, o)

	runCtx, guard := guardedContext(ctx, o, o.ReleaseName, o.Wait)
	defer func() { _ = guard.Stop() }()
	stopProgress := startWaitProgress(runCtx, o, o.ReleaseName, o.Wait)
	defer stopProgress()

	stderr, runErr := helmRunWithRetry(runCtx, args)
	stopProgress()
	if runErr != nil {
		return &HelmError{
			Reason:  guardedReason("helm upgrade --install failed", guard),
			Command: "helm " + formatArgs(args),
			Cause:   guardedCause(runErr, guard, o, o.ReleaseName, (o.Wait || o.Atomic) && helmWaitTimedOut(stderr)),
		}
	}
	return nil
}

// guardedContext starts the image pull guard for a waiting Helm run, or returns
// the context untouched with a no-op guard when the run does not wait (nothing
// to abort) or the guard is disabled.
func guardedContext(ctx context.Context, o types.Options, release string, waits bool) (context.Context, *imagePullGuard) {
	if !waits || !imagePullGuardEnabled() {
		return ctx, noopImagePullGuard()
	}
	return startImagePullGuard(ctx, o, release)
}

// guardedReason replaces the generic failure reason when the guard is what ended
// the run, so the error names the actual problem instead of the Helm exit.
func guardedReason(defaultReason string, guard *imagePullGuard) string {
	if failure := guard.Stop(); failure != nil {
		return failure.abortReason()
	}
	return defaultReason
}

// guardedCause substitutes the observed terminal pod failure for the Helm
// process error. Cancelling the context kills helm, so runErr would otherwise
// read "signal: killed", which explains nothing.
func guardedCause(runErr error, guard *imagePullGuard, o types.Options, release string, readinessTimeout bool) error {
	if failure := guard.Stop(); failure != nil {
		return failure
	}
	if readinessTimeout {
		if summary := collectReadinessSummary(o, release); summary != "" {
			return fmt.Errorf("%w; %s", runErr, summary)
		}
	}
	return runErr
}

func helmWaitTimedOut(stderr string) bool {
	for line := range strings.SplitSeq(stderr, "\n") {
		message, found := strings.CutPrefix(strings.TrimSpace(line), "Error: ")
		if !found {
			continue
		}
		message = strings.TrimPrefix(message, "UPGRADE FAILED: ")
		message = strings.TrimPrefix(message, "INSTALLATION FAILED: ")
		if strings.HasPrefix(message, "release ") {
			if _, cause, found := strings.Cut(message, "due to atomic being set: "); found {
				message = cause
			}
		}
		if message == context.DeadlineExceeded.Error() || message == "timed out waiting for the condition" {
			return true
		}
	}
	return false
}

type readinessClient interface {
	podLister
	ListEvents(context.Context, string) (*corev1.EventList, error)
}

var newReadinessClient = func(kubeconfig, kubeContext string) (readinessClient, error) {
	return kube.NewClient(kubeconfig, kubeContext)
}

func podReleaseName(pod corev1.Pod) string {
	if instance := pod.Labels["app.kubernetes.io/instance"]; instance != "" {
		return instance
	}
	return pod.Labels["release"]
}

func collectReadinessSummary(o types.Options, release string) string {
	if o.Namespace == "" || release == "" {
		return ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	client, err := newReadinessClient(o.Kubeconfig, o.KubeContext)
	if err != nil {
		return ""
	}
	pods, err := client.ListPods(ctx, o.Namespace)
	if err != nil || pods == nil {
		return ""
	}
	var unready []corev1.Pod
	for _, pod := range pods.Items {
		if podReleaseName(pod) != release || pod.DeletionTimestamp != nil || pod.Status.Phase != corev1.PodRunning {
			continue
		}
		for _, container := range pod.Status.ContainerStatuses {
			if container.State.Running != nil && !container.Ready {
				unready = append(unready, pod)
				break
			}
		}
	}
	if len(unready) == 0 {
		return ""
	}
	events, err := client.ListEvents(ctx, o.Namespace)
	if err != nil {
		events = nil
	}
	var details []string
	for _, pod := range unready {
		for _, container := range pod.Status.ContainerStatuses {
			if container.State.Running == nil || container.Ready {
				continue
			}
			detail := fmt.Sprintf("pod %q container %q: Running, Ready=false, restarts=%d",
				pod.Name, container.Name, container.RestartCount)
			if lastReadinessFailure(pod, container, events) != "" {
				detail += ", last probe failure: readiness probe failed (reason=Unhealthy)"
			}
			details = append(details, detail)
		}
	}
	sort.Strings(details)
	if len(details) > 5 {
		details = append(details[:5], fmt.Sprintf("and %d more unready containers", len(details)-5))
	}
	return fmt.Sprintf("release %q in namespace %q still not ready: %s", release, o.Namespace, strings.Join(details, "; "))
}

func lastReadinessFailure(pod corev1.Pod, container corev1.ContainerStatus, events *corev1.EventList) string {
	if events == nil || pod.UID == "" {
		return ""
	}
	var latest time.Time
	var message string
	for _, event := range events.Items {
		if event.InvolvedObject.UID != pod.UID || event.InvolvedObject.Kind != "Pod" ||
			event.InvolvedObject.FieldPath != "spec.containers{"+container.Name+"}" ||
			event.Reason != "Unhealthy" || !strings.HasPrefix(event.Message, "Readiness probe failed:") {
			continue
		}
		observed := event.LastTimestamp.Time
		if event.EventTime.After(observed) {
			observed = event.EventTime.Time
		}
		if event.Series != nil && event.Series.LastObservedTime.After(observed) {
			observed = event.Series.LastObservedTime.Time
		}
		if observed.After(latest) && !observed.Before(container.State.Running.StartedAt.Time) {
			latest, message = observed, event.Message
		}
	}
	return message
}

func appendHelmValueArgs(args []string, o types.Options) []string {
	if o.IngressHost != "" {
		args = append(args, "--set", "global.ingress.host="+o.IngressHost)
	}
	if o.PostRendererPath != "" {
		args = append(args, "--post-renderer", o.PostRendererPath)
	}
	for _, valueFile := range o.ValuesFiles {
		args = append(args, "-f", valueFile)
	}
	keys := make([]string, 0, len(o.SetPairs))
	for key := range o.SetPairs {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		args = append(args, "--set", fmt.Sprintf("%s=%s", key, o.SetPairs[key]))
	}
	return append(args, o.ExtraArgs...)
}

// composeKubeArgs builds kubeconfig and context arguments
func composeKubeArgs(kubeconfig, context string) []string {
	var args []string
	if kubeconfig != "" {
		args = append(args, "--kubeconfig", kubeconfig)
	}
	if context != "" {
		args = append(args, "--kube-context", context)
	}
	return args
}

// formatArgs formats command arguments for error messages, escaping special characters
func formatArgs(args []string) string {
	var parts []string
	for _, arg := range args {
		// If arg contains spaces or special chars, quote it
		if strings.ContainsAny(arg, " \t\n\"'") {
			parts = append(parts, fmt.Sprintf("%q", arg))
		} else {
			parts = append(parts, arg)
		}
	}
	return strings.Join(parts, " ")
}

// companionRepoMu serializes helm repo add/update — those commands rewrite the
// shared repositories.yaml and must not run concurrently.
var companionRepoMu sync.Mutex

// companionStorageClassPaths maps a companion release name to the Helm value
// that sets the storage class on its claim template.
var companionStorageClassPaths = map[string]string{
	"elasticsearch": "volumeClaimTemplate.storageClassName",
	"keycloak":      "postgresql.storage.storageClassName",
	"postgresql":    "persistence.storageClass",
}

func keycloakPostgresqlStorageMinimum(valuesFile string) (string, error) {
	var values struct {
		Postgresql struct {
			Storage struct {
				Size string `yaml:"size"`
			} `yaml:"storage"`
		} `yaml:"postgresql"`
	}
	if valuesFile != "" {
		content, err := os.ReadFile(valuesFile)
		if err != nil {
			return "", fmt.Errorf("read keycloak companion values: %w", err)
		}
		if err := yaml.Unmarshal(content, &values); err != nil {
			return "", fmt.Errorf("parse keycloak companion values: %w", err)
		}
	}
	minimum := resource.MustParse("4Gi")
	if values.Postgresql.Storage.Size != "" {
		requested, err := resource.ParseQuantity(values.Postgresql.Storage.Size)
		if err != nil {
			return "", fmt.Errorf("parse keycloak postgresql storage size: %w", err)
		}
		if requested.Cmp(minimum) >= 0 {
			return "", nil
		}
	}
	return minimum.String(), nil
}

// deployCompanionCharts deploys all configured companion charts concurrently,
// blocking until every companion is ready or the first failure cancels the rest.
// Returns the first error encountered; nil means all companions are up.
func deployCompanionCharts(ctx context.Context, o types.Options) error {
	g, gCtx := errgroup.WithContext(ctx)
	for i, cc := range o.CompanionCharts {
		g.Go(func() error {
			logging.Logger.Info().
				Str("chart", cc.ChartRef).
				Str("version", cc.Version).
				Str("release", cc.ReleaseName).
				Str("namespace", o.Namespace).
				Msg("Deploying companion chart")
			if err := deployCompanionChart(gCtx, cc, o); err != nil {
				return fmt.Errorf("companion chart [%d] %q failed: %w", i, cc.ReleaseName, err)
			}
			return nil
		})
	}
	return g.Wait()
}

// deployCompanionChart deploys a single companion chart as its own Helm release
// in the same namespace as the main Camunda chart. It uses helm upgrade --install
// with --wait to ensure the chart is fully ready before returning.
func deployCompanionChart(ctx context.Context, cc types.CompanionChart, o types.Options) error {
	// Ensure the Helm repo is registered when a repo-style chart ref is used.
	if cc.RepoName != "" && cc.RepoURL != "" {
		err := func() error {
			companionRepoMu.Lock()
			defer companionRepoMu.Unlock()
			if err := helmRepoAdd(ctx, cc.RepoName, cc.RepoURL); err != nil {
				return fmt.Errorf("companion chart %q: repo add failed: %w", cc.ReleaseName, err)
			}
			if err := helmRepoUpdate(ctx); err != nil {
				return fmt.Errorf("companion chart %q: repo update failed: %w", cc.ReleaseName, err)
			}
			return nil
		}()
		if err != nil {
			return err
		}
	}

	args := []string{
		"upgrade", "--install",
		cc.ReleaseName,
		cc.ChartRef,
		"-n", o.Namespace,
		"--create-namespace",
		helmWaitFlag(ctx),
	}

	// Pin chart version (required for remote charts)
	if cc.Version != "" {
		args = append(args, "--version", cc.Version)
	}

	// Use the same timeout as the main deployment
	if o.Timeout > 0 {
		args = append(args, "--timeout", fmt.Sprintf("%ds", int(o.Timeout.Seconds())))
	}

	// Kubernetes connection
	args = append(args, composeKubeArgs(o.Kubeconfig, o.KubeContext)...)

	// Values file (optional)
	if cc.ValuesFile != "" {
		args = append(args, "-f", cc.ValuesFile)
	}

	if len(o.CompanionNodeSelector) > 0 {
		b, err := json.Marshal(o.CompanionNodeSelector)
		if err != nil {
			return &HelmError{
				Reason:  fmt.Sprintf("companion chart %q: marshal nodeSelector", cc.ReleaseName),
				Command: "json.Marshal(CompanionNodeSelector)",
				Cause:   err,
			}
		}
		args = append(args, "--set-json", "nodeSelector="+string(b))
	}
	if len(o.CompanionTolerations) > 0 {
		b, err := json.Marshal(o.CompanionTolerations)
		if err != nil {
			return &HelmError{
				Reason:  fmt.Sprintf("companion chart %q: marshal tolerations", cc.ReleaseName),
				Command: "json.Marshal(CompanionTolerations)",
				Cause:   err,
			}
		}
		args = append(args, "--set-json", "tolerations="+string(b))
	}
	if path, ok := companionStorageClassPaths[cc.ReleaseName]; ok && o.CompanionStorageClass != "" {
		args = append(args, "--set", path+"="+o.CompanionStorageClass)
	}
	if cc.ReleaseName == "keycloak" && o.CompanionStorageClass == "hyperdisk-balanced" {
		minimum, err := keycloakPostgresqlStorageMinimum(cc.ValuesFile)
		if err != nil {
			return &HelmError{Reason: "resolve keycloak postgresql storage minimum", Cause: err}
		}
		if minimum != "" {
			args = append(args, "--set", "postgresql.storage.size="+minimum)
		}
	}

	// Companion charts always pass --wait (see the args above), independently of o.Wait.
	runCtx, guard := guardedContext(ctx, o, cc.ReleaseName, true)
	defer func() { _ = guard.Stop() }()
	stopProgress := startWaitProgress(runCtx, o, cc.ReleaseName, true)
	defer stopProgress()

	stderr, runErr := helmRunWithRetry(runCtx, args)
	stopProgress()
	if runErr == nil {
		return nil
	}
	return &HelmError{
		Reason: guardedReason(
			fmt.Sprintf("companion chart %q helm upgrade --install failed", cc.ReleaseName), guard),
		Command: "helm " + formatArgs(args),
		Cause:   guardedCause(runErr, guard, o, cc.ReleaseName, helmWaitTimedOut(stderr)),
	}
}
