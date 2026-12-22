// Copyright 2026 flytiger
// SPDX-License-Identifier: Apache-2.0

package discovery

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"k8s.io/klog/v2"

	"github.com/flytiger-eco/device-feature-discovery-for-sail/pkg/hgml"
)

const fallbackLibrary = "/opt/ppu/lib/libhgml.so"

// HGML discovers devices through this repository's own HGML binding.
type HGML struct {
	libraryPaths []string
	mu           sync.Mutex
	initialized  bool
}

// NewHGML creates an HGML source. Paths may be library files or directories.
func NewHGML(libraryPaths []string) *HGML {
	if len(libraryPaths) == 0 {
		libraryPaths = []string{"/host/usr/lib64", "/host/usr/lib"}
	}
	return &HGML{libraryPaths: append([]string(nil), libraryPaths...)}
}

func (h *HGML) initialize() error {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.initialized {
		return nil
	}

	libraries, err := findLibraries(h.libraryPaths)
	if err != nil {
		return err
	}
	if dependency := findFirstFile(h.libraryPaths, "libuki.so"); dependency != "" {
		if resolved, err := filepath.EvalSymlinks(dependency); err == nil {
			dependency = resolved
		}
		hgml.DepLibraryNames = []string{dependency}
	}

	var errs []string
	for _, library := range libraries {
		hgml.LibraryName = library
		if ret := hgml.Init(); ret != hgml.Success {
			detail := hgml.ErrorString(ret)
			if hgml.LoadError() != "" {
				detail = hgml.LoadError()
			}
			errs = append(errs, fmt.Sprintf("%s: %s", library, detail))
			continue
		}
		if _, ret := hgml.DeviceGetCount(); ret != hgml.Success {
			errs = append(errs, fmt.Sprintf("%s: device count: %s", library, hgml.ErrorString(ret)))
			continue
		}
		h.initialized = true
		klog.Infof("HGML library selected: %s", library)
		return nil
	}
	return fmt.Errorf("failed to initialize HGML: %s", strings.Join(errs, "; "))
}

// Snapshot initializes HGML when necessary and collects the current devices.
func (h *HGML) Snapshot() (*Snapshot, error) {
	if err := h.initialize(); err != nil {
		return nil, err
	}
	driver, ret := hgml.SystemGetDriverVersion()
	if ret != hgml.Success {
		return nil, hgmlError("get driver version", ret)
	}
	count, ret := hgml.DeviceGetCount()
	if ret != hgml.Success {
		return nil, hgmlError("get device count", ret)
	}
	snapshot := &Snapshot{DriverVersion: strings.TrimSpace(driver)}
	for index := 0; index < count; index++ {
		device, ret := hgml.DeviceGetHandleByIndex(index)
		if ret != hgml.Success {
			return nil, hgmlError(fmt.Sprintf("get device %d", index), ret)
		}
		card, err := discoverCard(device)
		if err != nil {
			return nil, fmt.Errorf("device %d: %w", index, err)
		}
		snapshot.Cards = append(snapshot.Cards, card)
	}
	return snapshot, nil
}

func discoverCard(device hgml.Device) (Card, error) {
	name, ret := device.GetName()
	if ret != hgml.Success {
		return Card{}, hgmlError("get product name", ret)
	}
	card := Card{Name: strings.TrimSpace(name)}
	if uuid, ret := device.GetUUID(); ret == hgml.Success {
		card.UUID = uuid
	}
	if memory, ret := device.GetMemoryInfo(); ret == hgml.Success {
		card.MemoryMiB = memory.Total / (1024 * 1024)
	} else {
		klog.Warningf("Unable to read PPU memory: %s", hgml.ErrorString(ret))
	}
	fabric, ret := device.GetGpuFabricInfoV()
	switch ret {
	case hgml.Success:
		if fabric.State != hgml.GpuFabricStateNotSupported {
			card.Fabric = &FabricInfo{
				ClusterUUID: formatClusterUUID(fabric.ClusterUUID),
				CliqueID:    fabric.CliqueID, State: fabric.State,
			}
		}
	case hgml.ErrorNotSupported, hgml.ErrorNotFound:
	default:
		return Card{}, hgmlError("get Fabric information", ret)
	}

	maxMIG, ret := device.GetMaxMigDeviceCount()
	switch ret {
	case hgml.Success:
		card.MigCapable = maxMIG > 0
	case hgml.ErrorNotSupported, hgml.ErrorNotFound:
		return card, nil
	default:
		return Card{}, hgmlError("get MIG capability", ret)
	}
	current, _, ret := device.GetMigMode()
	switch ret {
	case hgml.Success:
		card.MigEnabled = current == hgml.MigModeEnable
	case hgml.ErrorNotSupported, hgml.ErrorNotFound:
		return card, nil
	default:
		return Card{}, hgmlError("get MIG mode", ret)
	}
	if !card.MigEnabled {
		return card, nil
	}
	for index := 0; index < maxMIG; index++ {
		mig, ret := device.GetMigDeviceHandleByIndex(index)
		if ret == hgml.ErrorNotFound {
			continue
		}
		if ret != hgml.Success {
			return Card{}, hgmlError(fmt.Sprintf("get MIG device %d", index), ret)
		}
		profile, ret := mig.GetName()
		if ret != hgml.Success {
			return Card{}, hgmlError("get MIG profile", ret)
		}
		attributes, ret := mig.GetAttributes()
		if ret != hgml.Success {
			return Card{}, hgmlError("get MIG attributes", ret)
		}
		card.MigDevices = append(card.MigDevices, MigDevice{
			ParentName: card.Name,
			Profile:    strings.ReplaceAll(strings.TrimSpace(profile), "+", "."),
			Attributes: Attributes{
				MemoryMiB:             attributes.MemorySizeMiB,
				Multiprocessors:       attributes.MultiprocessorCount,
				GPUInstanceSlices:     attributes.GpuInstanceSliceCount,
				ComputeInstanceSlices: attributes.ComputeInstanceSliceCount,
				CopyEngines:           attributes.SharedCopyEngineCount,
				DecoderEngines:        attributes.SharedDecoderCount,
				EncoderEngines:        attributes.SharedEncoderCount,
				JPEGEngines:           attributes.SharedJpegCount,
				OFAEngines:            attributes.SharedOfaCount,
			},
		})
	}
	return card, nil
}

func formatClusterUUID(uuid [16]byte) string {
	return fmt.Sprintf("%X-%X-%X-%X-%X", uuid[0:4], uuid[4:6], uuid[6:8], uuid[8:10], uuid[10:16])
}

func hgmlError(operation string, ret hgml.Return) error {
	return fmt.Errorf("%s: %s (code %d)", operation, hgml.ErrorString(ret), ret)
}

func findLibraries(paths []string) ([]string, error) {
	if len(paths) == 0 {
		paths = []string{"/host/usr/lib64", "/host/usr/lib"}
	}
	var libraries []string
	for _, root := range paths {
		libraries = append(libraries, findNamedFiles(root, "libhgml.so")...)
	}
	libraries = append(libraries, findNamedFiles(fallbackLibrary, "libhgml.so")...)
	libraries = uniqueStrings(libraries)
	if len(libraries) == 0 {
		return nil, fmt.Errorf("libhgml.so not found in %v (fallback %s)", paths, fallbackLibrary)
	}
	return libraries, nil
}

func findFirstFile(paths []string, name string) string {
	for _, root := range paths {
		if files := findNamedFiles(root, name); len(files) > 0 {
			return files[0]
		}
	}
	return ""
}

func findNamedFiles(root, name string) []string {
	info, err := os.Stat(root)
	if err != nil {
		return nil
	}
	if !info.IsDir() {
		if filepath.Base(root) == name && info.Mode().IsRegular() && info.Size() > 0 {
			return []string{root}
		}
		return nil
	}
	var files []string
	_ = filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if entry.IsDir() || entry.Name() != name {
			return nil
		}
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() && info.Size() > 0 {
			files = append(files, path)
		}
		return nil
	})
	sort.Strings(files)
	return files
}

func uniqueStrings(values []string) []string {
	seen := make(map[string]struct{}, len(values))
	result := make([]string, 0, len(values))
	for _, value := range values {
		if _, exists := seen[value]; exists {
			continue
		}
		seen[value] = struct{}{}
		result = append(result, value)
	}
	return result
}
