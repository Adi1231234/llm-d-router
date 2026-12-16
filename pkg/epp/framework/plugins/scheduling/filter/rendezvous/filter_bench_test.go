/*
Copyright 2026 The llm-d Authors.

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

package rendezvous

import (
	"fmt"
	"testing"
)

// BenchmarkPublishRead measures the filter's share of one batch publish: the moved entries of every
// cluster, read with Read per cluster (live) or with one CycleRead (cycle).
func BenchmarkPublishRead(b *testing.B) {
	for _, clusters := range []int{4, 10} {
		for _, keys := range []int{10_000, 100_000} {
			for _, read := range []string{"live", "cycle"} {
				b.Run(fmt.Sprintf("clusters=%d/keys=%d/read=%s", clusters, keys, read), func(b *testing.B) {
					f, err := New(b.Context(), "bench", baseConfig(), newGuard())
					if err != nil {
						b.Fatal(err)
					}
					ids := make([]string, clusters)
					for c := range ids {
						ids[c] = fmt.Sprintf("ns/cluster-%d", c)
					}
					for key := range keys {
						f.remember(uint64(key), ids[key%clusters], false)
					}
					spec := f.CrossReplicaState()
					b.ReportAllocs()
					for b.Loop() {
						readCluster := spec.Read
						if read == "cycle" {
							readCluster = spec.CycleRead()
						}
						for _, id := range ids {
							readCluster(id)
						}
					}
				})
			}
		}
	}
}
