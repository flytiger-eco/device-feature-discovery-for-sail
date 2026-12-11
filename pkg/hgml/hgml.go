// Copyright 2026 flytiger
// SPDX-License-Identifier: Apache-2.0

package hgml

const (
	uuidBufferSize   = 96
	nameBufferSize   = 96
	driverBufferSize = 96
)

// LibraryName is the library path used by Init. It may be a bare soname or an
// absolute path. It must be set before the first successful load.
var LibraryName = "libhgml.so"

// DepLibraryNames are loaded before HGML. Pre-loading libuki is intentional:
// some HGML versions crash instead of returning an error when it is absent.
var DepLibraryNames = []string{"libuki.so"}

// Init dynamically loads and initializes HGML.
func Init() Return {
	if err := nativeLoad(LibraryName, DepLibraryNames); err != nil {
		setLoadError(err)
		return ErrorUnknown
	}
	return nativeInit()
}

// Shutdown calls hgmlShutdown. Callers should only use it during process exit.
func Shutdown() Return { return nativeShutdown() }

// LoadError returns the latest dynamic-loader error.
func LoadError() string { return getLoadError() }

// ErrorString describes an HGML status code.
func ErrorString(r Return) string { return nativeErrorString(r) }

// DeviceGetCount returns the number of visible whole-card devices.
func DeviceGetCount() (int, Return) { return nativeDeviceGetCount() }

// DeviceGetHandleByIndex returns a whole-card device by index.
func DeviceGetHandleByIndex(index int) (Device, Return) {
	return nativeDeviceGetHandleByIndex(index)
}

// SystemGetDriverVersion returns the PPU driver version.
func SystemGetDriverVersion() (string, Return) {
	return nativeSystemGetDriverVersion(driverBufferSize)
}
