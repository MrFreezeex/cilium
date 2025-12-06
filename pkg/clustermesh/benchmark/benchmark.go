// This file was not reviewed by a human before submission
// SPDX-License-Identifier: Apache-2.0
// Copyright Authors of Cilium

package benchmark

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"net/netip"
	"os"
	"runtime"
	"slices"

	"github.com/cilium/hive/cell"
	"github.com/cilium/statedb"
	"github.com/cilium/statedb/reconciler"
	"golang.org/x/sys/unix"

	"github.com/cilium/cilium/pkg/clustermesh/common"
	cmendpointslice "github.com/cilium/cilium/pkg/clustermesh/endpointslice"
	cmlb "github.com/cilium/cilium/pkg/clustermesh/loadbalancer"
	serviceStore "github.com/cilium/cilium/pkg/clustermesh/store"
	cmtypes "github.com/cilium/cilium/pkg/clustermesh/types"
	endpointslicetypes "github.com/cilium/cilium/pkg/clustermesh/types/endpointslice"
	"github.com/cilium/cilium/pkg/datapath/tables"
	"github.com/cilium/cilium/pkg/hive"
	k8sClient "github.com/cilium/cilium/pkg/k8s/client/testutils"
	slim_corev1 "github.com/cilium/cilium/pkg/k8s/slim/k8s/api/core/v1"
	slimdiscoveryv1 "github.com/cilium/cilium/pkg/k8s/slim/k8s/api/discovery/v1"
	k8sTables "github.com/cilium/cilium/pkg/k8s/tables"
	k8sTestUtils "github.com/cilium/cilium/pkg/k8s/testutils"
	"github.com/cilium/cilium/pkg/kvstore/store"
	"github.com/cilium/cilium/pkg/loadbalancer"
	lbmaps "github.com/cilium/cilium/pkg/loadbalancer/maps"
	lbreconciler "github.com/cilium/cilium/pkg/loadbalancer/reconciler"
	"github.com/cilium/cilium/pkg/loadbalancer/reflectors"
	"github.com/cilium/cilium/pkg/loadbalancer/writer"
	"github.com/cilium/cilium/pkg/maglev"
	"github.com/cilium/cilium/pkg/node"
	"github.com/cilium/cilium/pkg/option"
	"github.com/cilium/cilium/pkg/source"
	"github.com/cilium/cilium/pkg/testutils"
	"github.com/cilium/cilium/pkg/time"
)

// ServiceMode selects the remote ClusterMesh service data format.
type ServiceMode string

const (
	ClusterServiceMode       ServiceMode = "clusterservice"
	ClusterEndpointSliceMode ServiceMode = "clusterendpointslice"
)

// Config controls the ClusterMesh benchmark workload and measurement.
type Config struct {
	Services            int
	EndpointsPerService int
	Iterations          int
	ReflectorWaitTime   time.Duration
	LogLevel            slog.Level
	Validate            bool
	Mode                ServiceMode
}

var (
	//go:embed testdata/service.yaml
	serviceYaml []byte

	maglevConfig, _ = maglev.UserConfig{
		TableSize: 1021,
		HashSeed:  maglev.DefaultHashSeed,
	}.ToConfig()
)

func RunBenchmark(cfg Config) {
	testSize, endpointsPerService, iterations, mode := cfg.Services, cfg.EndpointsPerService, cfg.Iterations, cfg.Mode
	if testSize < 1 {
		panic("services must be at least 1")
	}
	if endpointsPerService < 1 {
		panic("endpoints per service must be at least 1")
	}
	if iterations < 1 {
		panic("iterations must be at least 1")
	}
	if mode != ClusterServiceMode && mode != ClusterEndpointSliceMode {
		panic(fmt.Sprintf("unknown ClusterMesh service mode: %q", mode))
	}
	if cfg.ReflectorWaitTime <= 0 {
		panic("reflector wait time must be greater than zero")
	}
	option.Config.EnableIPv4 = true
	option.Config.EnableIPv6 = true
	option.Config.ClusterID = 1

	log := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: cfg.LogLevel}))
	setupCPUStart := processCPUTime()

	svcs := GenerateServices(testSize)
	clusterServices := GenerateClusterServices(svcs, "remote-cluster", 2, endpointsPerService)
	churnServices := make([]*serviceStore.ClusterService, 0, len(clusterServices))
	for _, svc := range clusterServices {
		copy := svc.DeepCopy()
		for _, ports := range copy.Backends {
			for _, addr := range ports {
				addr.Port++
			}
		}
		churnServices = append(churnServices, copy)
	}
	type serializedKey struct {
		bytes []byte
		key   string
	}
	var keys, churnKeys, singleChurnKeys, restoreKeys []serializedKey
	var slicePortOverrides map[netip.Addr]uint16
	if mode == ClusterEndpointSliceMode {
		slicePortOverrides = make(map[netip.Addr]uint16, len(svcs)*min(endpointsPerService, 100))
		serializeSlices := func(slices []*endpointslicetypes.ClusterEndpointSlice) []serializedKey {
			var serialized []serializedKey
			for _, eps := range slices {
				data, err := eps.Marshal()
				if err != nil {
					panic(fmt.Sprintf("Failed to marshal ClusterEndpointSlice: %v", err))
				}
				serialized = append(serialized, serializedKey{bytes: data, key: eps.Namespace + "/" + eps.Name})
			}
			return serialized
		}
		keys = serializeSlices(GenerateClusterEndpointSlices(svcs, clusterServices, 80))
		churnSlices := GenerateClusterEndpointSlices(svcs, clusterServices, 81)
		churnKeys = serializeSlices(churnSlices)
		seenServices := make(map[string]bool, len(svcs))
		var singleChurnSlices []*endpointslicetypes.ClusterEndpointSlice
		var restoreSlices []*endpointslicetypes.ClusterEndpointSlice
		for _, eps := range churnSlices {
			serviceName := eps.Namespace + "/" + eps.Labels["kubernetes.io/service-name"]
			if seenServices[serviceName] {
				continue
			}
			seenServices[serviceName] = true
			restoreSlices = append(restoreSlices, eps)
			updated := *eps
			updated.Ports = slices.Clone(eps.Ports)
			updated.Ports[0].Port = new(int32(82))
			for _, endpoint := range eps.Endpoints {
				slicePortOverrides[netip.MustParseAddr(endpoint.Addresses[0])] = 82
			}
			singleChurnSlices = append(singleChurnSlices, &updated)
		}
		singleChurnKeys = serializeSlices(singleChurnSlices)
		restoreKeys = serializeSlices(restoreSlices)
	} else {
		serializeServices := func(services []*serviceStore.ClusterService) []serializedKey {
			var serialized []serializedKey
			for _, cs := range services {
				data, err := cs.Marshal()
				if err != nil {
					panic(fmt.Sprintf("Failed to marshal ClusterService: %v", err))
				}
				serialized = append(serialized, serializedKey{bytes: data, key: cs.Namespace + "/" + cs.Name})
			}
			return serialized
		}
		keys = serializeServices(clusterServices)
		churnKeys = serializeServices(churnServices)
	}
	encodedBytes := 0
	for _, key := range keys {
		encodedBytes += len(key.bytes)
	}
	fmt.Printf("Remote %s: %d objects, %d encoded bytes\n", mode, len(keys), encodedBytes)

	maps := lbmaps.NewFakeLBMaps()

	var (
		writer         *writer.Writer
		db             *statedb.DB
		bo             *lbreconciler.BPFOps
		observer       store.Observer
		keyCreator     store.KeyCreator
		globalServices *common.GlobalServiceCache
	)
	h := testHive(maps, &writer, &db, &bo, &observer, &keyCreator, &globalServices, mode, cfg.ReflectorWaitTime, testSize, endpointsPerService)

	if err := h.Start(log, context.TODO()); err != nil {
		panic(err)
	}
	defer func() {
		if err := h.Stop(log, context.TODO()); err != nil {
			panic(err)
		}
	}()

	// Decode each serialized key inside the timed operations in both modes.
	feed := func(serialized []serializedKey) {
		for _, keyData := range serialized {
			key := keyCreator()
			if err := key.Unmarshal(keyData.key, keyData.bytes); err != nil {
				panic(fmt.Sprintf("Failed to unmarshal %s: %v", mode, err))
			}
			observer.OnUpdate(key)
		}
	}
	// Create the service and frontend entries simulating the local cluster and
	// wait for them to be reconciled
	fmt.Print("Setup local cluster services/frontends ")
	for _, svc := range svcs {
		createServiceAndFrontends(writer, svc)
	}

	fmt.Print("wait ")
	nextRevision := statedb.Revision(0)
	reconciled := false
	for waitStart := time.Now(); time.Now().Sub(waitStart) < 10*time.Second; time.Sleep(10 * time.Millisecond) {
		reconciled, nextRevision = fastCheckTables(db, writer, testSize, 0, nextRevision)
		if reconciled {
			break
		}
	}
	if !reconciled {
		panic("Timeout waiting for local cluster services/frontends reconciliation.")
	}
	fmt.Println("ok.")
	fmt.Printf("Setup process CPU (user + system): %s\n", processCPUTime()-setupCPUStart)

	var runs []run

	for range iterations {
		runtime.GC()
		var memory testutils.MemoryPair
		runtime.ReadMemStats(&memory.Before)

		cpuStart := processCPUTime()
		start := time.Now()

		//
		// Feed remote ClusterServices or ClusterEndpointSlices.
		//
		fmt.Printf("Iteration: upsert remote %s ", mode)
		feed(keys)
		fmt.Print("wait ")
		reconciled = false
		for waitStart := time.Now(); time.Since(waitStart) < 10*time.Second; time.Sleep(10 * time.Millisecond) {
			reconciled, nextRevision = fastCheckTables(db, writer, testSize, testSize*endpointsPerService, nextRevision)
			if reconciled && backendsHavePorts(db, writer, testSize*endpointsPerService, 80, nil) {
				break
			}
			reconciled = false
		}
		if !reconciled {
			panic(fmt.Sprintf("Timeout waiting for remote %s reconciliation.", mode))
		}
		if cfg.Validate {
			fmt.Print("validate ")
			if err := checkTables(db, writer, svcs, clusterServices, nil); err != nil {
				panic(fmt.Sprintf("checking tables failed: %v", err))
			}
		}
		insertDuration := time.Since(start)
		insertCPU := processCPUTime() - cpuStart
		runtime.GC()
		runtime.ReadMemStats(&memory.After)

		//
		// Change the backend port so both modes must reconcile the updates.
		//
		fmt.Print("churn ")
		cpuStart = processCPUTime()
		startChurn := time.Now()
		feed(churnKeys)

		fmt.Print("wait ")
		churnReconciled := false
		for waitStart := time.Now(); time.Since(waitStart) < 10*time.Second; time.Sleep(10 * time.Millisecond) {
			frontendsReconciled, _ := fastCheckTables(db, writer, testSize, testSize*endpointsPerService, 0)
			if frontendsReconciled && backendsHavePorts(db, writer, testSize*endpointsPerService, 81, nil) {
				churnReconciled = true
				break
			}
		}
		if !churnReconciled {
			panic(fmt.Sprintf("Timeout waiting for remote %s churn.", mode))
		}
		if cfg.Validate {
			fmt.Print("validate ")
			if err := checkTables(db, writer, svcs, churnServices, nil); err != nil {
				panic(fmt.Sprintf("checking tables failed: %v", err))
			}
		}
		churnDuration := time.Since(startChurn)
		churnCPU := processCPUTime() - cpuStart
		runtime.GC()

		var sliceChurnDuration time.Duration
		var sliceChurnCPU, restoreCPU time.Duration
		if mode == ClusterEndpointSliceMode {
			// Change the backend port in one EndpointSlice per Service.
			fmt.Print("one-slice port churn ")
			cpuStart = processCPUTime()
			startSliceChurn := time.Now()
			feed(singleChurnKeys)
			fmt.Print("wait ")
			sliceReconciled := false
			for waitStart := time.Now(); time.Since(waitStart) < 10*time.Second; time.Sleep(10 * time.Millisecond) {
				frontendsReconciled, _ := fastCheckTables(db, writer, testSize, testSize*endpointsPerService, 0)
				if frontendsReconciled && backendsHavePorts(db, writer, testSize*endpointsPerService, 81, slicePortOverrides) {
					sliceReconciled = true
					break
				}
			}
			if !sliceReconciled {
				panic("Timeout waiting for remote EndpointSlice port churn")
			}
			if cfg.Validate {
				fmt.Print("validate ")
				if err := checkTables(db, writer, svcs, churnServices, slicePortOverrides); err != nil {
					panic(fmt.Sprintf("checking tables failed: %v", err))
				}
			}
			sliceChurnDuration = time.Since(startSliceChurn)
			sliceChurnCPU = processCPUTime() - cpuStart
			runtime.GC()

			// Restore the original port outside the delete timing.
			fmt.Print("restore ")
			cpuStart = processCPUTime()
			feed(restoreKeys)
			fmt.Print("wait ")
			restored := false
			for waitStart := time.Now(); time.Since(waitStart) < 10*time.Second; time.Sleep(10 * time.Millisecond) {
				frontendsReconciled, _ := fastCheckTables(db, writer, testSize, testSize*endpointsPerService, 0)
				if frontendsReconciled && backendsHavePorts(db, writer, testSize*endpointsPerService, 81, nil) {
					restored = true
					break
				}
			}
			if !restored {
				panic("Timeout restoring remote EndpointSlice port")
			}
			restoreCPU = processCPUTime() - cpuStart
		}

		runtime.GC()
		cpuStart = processCPUTime()
		startDelete := time.Now()

		fmt.Print("delete ")
		//
		// Feed deletion of remote ClusterServices or ClusterEndpointSlices.
		//
		for _, keyData := range churnKeys {
			key := keyCreator()
			if err := key.Unmarshal(keyData.key, keyData.bytes); err != nil {
				panic(fmt.Sprintf("Failed to unmarshal %s: %v", mode, err))
			}
			observer.OnDelete(key)
		}

		fmt.Printf("wait ")
		// Check if backends are deleted (frontends and services are kept since
		// we are deletion of remote ClusterServices not the local services/frontends)
		backendsCleaned := false
		for waitStart := time.Now(); time.Now().Sub(waitStart) < 10*time.Second; time.Sleep(10 * time.Millisecond) {
			backendsCleaned = fastCheckBackendsDeleted(db, writer)
			if backendsCleaned {
				frontendsReconciled, _ := fastCheckTables(db, writer, testSize, 0, 0)
				backendsCleaned = frontendsReconciled
			}
			if backendsCleaned {
				break
			}
		}
		if !backendsCleaned {
			txn := db.ReadTxn()
			numBackends := writer.Backends().NumObjects(txn)
			panic(fmt.Sprintf("Expected backends to be deleted, but %d backends remain", numBackends))
		}

		deleteDuration := time.Since(startDelete)
		deleteCPU := processCPUTime() - cpuStart

		fmt.Println("ok.")

		runs = append(
			runs,
			run{
				insertDuration:     insertDuration,
				insertCPU:          insertCPU,
				churnDuration:      churnDuration,
				churnCPU:           churnCPU,
				sliceChurnDuration: sliceChurnDuration,
				sliceChurnCPU:      sliceChurnCPU,
				restoreCPU:         restoreCPU,
				deleteDuration:     deleteDuration,
				deleteCPU:          deleteCPU,
				memstats:           &memory,
			},
		)
	}

	fmt.Println()
	fmt.Printf("Memory statistics from N=%d iterations:\n", iterations)
	testutils.PrintMemoryStats(testutils.MapFunc(runs, run.mem), testSize)
	fmt.Println()

	fmt.Printf("Insert statistics from N=%d iterations:\n", iterations)
	testutils.PrintTimeStats(testutils.MapFunc(runs, run.insert), testSize)
	fmt.Println()

	fmt.Printf("Churn statistics from N=%d iterations (change backend ports in %s):\n", iterations, mode)
	testutils.PrintTimeStats(testutils.MapFunc(runs, run.churn), testSize)
	fmt.Println()
	if mode == ClusterEndpointSliceMode {
		fmt.Printf("One-slice port churn statistics from N=%d iterations (change one EndpointSlice per Service):\n", iterations)
		testutils.PrintTimeStats(testutils.MapFunc(runs, run.sliceChurn), testSize)
		fmt.Println()
	}

	fmt.Printf("Delete statistics from N=%d iterations:\n", iterations)
	testutils.PrintTimeStats(testutils.MapFunc(runs, run.delete), testSize)
	fmt.Printf("\nProcess CPU (user + system), N=%d iterations:\n", iterations)
	printProcessCPU("Insert", testutils.MapFunc(runs, run.insertProcessCPU))
	printProcessCPU("Full-port churn", testutils.MapFunc(runs, run.churnProcessCPU))
	if mode == ClusterEndpointSliceMode {
		printProcessCPU("One-slice port churn", testutils.MapFunc(runs, run.sliceChurnProcessCPU))
		printProcessCPU("Slice port restore (untimed)", testutils.MapFunc(runs, run.restoreProcessCPU))
	}
	printProcessCPU("Delete", testutils.MapFunc(runs, run.deleteProcessCPU))
}

type run struct {
	insertDuration     time.Duration
	insertCPU          time.Duration
	churnDuration      time.Duration
	churnCPU           time.Duration
	sliceChurnDuration time.Duration
	sliceChurnCPU      time.Duration
	restoreCPU         time.Duration
	deleteDuration     time.Duration
	deleteCPU          time.Duration
	memstats           *testutils.MemoryPair
}

func (r run) insert() time.Duration               { return r.insertDuration }
func (r run) insertProcessCPU() time.Duration     { return r.insertCPU }
func (r run) churn() time.Duration                { return r.churnDuration }
func (r run) churnProcessCPU() time.Duration      { return r.churnCPU }
func (r run) sliceChurn() time.Duration           { return r.sliceChurnDuration }
func (r run) sliceChurnProcessCPU() time.Duration { return r.sliceChurnCPU }
func (r run) restoreProcessCPU() time.Duration    { return r.restoreCPU }
func (r run) delete() time.Duration               { return r.deleteDuration }
func (r run) deleteProcessCPU() time.Duration     { return r.deleteCPU }
func (r run) mem() *testutils.MemoryPair          { return r.memstats }

func printProcessCPU(label string, durations []time.Duration) {
	minCPU, maxCPU, avgCPU := testutils.CalculateTimeStats(durations)
	fmt.Printf("%s: avg %s (min %s, max %s)\n", label, avgCPU, minCPU, maxCPU)
}

func processCPUTime() time.Duration {
	var usage unix.Rusage
	if err := unix.Getrusage(unix.RUSAGE_SELF, &usage); err != nil {
		panic(err)
	}
	return time.Duration(usage.Utime.Sec+usage.Stime.Sec)*time.Second +
		time.Duration(usage.Utime.Usec+usage.Stime.Usec)*time.Microsecond
}

func GenerateServices(testSize int) []*slim_corev1.Service {
	svcs := make([]*slim_corev1.Service, 0, testSize)

	obj, err := k8sTestUtils.DecodeObject(serviceYaml)
	if err != nil {
		panic(err)
	}
	svc := obj.(*slim_corev1.Service)

	svcAddr, err := netip.ParseAddr(svc.Spec.ClusterIP)
	if err != nil {
		panic(err)
	}
	for j := range testSize {
		tmpSvc := *svc
		tmpSvcIPString := offsetIPv4(svcAddr, uint64(j)).String()
		tmpSvc.Spec.ClusterIP = tmpSvcIPString
		tmpSvc.Spec.ClusterIPs = []string{tmpSvcIPString}
		tmpSvc.Name = fmt.Sprintf("%s-%06d", svc.Name, j)
		svcs = append(svcs, &tmpSvc)
	}

	return svcs
}

func GenerateClusterServices(svcs []*slim_corev1.Service, clusterName string, clusterID uint32, numBackends int) []*serviceStore.ClusterService {
	clusterServices := make([]*serviceStore.ClusterService, 0, len(svcs))
	backendBase := netip.MustParseAddr("11.0.0.0")

	for serviceIndex, svc := range svcs {
		cs := serviceStore.NewClusterService(svc.Name, svc.Namespace)
		cs.Cluster = clusterName
		cs.ClusterID = clusterID
		cs.Shared = true

		// Give each backend a unique address across all generated services.
		for i := 0; i < numBackends; i++ {
			backendIPString := offsetIPv4(backendBase, uint64(serviceIndex)*uint64(numBackends)+uint64(i)).String()

			cs.Backends[backendIPString] = serviceStore.PortConfiguration{
				svc.Spec.Ports[0].Name: &loadbalancer.L4Addr{
					Protocol: loadbalancer.L4Type(svc.Spec.Ports[0].Protocol),
					Port:     uint16(svc.Spec.Ports[0].Port),
				},
			}
		}

		clusterServices = append(clusterServices, &cs)
	}

	return clusterServices
}

func offsetIPv4(base netip.Addr, offset uint64) netip.Addr {
	addr := base.As4()
	value := uint64(addr[0])<<24 | uint64(addr[1])<<16 | uint64(addr[2])<<8 | uint64(addr[3])
	value += offset
	if value > uint64(^uint32(0)) {
		panic("benchmark IPv4 address range exhausted")
	}
	return netip.AddrFrom4([4]byte{byte(value >> 24), byte(value >> 16), byte(value >> 8), byte(value)})
}

func GenerateClusterEndpointSlices(svcs []*slim_corev1.Service, services []*serviceStore.ClusterService, backendPort int32) []*endpointslicetypes.ClusterEndpointSlice {
	const endpointsPerSlice = 100
	var endpointSlices []*endpointslicetypes.ClusterEndpointSlice
	for i, service := range services {
		addresses := slices.Sorted(maps.Keys(service.Backends))
		port := svcs[i].Spec.Ports[0]
		for start := 0; start < len(addresses); start += endpointsPerSlice {
			eps := &endpointslicetypes.ClusterEndpointSlice{
				Cluster:     service.Cluster,
				ClusterID:   service.ClusterID,
				Namespace:   service.Namespace,
				Name:        fmt.Sprintf("%s-%05d", service.Name, start/endpointsPerSlice),
				Labels:      map[string]string{"kubernetes.io/service-name": service.Name},
				AddressType: slimdiscoveryv1.AddressTypeIPv4,
				Ports: []slimdiscoveryv1.EndpointPort{{
					Name: new(string(port.Name)), Protocol: new(port.Protocol), Port: new(backendPort),
				}},
			}
			for _, addr := range addresses[start:min(start+endpointsPerSlice, len(addresses))] {
				eps.Endpoints = append(eps.Endpoints, slimdiscoveryv1.Endpoint{
					Addresses:  []string{addr},
					Conditions: slimdiscoveryv1.EndpointConditions{Ready: new(true), Serving: new(true), Terminating: new(false)},
				})
			}
			endpointSlices = append(endpointSlices, eps)
		}
	}
	return endpointSlices
}

var nodePortAddrs = []netip.Addr{
	netip.MustParseAddr("10.0.0.3"),
	netip.MustParseAddr("2002::1"),
}

func createServiceAndFrontends(writer *writer.Writer, svc *slim_corev1.Service) {
	name := loadbalancer.NewServiceName(svc.Namespace, svc.Name)

	txn := writer.WriteTxn()
	defer txn.Commit()

	// Create the service entry
	writer.UpsertService(txn, &loadbalancer.Service{
		Name:        name,
		Source:      source.Kubernetes,
		Annotations: maps.Clone(svc.Annotations),
	})

	// Create frontend from the K8s Service
	addr, err := netip.ParseAddr(svc.Spec.ClusterIP)
	if err != nil {
		return
	}

	for _, port := range svc.Spec.Ports {
		writer.UpsertFrontend(txn, loadbalancer.FrontendParams{
			ServiceName: name,
			PortName:    loadbalancer.FEPortName(port.Name),
			Address: loadbalancer.NewL3n4Addr(
				loadbalancer.L4Type(port.Protocol),
				cmtypes.AddrClusterFrom(addr, 0),
				uint16(port.Port),
				loadbalancer.ScopeExternal,
			),
			Type: loadbalancer.SVCType(svc.Spec.Type),
		})
	}
}

func testHive(maps lbmaps.LBMaps,
	writerPtr **writer.Writer,
	db **statedb.DB,
	bo **lbreconciler.BPFOps,
	observerPtr *store.Observer,
	keyCreatorPtr *store.KeyCreator,
	globalServicesPtr **common.GlobalServiceCache,
	mode ServiceMode,
	reflectorWaitTime time.Duration,
	services, endpointsPerService int,
) *hive.Hive {
	extConfig := loadbalancer.ExternalConfig{
		ZoneMapper: &option.DaemonConfig{},
		EnableIPv4: true,
		EnableIPv6: true,
	}

	return hive.New(
		cell.Module(
			"clustermesh-benchmark",
			"Clustermesh benchmark module",

			k8sClient.FakeClientCell(),
			node.LocalNodeStoreTestCell,

			// StoreFactory needed for watch stores
			store.Cell,

			cell.Provide(
				func() cmtypes.ClusterInfo {
					return cmtypes.ClusterInfo{
						ID:   1,
						Name: "local-cluster",
					}
				},
				func() loadbalancer.Config {
					cfg := loadbalancer.DefaultConfig
					cfg.ReflectorWaitTime = reflectorWaitTime
					cfg.LBMapEntries = 3 * services * endpointsPerService
					cfg.LBServiceMapEntries = 3 * services
					cfg.LBBackendMapEntries = 3 * services * endpointsPerService
					cfg.LBRevNatEntries = 3 * services
					cfg.LBAffinityMapEntries = 3 * services * endpointsPerService
					cfg.LBSourceRangeMapEntries = 3 * services
					cfg.LBMaglevMapEntries = 3 * services * endpointsPerService
					cfg.LBSockRevNatEntries = 3 * services * endpointsPerService
					return cfg
				},
				func() loadbalancer.ExternalConfig { return extConfig },

				func(lc cell.Lifecycle) lbmaps.LBMaps {
					if rm, ok := maps.(*lbmaps.BPFLBMaps); ok {
						lc.Append(rm)
					}
					return maps
				},

				func(lc cell.Lifecycle) (*maglev.Maglev, maglev.Config) {
					m := maglev.New(maglevConfig, lc)
					return m, maglevConfig
				},

				// Provide clustermesh config
				func() common.Config {
					return common.Config{ClusterMeshConfig: "benchmark"}
				},

				func() cmtypes.ServiceModeV2Config {
					if mode == ClusterEndpointSliceMode {
						return cmtypes.ServiceModeV2Config{ServiceModeV2: cmtypes.ServiceV2PreferEndpointSlice}
					}
					return cmtypes.ServiceModeV2Config{ServiceModeV2: cmtypes.ServiceV2PreferLegacy}
				},
				func() cmlb.ServicesSyncedFunc { return func(context.Context) error { return nil } },
				func() cmlb.EndpointSlicesSyncedFunc { return func(context.Context) error { return nil } },
			),

			k8sTables.PodTableCell,
			cmlb.Cell,

			cell.Invoke(func(
				db_ *statedb.DB,
				w *writer.Writer,
				bo_ *lbreconciler.BPFOps,
				logger *slog.Logger,
				sm cmlb.ServiceMerger,
				epsObserver cmendpointslice.Observer,
				storeFactory store.Factory,
			) {
				*db = db_
				*writerPtr = w
				*bo = bo_

				// Create the global services cache
				globalServices := common.NewGlobalServiceCache(logger)
				*globalServicesPtr = globalServices

				// Create the key creator with validators
				clusterID := uint32(2)

				// Feed the production observer for the selected ClusterMesh format.
				if mode == ClusterEndpointSliceMode {
					*keyCreatorPtr = endpointslicetypes.KeyCreator(
						endpointslicetypes.ClusterNameValidator("remote-cluster"),
						endpointslicetypes.NamespacedNameValidator(),
						endpointslicetypes.ClusterIDValidator(&clusterID),
					)
					*observerPtr = store.Observer(epsObserver)
				} else {
					*keyCreatorPtr = serviceStore.KeyCreator(
						serviceStore.ClusterNameValidator("remote-cluster"),
						serviceStore.NamespacedNameValidator(),
						serviceStore.ClusterIDValidator(&clusterID),
					)
					*observerPtr = common.NewSharedServicesObserver(
						logger,
						globalServices,
						sm.MergeExternalServiceUpdate,
						sm.MergeExternalServiceDelete,
					)
				}
			}),

			// Provides [Writer] API and the load-balancing tables.
			writer.Cell,

			// Reconcile tables to BPF maps
			lbreconciler.Cell,

			cell.Provide(reflectors.NetnsCookieSupportFunc),

			cell.Provide(
				tables.NewNodeAddressTable,
				statedb.RWTable[tables.NodeAddress].ToTable,
				source.NewSources,
			),
			cell.Invoke(func(db *statedb.DB, nodeAddrs statedb.RWTable[tables.NodeAddress]) {
				txn := db.WriteTxn(nodeAddrs)

				for _, addr := range nodePortAddrs {
					nodeAddrs.Insert(
						txn,
						tables.NodeAddress{
							Addr:       addr,
							NodePort:   true,
							Primary:    true,
							DeviceName: "eth0",
						},
					)
					nodeAddrs.Insert(
						txn,
						tables.NodeAddress{
							Addr:       addr,
							NodePort:   true,
							Primary:    true,
							DeviceName: "eth0",
						},
					)
				}
				txn.Commit()
			}),
		),
	)
}

func fastCheckTables(db *statedb.DB, writer *writer.Writer, expectedFrontends, expectedBackends int, lastPendingRevision statedb.Revision) (reconciled bool, nextRevision statedb.Revision) {
	txn := db.ReadTxn()
	if writer.Backends().NumObjects(txn) < expectedBackends {
		return false, 0
	}
	if writer.Frontends().NumObjects(txn) < expectedFrontends {
		return false, 0
	}
	var rev uint64
	var fe *loadbalancer.Frontend
	for fe, rev = range writer.Frontends().LowerBound(txn, statedb.ByRevision[*loadbalancer.Frontend](lastPendingRevision)) {
		if fe.Status.Kind != reconciler.StatusKindDone {
			return false, rev
		}
	}
	return true, rev // Here, it is the last reconciled revision rather than the first non-reconciled revision.
}

func fastCheckBackendsDeleted(db *statedb.DB, writer *writer.Writer) bool {
	txn := db.ReadTxn()
	return writer.Backends().NumObjects(txn) == 0
}

func backendsHavePorts(db *statedb.DB, writer *writer.Writer, count int, defaultPort uint16, portOverrides map[netip.Addr]uint16) bool {
	txn := db.ReadTxn()
	if writer.Backends().NumObjects(txn) != count {
		return false
	}
	changed := 0
	for backend := range writer.Backends().All(txn) {
		expectedPort := defaultPort
		if port, ok := portOverrides[backend.Address.Addr()]; ok {
			expectedPort = port
			changed++
		}
		if backend.Address.Port() != expectedPort || backend.State != loadbalancer.BackendStateActive {
			return false
		}
	}
	return changed == len(portOverrides)
}

func checkTables(db *statedb.DB, writer *writer.Writer, svcs []*slim_corev1.Service, clusterServices []*serviceStore.ClusterService, portOverrides map[netip.Addr]uint16) error {
	txn := db.ReadTxn()
	var err error
	type expectedBackend struct {
		clusterID uint32
		portName  string
	}
	type backendKey struct {
		serviceName loadbalancer.ServiceName
		address     loadbalancer.L3n4Addr
	}

	// Build maps for lookup
	csMap := make(map[string]*serviceStore.ClusterService, len(clusterServices))
	expectedBackends := make(map[backendKey]expectedBackend)
	for _, cs := range clusterServices {
		key := cs.Namespace + "/" + cs.Name
		csMap[key] = cs

		serviceName := loadbalancer.NewServiceName(cs.Namespace, cs.Name)
		for backendIP, portConfig := range cs.Backends {
			addrCluster := cmtypes.MustParseAddrCluster(backendIP)
			for portName, l4Addr := range portConfig {
				port := l4Addr.Port
				if override, ok := portOverrides[addrCluster.Addr()]; ok {
					port = override
				}
				expectedBackends[backendKey{
					serviceName: serviceName,
					address: loadbalancer.NewL3n4Addr(
						l4Addr.Protocol,
						addrCluster,
						port,
						loadbalancer.ScopeExternal,
					),
				}] = expectedBackend{
					clusterID: cs.ClusterID,
					portName:  portName,
				}
			}
		}
	}

	svcMap := make(map[string]*slim_corev1.Service, len(svcs))
	for _, svc := range svcs {
		key := svc.Namespace + "/" + svc.Name
		svcMap[key] = svc
	}

	// Check services
	{
		expectedServices := len(clusterServices)
		if servicesNo := writer.Services().NumObjects(txn); servicesNo != expectedServices {
			err = errors.Join(err, fmt.Errorf("Incorrect number of services, got %d, want %d", servicesNo, expectedServices))
		} else {
			for svc := range writer.Services().All(txn) {
				key := svc.Name.Namespace() + "/" + svc.Name.Name()
				want, ok := csMap[key]
				if !ok {
					err = errors.Join(err, fmt.Errorf("Service %s not found in expected ClusterServices", key))
					continue
				}
				if svc.Name.Namespace() != want.Namespace {
					err = errors.Join(err, fmt.Errorf("Incorrect namespace for service %s, got %q, want %q", key, svc.Name.Namespace(), want.Namespace))
				}
				if svc.Name.Name() != want.Name {
					err = errors.Join(err, fmt.Errorf("Incorrect name for service %s, got %q, want %q", key, svc.Name.Name(), want.Name))
				}
				if svc.Source != source.Kubernetes {
					err = errors.Join(err, fmt.Errorf("Incorrect source for service %s, got %q, want %q", key, svc.Source, source.Kubernetes))
				}
			}
		}
	}

	// Check frontends
	{
		expectedFrontends := len(svcs)
		if frontendsNo := writer.Frontends().NumObjects(txn); frontendsNo != expectedFrontends {
			err = errors.Join(err, fmt.Errorf("Incorrect number of frontends, got %d, want %d", frontendsNo, expectedFrontends))
		} else {
			for fe := range writer.Frontends().All(txn) {
				key := fe.ServiceName.Namespace() + "/" + fe.ServiceName.Name()
				want, ok := svcMap[key]
				if !ok {
					err = errors.Join(err, fmt.Errorf("Frontend service %s not found in expected K8s Services", key))
					continue
				}

				// Check frontend address matches the service ClusterIP
				wantIP, _ := netip.ParseAddr(want.Spec.ClusterIP)
				if fe.Address.Addr() != wantIP {
					err = errors.Join(err, fmt.Errorf("Incorrect address for frontend %s, got %v, want %v", key, fe.Address.Addr(), wantIP))
				}

				// Check port matches
				if fe.PortName != loadbalancer.FEPortName(want.Spec.Ports[0].Name) {
					err = errors.Join(err, fmt.Errorf("Incorrect port name for frontend %s, got %v, want %v", key, fe.PortName, loadbalancer.FEPortName(want.Spec.Ports[0].Name)))
				}
				if fe.Address.Port() != uint16(want.Spec.Ports[0].Port) {
					err = errors.Join(err, fmt.Errorf("Incorrect port for frontend %s, got %v, want %v", key, fe.Address.Port(), want.Spec.Ports[0].Port))
				}
				if fe.Address.Protocol() != loadbalancer.L4Type(want.Spec.Ports[0].Protocol) {
					err = errors.Join(err, fmt.Errorf("Incorrect protocol for frontend %s, got %v, want %v", key, fe.Address.Protocol(), want.Spec.Ports[0].Protocol))
				}

				if fe.Status.Kind != reconciler.StatusKindDone {
					err = errors.Join(err, fmt.Errorf("Incorrect status for frontend %s, got %v, want %v", key, fe.Status.Kind, reconciler.StatusKindDone))
				}
				wantClusterService, ok := csMap[key]
				if !ok {
					err = errors.Join(err, fmt.Errorf("No remote ClusterService for frontend %s", key))
					continue
				}
				selected := 0
				for be := range fe.Backends {
					selected++
					if be.Source != source.ClusterMesh || be.ClusterID != wantClusterService.ClusterID {
						err = errors.Join(err, fmt.Errorf("Unexpected backend source for frontend %s: %s (cluster %d)", key, be.Source, be.ClusterID))
					}
				}
				if selected != len(wantClusterService.Backends) {
					err = errors.Join(err, fmt.Errorf("Incorrect selected backend count for frontend %s: got %d, want %d", key, selected, len(wantClusterService.Backends)))
				}
			}
		}
	}

	// Check backends
	{
		expectedNumBackends := len(expectedBackends)
		if backendsNo := writer.Backends().NumObjects(txn); backendsNo != expectedNumBackends {
			err = errors.Join(err, fmt.Errorf("Incorrect number of backends, got %d, want %d", backendsNo, expectedNumBackends))
		} else {
			for be := range writer.Backends().All(txn) {
				want, found := expectedBackends[backendKey{serviceName: be.ServiceName, address: be.Address}]
				if !found {
					err = errors.Join(err, fmt.Errorf("Unexpected backend %s for service %s", be.Address.StringWithProtocol(), be.ServiceName.String()))
					continue
				}

				if state, tmpErr := be.State.String(); tmpErr != nil || state != "active" {
					err = errors.Join(err, fmt.Errorf("Incorrect state for backend %v, got %q, want %q", be.Address.AddrCluster(), state, "active"))
				}
				if be.Source != source.ClusterMesh {
					err = errors.Join(err, fmt.Errorf("Incorrect source for backend %v, got %q, want %q", be.Address.AddrCluster(), be.Source, source.ClusterMesh))
				}
				if be.ClusterID != want.clusterID {
					err = errors.Join(err, fmt.Errorf("Incorrect cluster ID for backend %v, got %d, want %d", be.Address.AddrCluster(), be.ClusterID, want.clusterID))
				}
				if want.portName == "" {
					if len(be.PortNames) != 0 {
						err = errors.Join(err, fmt.Errorf("Incorrect port names for backend %v, got %v, want none", be.Address.AddrCluster(), be.PortNames))
					}
				} else if len(be.PortNames) != 1 || be.PortNames[0] != want.portName {
					err = errors.Join(err, fmt.Errorf("Incorrect port names for backend %v, got %v, want [%s]", be.Address.AddrCluster(), be.PortNames, want.portName))
				}
			}
		}
	}

	return err
}
