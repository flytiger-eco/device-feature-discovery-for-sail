// Copyright 2026 flytiger
// SPDX-License-Identifier: Apache-2.0

// Package discovery collects a hardware snapshot through HGML.
package discovery

// Source provides a point-in-time view of the local PPU devices.
type Source interface {
	Snapshot() (*Snapshot, error)
}

// Snapshot contains all hardware data needed by the label generator.
type Snapshot struct {
	DriverVersion string
	Cards         []Card
}

// Card describes one whole PPU card.
type Card struct {
	Name       string
	UUID       string
	MemoryMiB  uint64
	MigCapable bool
	MigEnabled bool
	MigDevices []MigDevice
	Fabric     *FabricInfo
}

// FabricInfo identifies an attached PPU Fabric clique.
type FabricInfo struct {
	ClusterUUID string
	CliqueID    uint32
	State       uint8
}

const FabricStateCompleted = 3

// MigDevice describes one active MIG instance.
type MigDevice struct {
	ParentName string
	Profile    string
	Attributes Attributes
}

// Attributes are the HGML MIG attributes exposed as node labels.
type Attributes struct {
	MemoryMiB             uint64
	Multiprocessors       uint32
	GPUInstanceSlices     uint32
	ComputeInstanceSlices uint32
	CopyEngines           uint32
	DecoderEngines        uint32
	EncoderEngines        uint32
	JPEGEngines           uint32
	OFAEngines            uint32
}
