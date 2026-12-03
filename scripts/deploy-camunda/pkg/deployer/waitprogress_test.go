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
	"strings"
	"sync/atomic"
	"testing"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"scripts/deploy-camunda/pkg/types"
)

func unschedulablePod(name string) corev1.Pod {
	return corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: name, Labels: map[string]string{"app.kubernetes.io/instance": "integration"}},
		Status: corev1.PodStatus{
			Phase: corev1.PodPending,
			Conditions: []corev1.PodCondition{{
				Type: corev1.PodScheduled, Status: corev1.ConditionFalse, Reason: corev1.PodReasonUnschedulable,
				Message: "0/1 nodes are available: 1 node(s) didn't match Pod's node affinity/selector.",
			}},
		},
	}
}

func runningPod(name string, ready bool) corev1.Pod {
	status := corev1.ConditionFalse
	if ready {
		status = corev1.ConditionTrue
	}
	return corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{Name: name},
		Status: corev1.PodStatus{
			Phase:      corev1.PodRunning,
			Conditions: []corev1.PodCondition{{Type: corev1.PodReady, Status: status}},
			ContainerStatuses: []corev1.ContainerStatus{{
				Name: "main", Ready: ready,
				State: corev1.ContainerState{Running: &corev1.ContainerStateRunning{}},
			}},
		},
	}
}

func TestWatchWaitProgressIntervalAndFormat(t *testing.T) {
	t.Parallel()

	clock := time.Date(2026, 12, 3, 12, 0, 0, 0, time.UTC)
	var sleeps []time.Duration
	var lines []string
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	deps := waitProgressDeps{
		list: func(context.Context, string) (*corev1.PodList, error) {
			return podList(runningPod("zeebe-0", true), runningPod("optimize-abc", false), unschedulablePod("elasticsearch-master-0")), nil
		},
		sleep: func(ctx context.Context, d time.Duration) error {
			if len(sleeps) == 3 {
				return errors.New("done")
			}
			sleeps = append(sleeps, d)
			clock = clock.Add(d)
			return ctx.Err()
		},
		now:      func() time.Time { return clock },
		interval: 15 * time.Second,
		emit:     func(line string) { lines = append(lines, line) },
	}
	watchWaitProgress(ctx, deps, "ns", "integration")

	for _, d := range sleeps {
		if d != 15*time.Second {
			t.Errorf("sleep = %s, want 15s", d)
		}
	}
	want := []string{
		`helm wait "integration" 15s: 1/3 pods ready; not ready: elasticsearch-master-0 Pending (Unschedulable), optimize-abc Running 0/1`,
		`helm wait "integration" 30s: 1/3 pods ready; not ready: elasticsearch-master-0 Pending (Unschedulable), optimize-abc Running 0/1`,
		`helm wait "integration" 45s: 1/3 pods ready; not ready: elasticsearch-master-0 Pending (Unschedulable), optimize-abc Running 0/1`,
	}
	if strings.Join(lines, "\n") != strings.Join(want, "\n") {
		t.Errorf("lines:\n%s\nwant:\n%s", strings.Join(lines, "\n"), strings.Join(want, "\n"))
	}
}

func TestFormatWaitProgress(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		pods *corev1.PodList
		want string
	}{
		{"no pods", podList(), `helm wait "r" 1m0s: 0/0 pods ready`},
		{"all ready", podList(runningPod("a", true)), `helm wait "r" 1m0s: 1/1 pods ready`},
		{
			"waiting container",
			podList(waitingPod("p", "c", "img", "ImagePullBackOff", "x", false)),
			`helm wait "r" 1m0s: 0/1 pods ready; not ready: p Pending (ImagePullBackOff)`,
		},
		{
			"truncated",
			podList(runningPod("a", false), runningPod("b", false), runningPod("c", false),
				runningPod("d", false), runningPod("e", false), runningPod("f", false), runningPod("g", false)),
			`helm wait "r" 1m0s: 0/7 pods ready; not ready: a Running 0/1, b Running 0/1, c Running 0/1, d Running 0/1, e Running 0/1, and 2 more`,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := formatWaitProgress("r", time.Minute, tt.pods); got != tt.want {
				t.Errorf("got  %s\nwant %s", got, tt.want)
			}
		})
	}
}

// Without any new flag, an Unschedulable pod with no autoscaler verdict must not
// end the wait early: helm runs until its own timeout and that error is returned.
func TestUpgradeInstallUnschedulableWaitsForHelmTimeout(t *testing.T) {
	origLister := newPodLister
	newPodLister = func(string, string) (podLister, error) {
		return fakeLister{pods: podList(unschedulablePod("elasticsearch-master-0"))}, nil
	}
	defer func() { newPodLister = origLister }()

	origGuard, origProgress := imagePullGuardInterval, waitProgressInterval
	imagePullGuardInterval, waitProgressInterval = time.Millisecond, time.Millisecond
	defer func() { imagePullGuardInterval, waitProgressInterval = origGuard, origProgress }()

	restore := stubHelm(
		func(ctx context.Context, args []string, workDir string) error { return nil },
		func(ctx context.Context, name, url string) error { return nil },
		func(ctx context.Context) error { return nil },
	)
	defer restore()

	var cancelled atomic.Bool
	helmRunCapturing = func(ctx context.Context, args []string, workDir string) (string, error) {
		select {
		case <-ctx.Done():
			cancelled.Store(true)
			return "", errors.New("signal: killed")
		case <-time.After(200 * time.Millisecond):
			return "Error: INSTALLATION FAILED: context deadline exceeded", errors.New("exit status 1")
		}
	}

	err := upgradeInstall(context.Background(), types.Options{
		ReleaseName: "integration",
		ChartPath:   "/charts/camunda-platform-8.10",
		Namespace:   "ns",
		Wait:        true,
		Timeout:     10 * time.Minute,
	})
	if cancelled.Load() {
		t.Fatal("helm wait was cancelled early; default behaviour must wait for the helm timeout")
	}
	if err == nil || !strings.Contains(err.Error(), "exit status 1") {
		t.Fatalf("want the helm timeout error, got %v", err)
	}
}
