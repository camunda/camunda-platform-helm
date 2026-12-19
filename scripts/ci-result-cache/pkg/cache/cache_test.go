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

package cache

import (
	"testing"
	"time"
)

func TestParseDescription(t *testing.T) {
	tests := []struct {
		name    string
		desc    string
		want    Entry
		wantErr bool
	}{
		{
			name: "valid description",
			desc: "hash:abc123def456,ts:1700000000",
			want: Entry{
				Hash:      "abc123def456",
				Timestamp: time.Unix(1700000000, 0),
			},
		},
		{
			name:    "missing hash",
			desc:    "ts:1700000000",
			wantErr: true,
		},
		{
			name:    "invalid timestamp",
			desc:    "hash:abc123,ts:notanumber",
			wantErr: true,
		},
		{
			name: "hash only",
			desc: "hash:abc123",
			want: Entry{
				Hash:      "abc123",
				Timestamp: time.Time{},
			},
		},
		{
			name:    "empty description",
			desc:    "",
			wantErr: true,
		},
		{
			name:    "invalidated marker",
			desc:    "invalidated",
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseDescription(tc.desc)
			if tc.wantErr {
				if err == nil {
					t.Error("expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.Hash != tc.want.Hash {
				t.Errorf("hash: got %q, want %q", got.Hash, tc.want.Hash)
			}
			if !got.Timestamp.Equal(tc.want.Timestamp) {
				t.Errorf("timestamp: got %v, want %v", got.Timestamp, tc.want.Timestamp)
			}
		})
	}
}

func TestFormatDescription(t *testing.T) {
	ts := time.Unix(1700000000, 0)
	got := FormatDescription("abc123", ts)
	want := "hash:abc123,ts:1700000000"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestStatusContext(t *testing.T) {
	got := StatusContext("8.9", "oske", "install", "gke")
	want := "ci-cache/8.9/oske/install/gke"
	if got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestCheck(t *testing.T) {
	now := time.Now()
	recentTS := now.Add(-1 * time.Hour)
	oldTS := now.Add(-48 * time.Hour)

	statuses := []commitStatus{
		{
			State:       "success",
			Context:     "ci-cache/8.9/oske/install/gke",
			Description: FormatDescription("hash_a", recentTS),
		},
		{
			State:       "success",
			Context:     "ci-cache/8.9/eske/upgrade-minor/gke",
			Description: FormatDescription("hash_b", oldTS),
		},
		{
			State:       "error",
			Context:     "ci-cache/8.9/kemt/install/gke",
			Description: "invalidated",
		},
	}

	tests := []struct {
		name        string
		context     string
		currentHash string
		ttl         time.Duration
		want        bool
	}{
		{
			name:        "matching hash, within TTL",
			context:     "ci-cache/8.9/oske/install/gke",
			currentHash: "hash_a",
			ttl:         24 * time.Hour,
			want:        true,
		},
		{
			name:        "matching hash, TTL disabled",
			context:     "ci-cache/8.9/oske/install/gke",
			currentHash: "hash_a",
			ttl:         0,
			want:        true,
		},
		{
			name:        "hash mismatch",
			context:     "ci-cache/8.9/oske/install/gke",
			currentHash: "different_hash",
			ttl:         24 * time.Hour,
			want:        false,
		},
		{
			name:        "matching hash, expired TTL",
			context:     "ci-cache/8.9/eske/upgrade-minor/gke",
			currentHash: "hash_b",
			ttl:         24 * time.Hour,
			want:        false,
		},
		{
			name:        "matching hash, expired but TTL disabled",
			context:     "ci-cache/8.9/eske/upgrade-minor/gke",
			currentHash: "hash_b",
			ttl:         0,
			want:        true,
		},
		{
			name:        "invalidated entry",
			context:     "ci-cache/8.9/kemt/install/gke",
			currentHash: "any_hash",
			ttl:         24 * time.Hour,
			want:        false,
		},
		{
			name:        "non-existent context",
			context:     "ci-cache/8.9/nosec/install/gke",
			currentHash: "any_hash",
			ttl:         24 * time.Hour,
			want:        false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Check(statuses, tc.context, tc.currentHash, tc.ttl)
			if got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestCheckAll(t *testing.T) {
	recentTS := time.Now().Add(-1 * time.Hour)
	statuses := []commitStatus{
		{State: "success", Context: "ci-cache/8.10/eske/install/gke", Description: FormatDescription("hash_a", recentTS)},
		{State: "success", Context: "ci-cache/8.10/eske/install/eks", Description: FormatDescription("hash_a", recentTS)},
		{State: "success", Context: "ci-cache/8.10/oske/install/gke", Description: FormatDescription("hash_a", recentTS)},
	}

	tests := []struct {
		name     string
		contexts []string
		want     bool
	}{
		{name: "every platform cached", contexts: []string{"ci-cache/8.10/eske/install/gke", "ci-cache/8.10/eske/install/eks"}, want: true},
		{name: "one platform missing", contexts: []string{"ci-cache/8.10/oske/install/gke", "ci-cache/8.10/oske/install/eks"}, want: false},
		{name: "no contexts", contexts: nil, want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := CheckAll(statuses, tc.contexts, "hash_a", 24*time.Hour); got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestFormatAndParseRoundTrip(t *testing.T) {
	hash := "abcdef1234567890abcdef1234567890abcdef1234567890abcdef1234567890"
	ts := time.Unix(1700000000, 0)

	desc := FormatDescription(hash, ts)
	entry, err := ParseDescription(desc)
	if err != nil {
		t.Fatalf("ParseDescription: %v", err)
	}

	if entry.Hash != hash {
		t.Errorf("hash: got %q, want %q", entry.Hash, hash)
	}
	if !entry.Timestamp.Equal(ts) {
		t.Errorf("timestamp: got %v, want %v", entry.Timestamp, ts)
	}
}

func TestCheckAll_RequeueAfterEviction(t *testing.T) {
	recorded := time.Now().Add(-2 * time.Hour)
	contexts := []string{
		StatusContext("8.10", "eske", "install", "gke"),
		StatusContext("8.10", "eske", "install", "eks"),
	}
	statuses := []commitStatus{
		{State: "success", Context: contexts[0], Description: FormatDescription("hash_a", recorded)},
		{State: "success", Context: contexts[1], Description: FormatDescription("hash_a", recorded)},
	}

	tests := []struct {
		name     string
		statuses []commitStatus
		hash     string
		ttl      time.Duration
		want     bool
	}{
		{name: "requeued with the same content hash", statuses: statuses, hash: "hash_a", ttl: 24 * time.Hour, want: true},
		{name: "requeued after the base changed hashed content", statuses: statuses, hash: "hash_b", ttl: 24 * time.Hour, want: false},
		{name: "requeued after the TTL", statuses: statuses, hash: "hash_a", ttl: time.Hour, want: false},
		{
			name: "an overlapping build of the same head recorded another hash later",
			statuses: append([]commitStatus{
				{State: "success", Context: contexts[1], Description: FormatDescription("hash_b", time.Now())},
			}, statuses...),
			hash: "hash_a",
			ttl:  24 * time.Hour,
			want: true,
		},
		{
			name: "invalidated after the matching result",
			statuses: append([]commitStatus{
				{State: "error", Context: contexts[1], Description: "invalidated"},
			}, statuses...),
			hash: "hash_a",
			ttl:  24 * time.Hour,
			want: false,
		},
		{
			name: "matching result recorded after an invalidation",
			statuses: []commitStatus{
				{State: "success", Context: contexts[0], Description: FormatDescription("hash_a", recorded)},
				{State: "success", Context: contexts[1], Description: FormatDescription("hash_a", recorded)},
				{State: "error", Context: contexts[1], Description: "invalidated"},
			},
			hash: "hash_a",
			ttl:  24 * time.Hour,
			want: true,
		},
		{
			name: "matching result behind another hash has expired",
			statuses: append([]commitStatus{
				{State: "success", Context: contexts[1], Description: FormatDescription("hash_b", time.Now())},
			}, statuses...),
			hash: "hash_a",
			ttl:  time.Hour,
			want: false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := CheckAll(tc.statuses, contexts, tc.hash, tc.ttl); got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}
