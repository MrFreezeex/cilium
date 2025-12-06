// This file was not reviewed by a human before submission
// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of Cilium

package benchmark_test

import (
	"fmt"
	"log/slog"
	"testing"

	"github.com/cilium/cilium/pkg/clustermesh/benchmark"
	serviceStore "github.com/cilium/cilium/pkg/clustermesh/store"
	endpointslicetypes "github.com/cilium/cilium/pkg/clustermesh/types/endpointslice"
	"github.com/cilium/cilium/pkg/kvstore/store"
	"github.com/cilium/cilium/pkg/time"
)

// TestBenchmark validates that RunBenchmark() compiles and works, but only
// runs a small workload and thus is not a benchmark itself.
// run "go run ./cmd" for a proper benchmark run.
func TestBenchmark(t *testing.T) {
	for _, mode := range []benchmark.ServiceMode{benchmark.ClusterServiceMode, benchmark.ClusterEndpointSliceMode} {
		t.Run(string(mode), func(t *testing.T) {
			for _, endpointsPerService := range []int{1, 101, 201} {
				t.Run(fmt.Sprintf("%d-endpoints", endpointsPerService), func(t *testing.T) {
					benchmark.RunBenchmark(benchmark.Config{
						Services:            2,
						EndpointsPerService: endpointsPerService,
						Iterations:          2,
						ReflectorWaitTime:   10 * time.Millisecond,
						LogLevel:            slog.LevelError,
						Validate:            true,
						Mode:                mode,
					})
				})
			}
		})
	}
}

func TestGeneratedAddressesDoNotWrap(t *testing.T) {
	services := benchmark.GenerateServices(65537)
	if services[0].Spec.ClusterIP == services[65536].Spec.ClusterIP {
		t.Fatal("Service addresses repeat after 65536 Services")
	}

	const backendsPerService = 65537
	clusterServices := benchmark.GenerateClusterServices(services[:2], "remote-cluster", 2, backendsPerService)
	seen := make(map[string]struct{}, 2*backendsPerService)
	for _, svc := range clusterServices {
		if got := len(svc.Backends); got != backendsPerService {
			t.Fatalf("got %d distinct backends, want %d", got, backendsPerService)
		}
		for addr := range svc.Backends {
			if _, ok := seen[addr]; ok {
				t.Fatalf("backend address %s reused across Services", addr)
			}
			seen[addr] = struct{}{}
		}
	}
}

func BenchmarkDecodeClusterMesh5000Backends(b *testing.B) {
	const backendsPerService = 5000
	svcs := benchmark.GenerateServices(1)
	clusterServices := benchmark.GenerateClusterServices(svcs, "remote-cluster", 2, backendsPerService)
	clusterID := uint32(2)

	for _, mode := range []struct {
		name string
		kind benchmark.ServiceMode
	}{
		{"clusterservice-5000-backends", benchmark.ClusterServiceMode},
		{"clusterendpointslice-100-backends", benchmark.ClusterEndpointSliceMode},
	} {
		b.Run(mode.name, func(b *testing.B) {
			var name string
			var data []byte
			var err error
			var keyCreator store.KeyCreator
			if mode.kind == benchmark.ClusterServiceMode {
				svc := clusterServices[0]
				keyCreator = serviceStore.KeyCreator(
					serviceStore.ClusterNameValidator("remote-cluster"),
					serviceStore.NamespacedNameValidator(),
					serviceStore.ClusterIDValidator(&clusterID),
				)
				name = svc.Namespace + "/" + svc.Name
				data, err = svc.Marshal()
			} else {
				slices := benchmark.GenerateClusterEndpointSlices(svcs, clusterServices, 80)
				if len(slices) != 50 {
					b.Fatalf("got %d EndpointSlices, want 50", len(slices))
				}
				for _, eps := range slices {
					if len(eps.Endpoints) != 100 {
						b.Fatalf("got %d endpoints in %s, want 100", len(eps.Endpoints), eps.Name)
					}
				}
				eps := slices[0]
				keyCreator = endpointslicetypes.KeyCreator(
					endpointslicetypes.ClusterNameValidator("remote-cluster"),
					endpointslicetypes.NamespacedNameValidator(),
					endpointslicetypes.ClusterIDValidator(&clusterID),
				)
				name = eps.Namespace + "/" + eps.Name
				data, err = eps.Marshal()
			}
			if err != nil {
				b.Fatal(err)
			}

			b.ReportAllocs()
			for b.Loop() {
				key := keyCreator()
				if err := key.Unmarshal(name, data); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
