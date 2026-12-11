// Copyright 2026 flytiger
// SPDX-License-Identifier: Apache-2.0

package hgml

// GetUUID returns the device UUID.
func (d Device) GetUUID() (string, Return) { return nativeGetUUID(d, uuidBufferSize) }

// GetName returns a whole-card product name or a MIG profile name.
func (d Device) GetName() (string, Return) { return nativeGetName(d, nameBufferSize) }

// GetMemoryInfo returns memory information for a whole card.
func (d Device) GetMemoryInfo() (MemoryInfo, Return) { return nativeGetMemoryInfo(d) }

// GetMaxMigDeviceCount returns the maximum MIG instance count. A positive
// result indicates MIG capability.
func (d Device) GetMaxMigDeviceCount() (int, Return) { return nativeGetMaxMigDeviceCount(d) }

// GetMigMode returns current and pending MIG modes.
func (d Device) GetMigMode() (int, int, Return) { return nativeGetMigMode(d) }

// GetMigDeviceHandleByIndex returns a MIG handle by its per-card index.
func (d Device) GetMigDeviceHandleByIndex(index int) (Device, Return) {
	return nativeGetMigDeviceHandleByIndex(d, index)
}

// GetGpuInstanceId returns the GI ID of a MIG device.
func (d Device) GetGpuInstanceId() (int, Return) { return nativeGetGpuInstanceID(d) }

// GetComputeInstanceId returns the CI ID of a MIG device.
func (d Device) GetComputeInstanceId() (int, Return) { return nativeGetComputeInstanceID(d) }

// GetAttributes returns MIG profile attributes.
func (d Device) GetAttributes() (Attributes, Return) { return nativeGetAttributes(d) }

// GetGpuFabricInfoV returns the Fabric cluster UUID, clique and state.
func (d Device) GetGpuFabricInfoV() (GpuFabricInfoV, Return) {
	return nativeGetGpuFabricInfoV(d)
}
