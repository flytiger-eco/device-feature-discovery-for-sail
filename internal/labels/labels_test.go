// Copyright 2026 flytiger
// SPDX-License-Identifier: Apache-2.0

package labels

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/flytiger-eco/device-feature-discovery-for-sail/internal/discovery"
)

func testResolver(t *testing.T) Resolver {
	t.Helper()
	resolver, err := NewResolver("example.com/ppu", "", nil)
	require.NoError(t, err)
	return resolver
}

func TestBuildWholeCards(t *testing.T) {
	snapshot := &discovery.Snapshot{
		DriverVersion: "1.12.16",
		Cards: []discovery.Card{
			{Name: "PPU X", MemoryMiB: 98304, MigCapable: true, Fabric: &discovery.FabricInfo{ClusterUUID: "01234567-89AB-CDEF-0123-456789ABCDEF", CliqueID: 1234, State: discovery.FabricStateCompleted}},
			{Name: "PPU X", MemoryMiB: 98304, Fabric: &discovery.FabricInfo{ClusterUUID: "01234567-89AB-CDEF-0123-456789ABCDEF", CliqueID: 1234, State: discovery.FabricStateCompleted}},
		},
	}
	labels, err := Build(snapshot, Options{Resolver: testResolver(t), MigStrategy: "none", Timestamp: "123", Machine: "Test Server"})
	require.NoError(t, err)
	require.Equal(t, "123", labels["example.com/ppu.timestamp"])
	require.Equal(t, "Test-Server", labels["example.com/ppu.machine"])
	require.Equal(t, "1.12.16", labels["example.com/ppu.driver-version.full"])
	require.Equal(t, "1", labels["example.com/ppu.driver-version.major"])
	require.Equal(t, "12", labels["example.com/ppu.driver-version.minor"])
	require.Equal(t, "16", labels["example.com/ppu.driver-version.revision"])
	require.Equal(t, "PPU-X", labels["example.com/ppu.product"])
	require.Equal(t, "2", labels["example.com/ppu.count"])
	require.Equal(t, "98304", labels["example.com/ppu.memory"])
	require.Equal(t, "true", labels["example.com/ppu.mig.capable"])
	require.Equal(t, "01234567-89AB-CDEF-0123-456789ABCDEF.1234", labels["example.com/ppu.clique"])
}

func TestBuildFabricStates(t *testing.T) {
	base := discovery.Card{Name: "PPU-X"}
	snapshot := &discovery.Snapshot{DriverVersion: "1.2", Cards: []discovery.Card{base}}
	labels, err := Build(snapshot, Options{Resolver: testResolver(t), MigStrategy: "none"})
	require.NoError(t, err)
	require.NotContains(t, labels, "example.com/ppu.clique")

	snapshot.Cards[0].Fabric = &discovery.FabricInfo{ClusterUUID: "UUID-A", CliqueID: 1, State: 2}
	labels, err = Build(snapshot, Options{Resolver: testResolver(t), MigStrategy: "none"})
	require.NoError(t, err)
	require.NotContains(t, labels, "example.com/ppu.clique")

	snapshot.Cards = append(snapshot.Cards, discovery.Card{Name: "PPU-X", Fabric: &discovery.FabricInfo{ClusterUUID: "UUID-B", CliqueID: 2, State: discovery.FabricStateCompleted}})
	snapshot.Cards[0].Fabric = &discovery.FabricInfo{ClusterUUID: "UUID-A", CliqueID: 1, State: discovery.FabricStateCompleted}
	_, err = Build(snapshot, Options{Resolver: testResolver(t), MigStrategy: "none"})
	require.ErrorContains(t, err, "inconsistent PPU Fabric")
}

func TestBuildNoDevices(t *testing.T) {
	labels, err := Build(&discovery.Snapshot{}, Options{Resolver: testResolver(t), MigStrategy: "none", Timestamp: "123"})
	require.NoError(t, err)
	require.Equal(t, Map{"example.com/ppu.timestamp": "123"}, labels)
}

func TestBuildRejectsHeterogeneousCards(t *testing.T) {
	snapshot := &discovery.Snapshot{DriverVersion: "1.2", Cards: []discovery.Card{{Name: "A"}, {Name: "B"}}}
	_, err := Build(snapshot, Options{Resolver: testResolver(t), MigStrategy: "none"})
	require.ErrorContains(t, err, "heterogeneous")
}

func TestBuildSingleMIG(t *testing.T) {
	attributes := discovery.Attributes{MemoryMiB: 10240, Multiprocessors: 8, GPUInstanceSlices: 1, ComputeInstanceSlices: 2}
	snapshot := &discovery.Snapshot{DriverVersion: "1.2", Cards: []discovery.Card{{
		Name: "PPU-X", MigCapable: true, MigEnabled: true,
		MigDevices: []discovery.MigDevice{{ParentName: "PPU-X", Profile: "1g.10gb", Attributes: attributes}},
	}}}
	labels, err := Build(snapshot, Options{Resolver: testResolver(t), MigStrategy: "single"})
	require.NoError(t, err)
	require.Equal(t, "PPU-X-MIG-1g.10gb", labels["example.com/ppu.product"])
	require.Equal(t, "1", labels["example.com/ppu.count"])
	require.Equal(t, "10240", labels["example.com/ppu.memory"])
	require.Equal(t, "8", labels["example.com/ppu.multiprocessors"])
	require.Equal(t, "1", labels["example.com/ppu.slices.gi"])
	require.Equal(t, "single", labels["example.com/ppu.mig.strategy"])
}

func TestBuildSingleMIGInvalid(t *testing.T) {
	snapshot := &discovery.Snapshot{DriverVersion: "1.2", Cards: []discovery.Card{
		{Name: "PPU-X", MigEnabled: true}, {Name: "PPU-X"},
	}}
	labels, err := Build(snapshot, Options{Resolver: testResolver(t), MigStrategy: "single"})
	require.NoError(t, err)
	require.Equal(t, "PPU-X-MIG-INVALID", labels["example.com/ppu.product"])
	require.Equal(t, "0", labels["example.com/ppu.count"])
	require.Equal(t, "0", labels["example.com/ppu.replicas"])
}

func TestBuildMixedMIG(t *testing.T) {
	snapshot := &discovery.Snapshot{DriverVersion: "1.2", Cards: []discovery.Card{{
		Name: "PPU-X", MemoryMiB: 98304, MigEnabled: true,
		MigDevices: []discovery.MigDevice{
			{ParentName: "PPU-X", Profile: "1g.10gb", Attributes: discovery.Attributes{MemoryMiB: 10240}},
			{ParentName: "PPU-X", Profile: "2g.20gb", Attributes: discovery.Attributes{MemoryMiB: 20480}},
		},
	}}}
	labels, err := Build(snapshot, Options{Resolver: testResolver(t), MigStrategy: "mixed"})
	require.NoError(t, err)
	require.Equal(t, "1", labels["example.com/ppu.count"])
	require.Equal(t, "1", labels["example.com/ppu.mig.1g.10gb.count"])
	require.Equal(t, "10240", labels["example.com/ppu.mig.1g.10gb.memory"])
	require.Equal(t, "PPU-X-MIG-2g.20gb", labels["example.com/ppu.mig.2g.20gb.product"])
}

func TestBuildDetectsOverrideCollision(t *testing.T) {
	resolver, err := NewResolver("example.com/ppu", "", map[string]string{
		"count": "custom/key", "product": "custom/key",
	})
	require.NoError(t, err)
	snapshot := &discovery.Snapshot{DriverVersion: "1.2", Cards: []discovery.Card{{Name: "PPU-X"}}}
	_, err = Build(snapshot, Options{Resolver: resolver, MigStrategy: "none"})
	require.ErrorContains(t, err, "collision")
}
