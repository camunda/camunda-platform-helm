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
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"

	"scripts/deploy-camunda/pkg/types"
)

func TestWatchStuckUnschedulable(t *testing.T) {
	t.Parallel()

	stuck := func(context.Context, string) (*corev1.PodList, error) {
		return podList(scheduledPod("camunda-zeebe-0", corev1.ConditionFalse,
			corev1.PodReasonUnschedulable, unschedulableMessage)), nil
	}
	noEvents := func(context.Context, string) (*corev1.EventList, error) {
		return &corev1.EventList{}, nil
	}

	t.Run("without the flag a verdict-less pod never aborts", func(t *testing.T) {
		t.Parallel()
		deps := imagePullWatchDeps{list: stuck, events: noEvents, sleep: noSleep(20), threshold: 2}
		if got := watchTerminalImagePull(context.Background(), deps, "ns"); got != nil {
			t.Fatalf("expected no abort, got %v", got)
		}
	})

	t.Run("with the flag aborts after the threshold", func(t *testing.T) {
		t.Parallel()
		polls := 0
		deps := imagePullWatchDeps{
			list: func(ctx context.Context, ns string) (*corev1.PodList, error) {
				polls++
				return stuck(ctx, ns)
			},
			events: noEvents, sleep: noSleep(20), threshold: 2, unschedulableThreshold: unschedulablePolls,
		}
		got := watchTerminalImagePull(context.Background(), deps, "ns")
		if got == nil {
			t.Fatal("expected an abort")
		}
		if polls != unschedulablePolls {
			t.Errorf("expected to abort on poll %d, got %d", unschedulablePolls, polls)
		}
	})

	t.Run("with the flag a pending scale-up never aborts", func(t *testing.T) {
		t.Parallel()
		deps := imagePullWatchDeps{
			list: stuck,
			events: func(context.Context, string) (*corev1.EventList, error) {
				return eventList(autoscalerEvent("camunda-zeebe-0", reasonTriggeredScaleUp, scaleUpMessage, 0)), nil
			},
			sleep: noSleep(20), threshold: 2, unschedulableThreshold: unschedulablePolls,
		}
		if got := watchTerminalImagePull(context.Background(), deps, "ns"); got != nil {
			t.Fatalf("expected no abort, got %v", got)
		}
	})

	t.Run("with the flag a pod scheduled before the threshold does not abort", func(t *testing.T) {
		t.Parallel()
		polls := 0
		deps := imagePullWatchDeps{
			list: func(ctx context.Context, ns string) (*corev1.PodList, error) {
				polls++
				if polls == unschedulablePolls {
					return podList(scheduledPod("camunda-zeebe-0", corev1.ConditionTrue, "", "")), nil
				}
				return stuck(ctx, ns)
			},
			events: noEvents, sleep: noSleep(unschedulablePolls + 2), threshold: 2, unschedulableThreshold: unschedulablePolls,
		}
		if got := watchTerminalImagePull(context.Background(), deps, "ns"); got != nil {
			t.Fatalf("expected no abort, got %v", got)
		}
	})
}

func runUnschedulableInstall(t *testing.T, failOnUnschedulable bool) (bool, error) {
	t.Helper()
	stuck := scheduledPod("camunda-zeebe-0", corev1.ConditionFalse,
		corev1.PodReasonUnschedulable, unschedulableMessage)
	stuck.Labels = map[string]string{"app.kubernetes.io/instance": "integration"}

	origLister := newPodLister
	newPodLister = func(string, string) (podLister, error) {
		return fakeLister{pods: podList(stuck)}, nil
	}
	t.Cleanup(func() { newPodLister = origLister })

	origInterval := imagePullGuardInterval
	imagePullGuardInterval = time.Millisecond
	t.Cleanup(func() { imagePullGuardInterval = origInterval })

	restore := stubHelm(
		func(ctx context.Context, args []string, workDir string) error { return nil },
		func(ctx context.Context, name, url string) error { return nil },
		func(ctx context.Context) error { return nil },
	)
	t.Cleanup(restore)

	reachedTimeout := false
	helmRunCapturing = func(ctx context.Context, args []string, workDir string) (string, error) {
		select {
		case <-ctx.Done():
			return "", fmt.Errorf("signal: killed")
		case <-time.After(500 * time.Millisecond):
			reachedTimeout = true
			return "Error: context deadline exceeded", fmt.Errorf("exit status 1")
		}
	}

	err := upgradeInstall(context.Background(), types.Options{
		ReleaseName:         "integration",
		ChartPath:           "/charts/camunda-platform-8.7",
		Namespace:           "ns",
		Wait:                true,
		Timeout:             20 * time.Minute,
		FailOnUnschedulable: failOnUnschedulable,
	})
	return reachedTimeout, err
}

func TestUpgradeInstall_UnschedulableWaitsForHelmTimeoutByDefault(t *testing.T) {
	reachedTimeout, err := runUnschedulableInstall(t, false)
	if err == nil {
		t.Fatal("expected the install to fail")
	}
	if !reachedTimeout {
		t.Fatal("the wait must run to the Helm timeout without --fail-on-unschedulable")
	}
	if _, ok := errors.AsType[*PodFailure](err); ok {
		t.Errorf("no pod failure expected without the flag, got %v", err)
	}
}

func TestUpgradeInstall_FailOnUnschedulableAbortsEarly(t *testing.T) {
	reachedTimeout, err := runUnschedulableInstall(t, true)
	if err == nil {
		t.Fatal("expected the install to fail")
	}
	if reachedTimeout {
		t.Fatal("the guard must abort before the Helm timeout")
	}
	var helmErr *HelmError
	if !errors.As(err, &helmErr) {
		t.Fatalf("expected a *HelmError, got %T", err)
	}
	if !strings.Contains(helmErr.Reason, "cannot be scheduled") {
		t.Errorf("reason should name the real cause, got %q", helmErr.Reason)
	}
	failure, ok := errors.AsType[*PodFailure](err)
	if !ok {
		t.Fatalf("expected a *PodFailure cause, got %v", err)
	}
	if failure.Pod != "camunda-zeebe-0" || failure.Reason != corev1.PodReasonUnschedulable {
		t.Errorf("failure = %+v, want pod camunda-zeebe-0 reason Unschedulable", failure)
	}
	for _, want := range []string{"camunda-zeebe-0", "Unschedulable", "Insufficient cpu"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error should contain %q, got %q", want, err.Error())
		}
	}
}
