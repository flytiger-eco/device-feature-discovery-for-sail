// Copyright 2026 flytiger
// SPDX-License-Identifier: Apache-2.0

// Package hgml provides the small, independent HGML binding needed by PPU
// feature discovery. The native library is resolved with dlopen at runtime;
// neither the library nor PPU hardware is needed to compile or test this package.
package hgml

import "unsafe"

// Return is an HGML status code.
type Return int32

const (
	Success               Return = 0
	ErrorUninitialized    Return = 1
	ErrorInvalidArgument  Return = 2
	ErrorNotSupported     Return = 3
	ErrorNotFound         Return = 6
	ErrorCorruptedInforom Return = 14
	ErrorDeviceIsLost     Return = 15
	ErrorResetRequired    Return = 16
	ErrorUnknown          Return = 999
	MigModeDisable               = 0
	MigModeEnable                = 1
)

// Device is an opaque whole-card or MIG-device handle.
type Device struct {
	handle unsafe.Pointer
}

// Valid reports whether the native handle is non-nil.
func (d Device) Valid() bool { return d.handle != nil }

// MemoryInfo mirrors hgmlMemory_v2_t. Sizes are bytes.
type MemoryInfo struct {
	Version  uint32
	Total    uint64
	Reserved uint64
	Free     uint64
	Used     uint64
}

// Attributes mirrors hgmlDeviceAttributes_t.
type Attributes struct {
	MultiprocessorCount       uint32
	SharedCopyEngineCount     uint32
	SharedDecoderCount        uint32
	SharedEncoderCount        uint32
	SharedJpegCount           uint32
	SharedOfaCount            uint32
	GpuInstanceSliceCount     uint32
	ComputeInstanceSliceCount uint32
	MemorySizeMiB             uint64
}

// GpuFabricInfoV mirrors the native HGML gpuFabricInfo v3 structure.
type GpuFabricInfoV struct {
	Version       uint32
	ClusterUUID   [16]uint8
	Status        int32
	CliqueID      uint32
	State         uint8
	HealthMask    uint32
	HealthSummary uint8
	_             [3]byte
}

const (
	GpuFabricStateNotSupported uint8 = 0
	GpuFabricStateNotStarted   uint8 = 1
	GpuFabricStateInProgress   uint8 = 2
	GpuFabricStateCompleted    uint8 = 3
)
