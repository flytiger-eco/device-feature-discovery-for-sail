// Copyright 2026 flytiger
// SPDX-License-Identifier: Apache-2.0

// Package labels converts PPU hardware snapshots into Kubernetes node labels.
package labels

import (
	"fmt"
	"strings"

	"k8s.io/apimachinery/pkg/util/validation"
)

var knownKeys = map[string]struct{}{
	"timestamp": {}, "machine": {},
	"driver-version.full": {}, "driver-version.major": {},
	"driver-version.minor": {}, "driver-version.revision": {},
	"product": {}, "count": {}, "replicas": {}, "sharing-strategy": {}, "memory": {},
	"mig.capable": {}, "mig.strategy": {},
	"clique": {},
}

// Resolver maps logical label names to their final Kubernetes label keys.
type Resolver struct {
	Prefix    string
	MigPrefix string
	Overrides map[string]string
}

// NewResolver validates a resolver. An override is always a complete key and
// is never concatenated with Prefix.
func NewResolver(prefix, migPrefix string, overrides map[string]string) (Resolver, error) {
	r := Resolver{Prefix: strings.TrimSpace(prefix), MigPrefix: strings.TrimSpace(migPrefix), Overrides: make(map[string]string)}
	if r.Prefix == "" {
		return Resolver{}, fmt.Errorf("label prefix must not be empty")
	}
	if errs := validation.IsQualifiedName(r.Prefix); len(errs) != 0 {
		return Resolver{}, fmt.Errorf("invalid label prefix %q: %s", r.Prefix, strings.Join(errs, ", "))
	}
	if r.MigPrefix == "" {
		r.MigPrefix = r.Prefix + ".mig"
	}
	if errs := validation.IsQualifiedName(r.MigPrefix); len(errs) != 0 {
		return Resolver{}, fmt.Errorf("invalid MIG label prefix %q: %s", r.MigPrefix, strings.Join(errs, ", "))
	}
	for name, key := range overrides {
		if _, exists := knownKeys[name]; !exists {
			return Resolver{}, fmt.Errorf("unknown logical label %q in override", name)
		}
		key = strings.TrimSpace(key)
		if errs := validation.IsQualifiedName(key); len(errs) != 0 {
			return Resolver{}, fmt.Errorf("invalid override for %s: %q: %s", name, key, strings.Join(errs, ", "))
		}
		r.Overrides[name] = key
	}
	return r, nil
}

// Key returns the final key for a non-profile-specific logical label.
func (r Resolver) Key(name string) string {
	if key, exists := r.Overrides[name]; exists {
		return key
	}
	return join(r.Prefix, name)
}

func (r Resolver) migKey(profile, name string) string {
	return join(join(r.MigPrefix, SanitizeValue(profile)), name)
}

func join(prefix, name string) string {
	return strings.TrimSuffix(prefix, ".") + "." + name
}

// Map stores a label and rejects collisions introduced by custom overrides.
type Map map[string]string

func (m Map) set(key, value string) error {
	if previous, exists := m[key]; exists && previous != value {
		return fmt.Errorf("label key collision at %q: %q and %q", key, previous, value)
	}
	if errs := validation.IsQualifiedName(key); len(errs) != 0 {
		return fmt.Errorf("invalid generated label key %q: %s", key, strings.Join(errs, ", "))
	}
	if errs := validation.IsValidLabelValue(value); len(errs) != 0 {
		return fmt.Errorf("invalid value for label %q: %s", key, strings.Join(errs, ", "))
	}
	m[key] = value
	return nil
}
