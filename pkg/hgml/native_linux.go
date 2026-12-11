//go:build linux && cgo

// Copyright 2026 flytiger
// SPDX-License-Identifier: Apache-2.0

package hgml

/*
#cgo LDFLAGS: -ldl
#include "hgmlc.h"
#include <stdlib.h>
*/
import "C"

import (
	"fmt"
	"unsafe"
)

func nativeLoad(path string, dependencies []string) error {
	for _, dependency := range dependencies {
		name := C.CString(dependency)
		ok := C.pfd_hgml_dep_load(name)
		C.free(unsafe.Pointer(name))
		if ok == 0 {
			return fmt.Errorf("dependency %s is not loadable: %s", dependency, C.GoString(C.pfd_hgml_dlerror()))
		}
	}
	name := C.CString(path)
	defer C.free(unsafe.Pointer(name))
	if C.pfd_hgml_load(name) == 0 {
		if missing := int(C.pfd_hgml_missing_count()); missing > 0 {
			return fmt.Errorf("%s: %d required symbols are missing", path, missing)
		}
		return fmt.Errorf("cannot load %s: %s", path, C.GoString(C.pfd_hgml_dlerror()))
	}
	setLoadError(nil)
	return nil
}

func nativeInit() Return     { return Return(C.pfd_hgml_init()) }
func nativeShutdown() Return { return Return(C.pfd_hgml_shutdown()) }

func nativeErrorString(code Return) string {
	return C.GoString(C.pfd_hgml_error_string(C.hgmlReturn_t(code)))
}

func nativeDeviceGetCount() (int, Return) {
	var count C.uint
	ret := Return(C.pfd_hgml_get_count(&count))
	return int(count), ret
}

func nativeDeviceGetHandleByIndex(index int) (Device, Return) {
	var handle C.hgmlDevice_t
	ret := Return(C.pfd_hgml_get_handle(C.uint(index), &handle))
	return Device{handle: unsafe.Pointer(handle)}, ret
}

func nativeString(call func(*C.char, C.uint) Return, size int) (string, Return) {
	buffer := make([]C.char, size)
	ret := call(&buffer[0], C.uint(len(buffer)))
	return C.GoString(&buffer[0]), ret
}

func nativeGetUUID(device Device, size int) (string, Return) {
	handle := C.hgmlDevice_t(device.handle)
	return nativeString(func(buffer *C.char, length C.uint) Return {
		return Return(C.pfd_hgml_get_uuid(handle, buffer, length))
	}, size)
}

func nativeGetName(device Device, size int) (string, Return) {
	handle := C.hgmlDevice_t(device.handle)
	return nativeString(func(buffer *C.char, length C.uint) Return {
		return Return(C.pfd_hgml_get_name(handle, buffer, length))
	}, size)
}

func nativeSystemGetDriverVersion(size int) (string, Return) {
	return nativeString(func(buffer *C.char, length C.uint) Return {
		return Return(C.pfd_hgml_driver_version(buffer, length))
	}, size)
}

func nativeGetMemoryInfo(device Device) (MemoryInfo, Return) {
	var memory C.hgmlMemoryV2
	memory.version = C.uint(unsafe.Sizeof(memory)) | (2 << 24)
	ret := Return(C.pfd_hgml_get_memory(C.hgmlDevice_t(device.handle), &memory))
	return MemoryInfo{
		Version: uint32(memory.version), Total: uint64(memory.total),
		Reserved: uint64(memory.reserved), Free: uint64(memory.free), Used: uint64(memory.used),
	}, ret
}

func nativeGetMaxMigDeviceCount(device Device) (int, Return) {
	var count C.uint
	ret := Return(C.pfd_hgml_max_mig(C.hgmlDevice_t(device.handle), &count))
	return int(count), ret
}

func nativeGetMigMode(device Device) (int, int, Return) {
	var current, pending C.uint
	ret := Return(C.pfd_hgml_mig_mode(C.hgmlDevice_t(device.handle), &current, &pending))
	return int(current), int(pending), ret
}

func nativeGetMigDeviceHandleByIndex(device Device, index int) (Device, Return) {
	var handle C.hgmlDevice_t
	ret := Return(C.pfd_hgml_mig_handle(C.hgmlDevice_t(device.handle), C.uint(index), &handle))
	return Device{handle: unsafe.Pointer(handle)}, ret
}

func nativeGetGpuInstanceID(device Device) (int, Return) {
	var id C.uint
	ret := Return(C.pfd_hgml_gi_id(C.hgmlDevice_t(device.handle), &id))
	return int(id), ret
}

func nativeGetComputeInstanceID(device Device) (int, Return) {
	var id C.uint
	ret := Return(C.pfd_hgml_ci_id(C.hgmlDevice_t(device.handle), &id))
	return int(id), ret
}

func nativeGetAttributes(device Device) (Attributes, Return) {
	var attributes C.hgmlDeviceAttributes
	ret := Return(C.pfd_hgml_attributes(C.hgmlDevice_t(device.handle), &attributes))
	return Attributes{
		MultiprocessorCount:       uint32(attributes.multiprocessorCount),
		SharedCopyEngineCount:     uint32(attributes.sharedCopyEngineCount),
		SharedDecoderCount:        uint32(attributes.sharedDecoderCount),
		SharedEncoderCount:        uint32(attributes.sharedEncoderCount),
		SharedJpegCount:           uint32(attributes.sharedJpegCount),
		SharedOfaCount:            uint32(attributes.sharedOfaCount),
		GpuInstanceSliceCount:     uint32(attributes.gpuInstanceSliceCount),
		ComputeInstanceSliceCount: uint32(attributes.computeInstanceSliceCount),
		MemorySizeMiB:             uint64(attributes.memorySizeMB),
	}, ret
}

func nativeGetGpuFabricInfoV(device Device) (GpuFabricInfoV, Return) {
	var fabric C.hgmlGpuFabricInfoV3
	fabric.version = C.uint(unsafe.Sizeof(fabric)) | (3 << 24)
	ret := Return(C.pfd_hgml_get_fabric(C.hgmlDevice_t(device.handle), &fabric))
	info := GpuFabricInfoV{
		Version: uint32(fabric.version), Status: int32(fabric.status),
		CliqueID: uint32(fabric.cliqueId), State: uint8(fabric.state),
		HealthMask: uint32(fabric.healthMask), HealthSummary: uint8(fabric.healthSummary),
	}
	copy(info.ClusterUUID[:], (*[16]byte)(unsafe.Pointer(&fabric.clusterUuid))[:])
	return info, ret
}
