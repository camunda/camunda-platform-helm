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
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	corev1 "k8s.io/api/core/v1"

	"scripts/camunda-core/pkg/kube"
	"scripts/camunda-core/pkg/logging"
	"scripts/deploy-camunda/pkg/types"
)

const (
	// imagePullGuardEnvVar disables the guard when set to "off", "false", "0" or
	// "no".
	imagePullGuardEnvVar = "DEPLOY_CAMUNDA_IMAGE_PULL_GUARD"
)

// Vars rather than consts so tests can drive the poll loop without wall-clock
// delay.
var (
	// imagePullGuardInterval is how often pods are polled during the wait.
	imagePullGuardInterval = 15 * time.Second
	// imagePullGuardThreshold is how many consecutive polls must report the same
	// terminal failure before the wait is aborted. Two observations spaced by the
	// interval rule out a snapshot taken mid-reconciliation, at a cost of one
	// extra interval.
	imagePullGuardThreshold = 2
	// unschedulablePolls is how many consecutive polls must report the same
	// Unschedulable pod before --fail-on-unschedulable aborts the wait.
	unschedulablePolls = 4
)

// newPodLister builds the pod source used by the guard. It is a package-level
// variable so tests can inject a fake without a cluster.
var newPodLister = func(kubeconfig, kubeContext string) (podLister, error) {
	return kube.NewClient(kubeconfig, kubeContext)
}

// podLister is the slice of the Kubernetes client the guard depends on.
type podLister interface {
	ListPods(ctx context.Context, namespace string) (*corev1.PodList, error)
	ListEvents(ctx context.Context, namespace string) (*corev1.EventList, error)
}

// ImagePullFailure is a container image that the registry will not serve.
type ImagePullFailure struct {
	Pod       string
	Container string
	Image     string
	// Reason is the kubelet waiting reason (ErrImagePull, ImagePullBackOff).
	Reason string
	// Message is the kubelet waiting message, which carries the registry error.
	Message string
}

func (f *ImagePullFailure) Error() string {
	return fmt.Sprintf(
		"image %q for container %q in pod %q cannot be pulled and will not become available (%s): %s",
		f.Image, f.Container, f.Pod, f.Reason, f.Message,
	)
}

// streakKey identifies the failure across polls so repeat observations of the
// same unresolvable image can be counted.
func (f *ImagePullFailure) streakKey() string {
	return f.Pod + "/" + f.Container + "/" + f.Image
}

// abortReason replaces the generic Helm failure reason.
func (f *ImagePullFailure) abortReason() string {
	return "helm upgrade --install aborted early: unresolvable container image"
}

// terminalPullReasons are the kubelet waiting reasons that *may* denote an
// unresolvable image. They are necessary but not sufficient — kubelet also uses
// them for registry throttling and for auth failures — so a message match is
// required as well.
var terminalPullReasons = map[string]bool{
	"ErrImagePull":     true,
	"ImagePullBackOff": true,
}

// terminalPullMessages are matched case-insensitively against the kubelet
// waiting message.
var terminalPullMessages = []string{
	"not found",
	"manifest unknown",
	"manifest_unknown",
}

// terminalImagePullFailure reports whether a pod is blocked on an image the
// registry will not serve. Init and app container statuses are both inspected.
func terminalImagePullFailure(pod *corev1.Pod) (*ImagePullFailure, bool) {
	statuses := make([]corev1.ContainerStatus, 0,
		len(pod.Status.InitContainerStatuses)+len(pod.Status.ContainerStatuses))
	statuses = append(statuses, pod.Status.InitContainerStatuses...)
	statuses = append(statuses, pod.Status.ContainerStatuses...)

	for _, cs := range statuses {
		waiting := cs.State.Waiting
		if waiting == nil || !terminalPullReasons[waiting.Reason] {
			continue
		}
		if !matchesTerminalPullMessage(waiting.Message) {
			continue
		}
		return &ImagePullFailure{
			Pod:       pod.Name,
			Container: cs.Name,
			Image:     cs.Image,
			Reason:    waiting.Reason,
			Message:   strings.TrimSpace(waiting.Message),
		}, true
	}
	return nil, false
}

func matchesTerminalPullMessage(message string) bool {
	lower := strings.ToLower(message)
	for _, m := range terminalPullMessages {
		if strings.Contains(lower, m) {
			return true
		}
	}
	return false
}

// imagePullGuardEnabled reports whether the guard should run.
func imagePullGuardEnabled() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(imagePullGuardEnvVar))) {
	case "off", "false", "0", "no":
		return false
	default:
		return true
	}
}

// imagePullGuard aborts an in-flight Helm wait when a pod reaches a terminal
// state that the wait can never recover from.
type imagePullGuard struct {
	cancel context.CancelFunc
	done   chan struct{}

	mu      sync.Mutex
	failure terminalPodFailure
}

// startImagePullGuard derives a cancellable context for the Helm run and starts
// watching pods in the release namespace. The returned context is cancelled once
// a terminal pod failure is confirmed, which kills the helm child process. The
// parent context is left untouched.
func startImagePullGuard(ctx context.Context, o types.Options, release string) (context.Context, *imagePullGuard) {
	guardCtx, cancel := context.WithCancel(ctx)
	g := &imagePullGuard{cancel: cancel, done: make(chan struct{})}

	lister, err := newPodLister(o.Kubeconfig, o.KubeContext)
	if err != nil {
		logging.Logger.Debug().Err(err).
			Msg("Image pull guard disabled: could not build a Kubernetes client")
		close(g.done)
		return guardCtx, g
	}

	deps := imagePullWatchDeps{
		list:      releasePods(lister.ListPods, release),
		events:    lister.ListEvents,
		sleep:     sleepCtx,
		interval:  imagePullGuardInterval,
		threshold: imagePullGuardThreshold,
	}
	if o.FailOnUnschedulable {
		deps.unschedulableThreshold = unschedulablePolls
	}
	go func() {
		defer close(g.done)
		failure := watchTerminalImagePull(guardCtx, deps, o.Namespace)
		if failure == nil {
			return
		}
		g.mu.Lock()
		g.failure = failure
		g.mu.Unlock()

		logging.Logger.Error().
			Err(failure).
			Str("reason", failure.abortReason()).
			Msg("Aborting the Helm wait: a pod reached a terminal state")
		cancel()
	}()

	return guardCtx, g
}

// releasePods narrows list to the pods of release. An empty release keeps every
// pod.
func releasePods(list func(context.Context, string) (*corev1.PodList, error), release string) func(context.Context, string) (*corev1.PodList, error) {
	if release == "" {
		return list
	}
	return func(ctx context.Context, namespace string) (*corev1.PodList, error) {
		pods, err := list(ctx, namespace)
		if err != nil || pods == nil {
			return pods, err
		}
		owned := &corev1.PodList{}
		for _, pod := range pods.Items {
			if podReleaseName(pod) == release {
				owned.Items = append(owned.Items, pod)
			}
		}
		return owned, nil
	}
}

// noopImagePullGuard returns a guard that watches nothing and reports no
// failure.
func noopImagePullGuard() *imagePullGuard {
	g := &imagePullGuard{cancel: func() {}, done: make(chan struct{})}
	close(g.done)
	return g
}

// Stop shuts the guard down and reports the terminal failure it observed, if
// any. Idempotent and safe to call concurrently: cancel tolerates repeat calls,
// and the unconditional receive on done orders every caller after the watcher.
func (g *imagePullGuard) Stop() terminalPodFailure {
	g.cancel()
	<-g.done

	g.mu.Lock()
	defer g.mu.Unlock()
	return g.failure
}

// imagePullWatchDeps isolates the watcher from the clock and the cluster.
type imagePullWatchDeps struct {
	list func(ctx context.Context, namespace string) (*corev1.PodList, error)
	// events is optional; without it an Unschedulable pod is never terminal.
	events    func(ctx context.Context, namespace string) (*corev1.EventList, error)
	sleep     func(ctx context.Context, d time.Duration) error
	interval  time.Duration
	threshold int
	// unschedulableThreshold > 0 makes an Unschedulable pod terminal after that
	// many consecutive polls, without an autoscaler refusal.
	unschedulableThreshold int
}

// timedEvidence is implemented by failures whose confirmation needs evidence
// newer than the evidence behind the previous confirmation. A zero time opts out.
type timedEvidence interface {
	evidenceTime() time.Time
}

// watchTerminalImagePull polls until the same terminal failure has been observed
// threshold times in a row, or the context ends. A failed list neither confirms
// nor clears a failure, so it resets the streak.
func watchTerminalImagePull(ctx context.Context, deps imagePullWatchDeps, namespace string) terminalPodFailure {
	if namespace == "" {
		return nil
	}
	threshold := max(deps.threshold, 1)

	var lastKey string
	var lastEvidence time.Time
	streak := 0

	for {
		if err := deps.sleep(ctx, deps.interval); err != nil {
			return nil
		}

		pods, err := deps.list(ctx, namespace)
		if err != nil {
			lastKey, lastEvidence, streak = "", time.Time{}, 0
			continue
		}

		var verdicts map[string]autoscalerVerdict
		if deps.events != nil {
			if events, err := deps.events(ctx, namespace); err == nil {
				verdicts = autoscalerVerdicts(events)
			}
		}

		failure := firstTerminalFailure(pods, verdicts)
		required := threshold
		if failure == nil && deps.unschedulableThreshold > 0 {
			failure = firstStuckUnschedulable(pods, verdicts)
			required = deps.unschedulableThreshold
		}
		if failure == nil {
			lastKey, lastEvidence, streak = "", time.Time{}, 0
			continue
		}

		key := failure.streakKey()
		if key != lastKey {
			lastKey, lastEvidence, streak = key, time.Time{}, 0
		}
		if timed, ok := failure.(timedEvidence); ok {
			if at := timed.evidenceTime(); !at.IsZero() {
				if !at.After(lastEvidence) {
					continue
				}
				lastEvidence = at
			}
		}
		streak++
		if streak >= required {
			return failure
		}
	}
}

// sleepCtx waits for d, or returns early if the context ends.
func sleepCtx(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}
