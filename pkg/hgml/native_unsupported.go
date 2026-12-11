//go:build !linux || !cgo

// Copyright 2026 flytiger
// SPDX-License-Identifier: Apache-2.0

package hgml

import "fmt"

func nativeLoad(path string, dependencies []string) error {
	return fmt.Errorf("HGML requires Linux with cgo; cannot load %s", path)
}
func nativeInit() Return                                { return ErrorUnknown }
func nativeShutdown() Return                            { return Success }
func nativeErrorString(Return) string                   { return "HGML requires Linux with cgo" }
func nativeDeviceGetCount() (int, Return)               { return 0, ErrorUnknown }
func nativeDeviceGetHandleByIndex(int) (Device, Return) { return Device{}, ErrorUnknown }
func nativeGetUUID(Device, int) (string, Return)        { return "", ErrorUnknown }
func nativeGetName(Device, int) (string, Return)        { return "", ErrorUnknown }
func nativeSystemGetDriverVersion(int) (string, Return) { return "", ErrorUnknown }
func nativeGetMemoryInfo(Device) (MemoryInfo, Return)   { return MemoryInfo{}, ErrorUnknown }
func nativeGetMaxMigDeviceCount(Device) (int, Return)   { return 0, ErrorUnknown }
func nativeGetMigMode(Device) (int, int, Return)        { return 0, 0, ErrorUnknown }
func nativeGetMigDeviceHandleByIndex(Device, int) (Device, Return) {
	return Device{}, ErrorUnknown
}
func nativeGetGpuInstanceID(Device) (int, Return)     { return 0, ErrorUnknown }
func nativeGetComputeInstanceID(Device) (int, Return) { return 0, ErrorUnknown }
func nativeGetAttributes(Device) (Attributes, Return) { return Attributes{}, ErrorUnknown }

func nativeGetGpuFabricInfoV(Device) (GpuFabricInfoV, Return) {
	return GpuFabricInfoV{}, ErrorNotSupported
}
