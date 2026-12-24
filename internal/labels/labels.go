// Copyright 2026 flytiger
// SPDX-License-Identifier: Apache-2.0

package labels

import (
	"fmt"
	"strconv"
	"strings"

	"k8s.io/klog/v2"

	"github.com/flytiger-eco/device-feature-discovery-for-sail/internal/discovery"
)

const (
	MigStrategyNone   = "none"
	MigStrategySingle = "single"
	MigStrategyMixed  = "mixed"
)

// Options controls one label-generation pass.
type Options struct {
	Resolver    Resolver
	MigStrategy string
	Timestamp   string
	Machine     string
}

// Build generates a complete label set. It never silently merges different
// whole-card models or memory sizes into one ambiguous product label.
func Build(snapshot *discovery.Snapshot, options Options) (Map, error) {
	labels := Map{}
	if options.Timestamp != "" {
		if err := labels.set(options.Resolver.Key("timestamp"), options.Timestamp); err != nil {
			return nil, err
		}
	}
	if snapshot == nil || len(snapshot.Cards) == 0 {
		return labels, nil
	}
	if options.Machine != "" {
		if err := labels.set(options.Resolver.Key("machine"), SanitizeValue(options.Machine)); err != nil {
			return nil, err
		}
	}
	if err := addDriverLabels(labels, options.Resolver, snapshot.DriverVersion); err != nil {
		return nil, err
	}
	capable := false
	for _, card := range snapshot.Cards {
		capable = capable || card.MigCapable
	}
	if err := labels.set(options.Resolver.Key("mig.capable"), strconv.FormatBool(capable)); err != nil {
		return nil, err
	}
	if err := addCliqueLabel(labels, options.Resolver, snapshot.Cards); err != nil {
		return nil, err
	}

	switch options.MigStrategy {
	case MigStrategyNone:
		if err := addFullCards(labels, options.Resolver, snapshot.Cards); err != nil {
			return nil, err
		}
	case MigStrategySingle:
		if err := labels.set(options.Resolver.Key("mig.strategy"), MigStrategySingle); err != nil {
			return nil, err
		}
		if err := addSingleStrategy(labels, options.Resolver, snapshot.Cards); err != nil {
			return nil, err
		}
	case MigStrategyMixed:
		if err := labels.set(options.Resolver.Key("mig.strategy"), MigStrategyMixed); err != nil {
			return nil, err
		}
		if err := addFullCards(labels, options.Resolver, snapshot.Cards); err != nil {
			return nil, err
		}
		if err := addMixedStrategy(labels, options.Resolver, snapshot.Cards); err != nil {
			return nil, err
		}
	default:
		return nil, fmt.Errorf("invalid MIG strategy %q", options.MigStrategy)
	}
	return labels, nil
}

func addCliqueLabel(labels Map, resolver Resolver, cards []discovery.Card) error {
	unique := make(map[string]struct{})
	for _, card := range cards {
		if card.Fabric == nil || card.Fabric.State != discovery.FabricStateCompleted {
			continue
		}
		if card.Fabric.ClusterUUID == "" || card.Fabric.ClusterUUID == "00000000-0000-0000-0000-000000000000" {
			continue
		}
		unique[fmt.Sprintf("%s.%d", card.Fabric.ClusterUUID, card.Fabric.CliqueID)] = struct{}{}
	}
	if len(unique) == 0 {
		return nil
	}
	if len(unique) > 1 {
		return fmt.Errorf("inconsistent PPU Fabric cliques detected: %v", unique)
	}
	for clique := range unique {
		return labels.set(resolver.Key("clique"), clique)
	}
	return nil
}

func addDriverLabels(labels Map, resolver Resolver, version string) error {
	version = strings.TrimSpace(version)
	if version == "" {
		return fmt.Errorf("HGML returned an empty driver version")
	}
	if err := labels.set(resolver.Key("driver-version.full"), SanitizeValue(version)); err != nil {
		return err
	}
	parts := strings.Split(version, ".")
	if len(parts) < 2 {
		klog.Warningf("Unrecognized PPU driver version %q; only the full-version label is published", version)
		return nil
	}
	for index, logical := range []string{"driver-version.major", "driver-version.minor", "driver-version.revision"} {
		if index >= len(parts) {
			if logical == "driver-version.revision" {
				if err := labels.set(resolver.Key(logical), ""); err != nil {
					return err
				}
			}
			break
		}
		part := numericPrefix(parts[index])
		if part == "" {
			klog.Warningf("Unrecognized PPU driver version component %q in %q", parts[index], version)
			break
		}
		if err := labels.set(resolver.Key(logical), part); err != nil {
			return err
		}
	}
	return nil
}

func numericPrefix(value string) string {
	end := 0
	for end < len(value) && value[end] >= '0' && value[end] <= '9' {
		end++
	}
	return value[:end]
}

func addFullCards(labels Map, resolver Resolver, cards []discovery.Card) error {
	card, err := homogeneousCard(cards)
	if err != nil {
		return err
	}
	return addResourceLabels(labels, resolver.Key, card.Name, "", card.MemoryMiB, len(cards), nil)
}

func homogeneousCard(cards []discovery.Card) (discovery.Card, error) {
	first := cards[0]
	for _, card := range cards[1:] {
		if card.Name != first.Name || (card.MemoryMiB != 0 && first.MemoryMiB != 0 && card.MemoryMiB != first.MemoryMiB) {
			return discovery.Card{}, fmt.Errorf("heterogeneous PPU cards detected: %q/%d MiB and %q/%d MiB", first.Name, first.MemoryMiB, card.Name, card.MemoryMiB)
		}
	}
	return first, nil
}

type keyFunc func(string) string

func addResourceLabels(labels Map, key keyFunc, model, profile string, memory uint64, count int, attributes *discovery.Attributes) error {
	parts := []string{model}
	if profile != "" {
		parts = append(parts, "MIG", profile)
	}
	values := map[string]string{
		"product": SanitizeValue(strings.Join(parts, "-")),
		"count":   strconv.Itoa(count), "replicas": "1", "sharing-strategy": "none",
	}
	for logical, value := range values {
		if err := labels.set(key(logical), value); err != nil {
			return err
		}
	}
	if memory != 0 {
		if err := labels.set(key("memory"), strconv.FormatUint(memory, 10)); err != nil {
			return err
		}
	}
	if attributes != nil {
		return addAttributes(labels, key, *attributes)
	}
	return nil
}

func addAttributes(labels Map, key keyFunc, attributes discovery.Attributes) error {
	values := map[string]string{
		"multiprocessors": strconv.FormatUint(uint64(attributes.Multiprocessors), 10),
		"slices.gi":       strconv.FormatUint(uint64(attributes.GPUInstanceSlices), 10),
		"slices.ci":       strconv.FormatUint(uint64(attributes.ComputeInstanceSlices), 10),
		"engines.copy":    strconv.FormatUint(uint64(attributes.CopyEngines), 10),
		"engines.decoder": strconv.FormatUint(uint64(attributes.DecoderEngines), 10),
		"engines.encoder": strconv.FormatUint(uint64(attributes.EncoderEngines), 10),
		"engines.jpeg":    strconv.FormatUint(uint64(attributes.JPEGEngines), 10),
		"engines.ofa":     strconv.FormatUint(uint64(attributes.OFAEngines), 10),
	}
	for name, value := range values {
		if err := labels.set(key(name), value); err != nil {
			return err
		}
	}
	return nil
}

func addSingleStrategy(labels Map, resolver Resolver, cards []discovery.Card) error {
	var enabled, disabled []discovery.Card
	var migs []discovery.MigDevice
	for _, card := range cards {
		if card.MigEnabled {
			enabled = append(enabled, card)
			migs = append(migs, card.MigDevices...)
		} else {
			disabled = append(disabled, card)
		}
	}
	if len(enabled) == 0 {
		return addFullCards(labels, resolver, cards)
	}
	invalid := len(disabled) != 0
	profiles := make(map[string]struct{})
	for _, card := range enabled {
		invalid = invalid || len(card.MigDevices) == 0
	}
	for _, mig := range migs {
		profiles[mig.Profile] = struct{}{}
	}
	invalid = invalid || len(profiles) != 1
	if invalid {
		klog.Warning("Invalid homogeneous MIG configuration for mig-strategy=single")
		return addInvalidSingle(labels, resolver, enabled[0].Name)
	}
	mig := migs[0]
	return addResourceLabels(labels, resolver.Key, mig.ParentName, mig.Profile, mig.Attributes.MemoryMiB, len(migs), &mig.Attributes)
}

func addInvalidSingle(labels Map, resolver Resolver, model string) error {
	values := map[string]string{
		"product": SanitizeValue(model + "-MIG-INVALID"), "count": "0",
		"replicas": "0", "sharing-strategy": "", "memory": "0",
	}
	for name, value := range values {
		if err := labels.set(resolver.Key(name), value); err != nil {
			return err
		}
	}
	return nil
}

func addMixedStrategy(labels Map, resolver Resolver, cards []discovery.Card) error {
	type group struct {
		device discovery.MigDevice
		count  int
	}
	groups := make(map[string]*group)
	for _, card := range cards {
		for _, mig := range card.MigDevices {
			if groups[mig.Profile] == nil {
				groups[mig.Profile] = &group{device: mig}
			}
			groups[mig.Profile].count++
		}
	}
	for profile, group := range groups {
		mig := group.device
		key := func(name string) string { return resolver.migKey(profile, name) }
		if err := addResourceLabels(labels, key, mig.ParentName, mig.Profile, mig.Attributes.MemoryMiB, group.count, &mig.Attributes); err != nil {
			return err
		}
	}
	return nil
}
