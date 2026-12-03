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
	"sort"
	"strings"
	"sync"
	"time"

	corev1 "k8s.io/api/core/v1"

	"scripts/camunda-core/pkg/logging"
	"scripts/deploy-camunda/pkg/types"
)

var waitProgressInterval = 15 * time.Second

const waitProgressMaxPods = 5

type waitProgressDeps struct {
	list     func(ctx context.Context, namespace string) (*corev1.PodList, error)
	sleep    func(ctx context.Context, d time.Duration) error
	now      func() time.Time
	interval time.Duration
	emit     func(line string)
}

// startWaitProgress logs one pod-status line per interval while a waiting Helm
// run is in flight. The returned stop function is idempotent.
func startWaitProgress(ctx context.Context, o types.Options, release string, waits bool) func() {
	if !waits || o.Namespace == "" {
		return func() {}
	}
	lister, err := newPodLister(o.Kubeconfig, o.KubeContext)
	if err != nil {
		logging.Logger.Debug().Err(err).Msg("Helm wait progress disabled: could not build a Kubernetes client")
		return func() {}
	}
	progressCtx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	deps := waitProgressDeps{
		list:     releasePods(lister.ListPods, release),
		sleep:    sleepCtx,
		now:      time.Now,
		interval: waitProgressInterval,
		emit:     func(line string) { logging.Logger.Info().Msg(line) },
	}
	go func() {
		defer close(done)
		watchWaitProgress(progressCtx, deps, o.Namespace, release)
	}()
	var once sync.Once
	return func() {
		once.Do(func() {
			cancel()
			<-done
		})
	}
}

func watchWaitProgress(ctx context.Context, deps waitProgressDeps, namespace, release string) {
	start := deps.now()
	for {
		if err := deps.sleep(ctx, deps.interval); err != nil {
			return
		}
		pods, err := deps.list(ctx, namespace)
		if ctx.Err() != nil {
			return
		}
		elapsed := deps.now().Sub(start).Truncate(time.Second)
		if err != nil {
			deps.emit(fmt.Sprintf("helm wait %q %s: could not list pods: %v", release, elapsed, err))
			continue
		}
		deps.emit(formatWaitProgress(release, elapsed, pods))
	}
}

// formatWaitProgress renders e.g.
// helm wait "integration" 1m30s: 2/4 pods ready; not ready: es-0 Pending (Unschedulable), zeebe-0 Running 0/1
func formatWaitProgress(release string, elapsed time.Duration, pods *corev1.PodList) string {
	var total, ready int
	var notReady []string
	if pods != nil {
		for i := range pods.Items {
			pod := &pods.Items[i]
			if pod.DeletionTimestamp != nil || pod.Status.Phase == corev1.PodSucceeded {
				continue
			}
			total++
			if podReady(pod) {
				ready++
				continue
			}
			notReady = append(notReady, pod.Name+" "+podProgressState(pod))
		}
	}
	line := fmt.Sprintf("helm wait %q %s: %d/%d pods ready", release, elapsed, ready, total)
	if len(notReady) == 0 {
		return line
	}
	sort.Strings(notReady)
	if len(notReady) > waitProgressMaxPods {
		extra := len(notReady) - waitProgressMaxPods
		notReady = append(notReady[:waitProgressMaxPods], fmt.Sprintf("and %d more", extra))
	}
	return line + "; not ready: " + strings.Join(notReady, ", ")
}

func podReady(pod *corev1.Pod) bool {
	for _, c := range pod.Status.Conditions {
		if c.Type == corev1.PodReady {
			return c.Status == corev1.ConditionTrue
		}
	}
	return false
}

func podProgressState(pod *corev1.Pod) string {
	phase := string(pod.Status.Phase)
	if phase == "" {
		phase = string(corev1.PodPending)
	}
	for _, c := range pod.Status.Conditions {
		if c.Type == corev1.PodScheduled && c.Status == corev1.ConditionFalse && c.Reason != "" {
			return phase + " (" + c.Reason + ")"
		}
	}
	statuses := append(append([]corev1.ContainerStatus{}, pod.Status.InitContainerStatuses...), pod.Status.ContainerStatuses...)
	for _, cs := range statuses {
		if cs.State.Waiting != nil && cs.State.Waiting.Reason != "" {
			return phase + " (" + cs.State.Waiting.Reason + ")"
		}
	}
	readyCount := 0
	for _, cs := range pod.Status.ContainerStatuses {
		if cs.Ready {
			readyCount++
		}
	}
	return fmt.Sprintf("%s %d/%d", phase, readyCount, len(pod.Status.ContainerStatuses))
}
