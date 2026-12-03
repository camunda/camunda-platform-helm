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

package cmd

import (
	"context"
	"fmt"
	"io"
	"scripts/camunda-core/pkg/executil"
	"strings"
	"sync"
	"time"
)

const compactTailLines = 20

type commandTail struct {
	mu    sync.Mutex
	lines []string
	total int
}

func (t *commandTail) add(_ string, line string) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.total++
	t.lines = append(t.lines, line)
	if len(t.lines) > compactTailLines {
		t.lines = t.lines[len(t.lines)-compactTailLines:]
	}
}

// runQuietly routes command output from executil into a tail buffer, so only
// a progress line and a result reach w; the tail is printed on failure.
func runQuietly(ctx context.Context, w io.Writer, release, namespace string, run func(context.Context) error) error {
	tail := &commandTail{}
	ctx = executil.ContextWithBuffer(ctx, tail.add)
	fmt.Fprintf(w, "Deploying %s to %s ...\n", release, namespace)
	start := time.Now()
	err := run(ctx)
	elapsed := time.Since(start).Round(time.Second)
	if err == nil {
		fmt.Fprintf(w, "Deploy succeeded in %s (%d lines of command output hidden)\n", elapsed, tail.total)
		return nil
	}
	fmt.Fprintf(w, "Deploy failed after %s: %v\n", elapsed, err)
	if len(tail.lines) > 0 {
		fmt.Fprintf(w, "Last %d lines of command output:\n  %s\n", len(tail.lines), strings.Join(tail.lines, "\n  "))
	}
	return err
}
