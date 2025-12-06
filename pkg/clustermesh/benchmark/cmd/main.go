// This file was not reviewed by a human before submission
// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of Cilium

package main

import (
	"flag"
	"log/slog"
	"os"
	"runtime/pprof"

	"github.com/cilium/cilium/pkg/clustermesh/benchmark"
	"github.com/cilium/cilium/pkg/loadbalancer"
	"github.com/cilium/cilium/pkg/logging"
)

// Test size is the number of services. Each service has one or more ClusterEndpointSlices.
var testSize = flag.Int("services", 50000, "number of services to create")
var endpointsPerService = flag.Int("endpoints-per-service", 1, "number of remote endpoints per service")
var iterations = flag.Int("iterations", 10, "number of benchmark runs to perform")
var cpuprofile = flag.String("cpuprofile", "", "write cpu profile to `file`")
var loglevel = flag.String("log-level", "error", "log-level")
var validate = flag.Bool("validate", false, "validate results (load test rather than benchmark)")
var mode = flag.String("mode", string(benchmark.ClusterEndpointSliceMode), "remote service format: clusterservice or clusterendpointslice")
var reflectorWaitTime = flag.Duration("reflector-wait-time", loadbalancer.DefaultUserConfig.ReflectorWaitTime, "maximum time to buffer remote EndpointSlice events (unused in clusterservice mode)")

func main() {
	flag.Parse()
	if *cpuprofile != "" {
		f, err := os.Create(*cpuprofile)
		if err != nil {
			logging.Fatal(slog.Default(), "could not create CPU profile: ", err)
		}
		defer f.Close()
		if err := pprof.StartCPUProfile(f); err != nil {
			logging.Fatal(slog.Default(), "could not start CPU profile: ", err)
		}
		defer pprof.StopCPUProfile()
	}
	var level slog.Level
	if err := level.UnmarshalText([]byte(*loglevel)); err != nil {
		panic(err)
	}
	benchmark.RunBenchmark(benchmark.Config{
		Services:            *testSize,
		EndpointsPerService: *endpointsPerService,
		Iterations:          *iterations,
		ReflectorWaitTime:   *reflectorWaitTime,
		LogLevel:            level,
		Validate:            *validate,
		Mode:                benchmark.ServiceMode(*mode),
	})
}
