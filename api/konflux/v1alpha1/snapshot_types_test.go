/*
Copyright 2023-2026 Red Hat, Inc.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package v1alpha1

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestSnapshotComponentOmitsUnsetSource(t *testing.T) {
	snapshot := Snapshot{
		Spec: SnapshotSpec{
			Components: []SnapshotComponent{{
				Name:           "component",
				ContainerImage: "quay.io/example/component@sha256:abc",
			}},
		},
	}

	data, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatalf("marshal Snapshot: %v", err)
	}

	if strings.Contains(string(data), `"source"`) {
		t.Fatalf("unset Snapshot component source should be omitted: %s", data)
	}
}

func TestSnapshotComponentSourceIncludesResolvedCommit(t *testing.T) {
	snapshot := Snapshot{
		Spec: SnapshotSpec{
			Components: []SnapshotComponent{{
				Name:           "component",
				ContainerImage: "quay.io/example/component@sha256:abc",
				Source: &SnapshotComponentSource{
					GitURL: "https://github.com/example/component",
					Commit: "0123456789abcdef0123456789abcdef01234567",
				},
			}},
		},
	}

	data, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatalf("marshal Snapshot: %v", err)
	}

	if !strings.Contains(string(data), `"commit":"0123456789abcdef0123456789abcdef01234567"`) {
		t.Fatalf("resolved Snapshot component commit should be serialized: %s", data)
	}
}
