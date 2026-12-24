// Copyright 2026 flytiger
// SPDX-License-Identifier: Apache-2.0

// Package config contains command-line configuration and validation.
package config

import (
	"fmt"
	"math"
	"strings"
	"time"
)

// Config is the process configuration.
type Config struct {
	MigStrategy     string
	FailOnInitError bool
	Oneshot         bool
	NoTimestamp     bool
	SleepInterval   string
	OutputFile      string
	MachineTypeFile string
	OutputMode      string
	LabelPrefix     string
	MigLabelPrefix  string
	LabelOverrides  []string
	HGMLLibPaths    []string
	Kubeconfig      string
	NodeName        string
}

// Defaults returns the documented process defaults.
func Defaults() Config {
	return Config{
		MigStrategy: "none", FailOnInitError: true, SleepInterval: "60s",
		OutputFile:      "/var/lib/device-feature-discovery-for-sail/labels",
		MachineTypeFile: "/sys/class/dmi/id/product_name",
		OutputMode:      "node", LabelPrefix: "ppu",
	}
}

// Interval parses a duration or the special value "infinite".
func (c Config) Interval() (time.Duration, bool, error) {
	if strings.EqualFold(strings.TrimSpace(c.SleepInterval), "infinite") {
		return 0, true, nil
	}
	interval, err := time.ParseDuration(c.SleepInterval)
	if err != nil {
		return 0, false, fmt.Errorf("invalid sleep interval %q: %w", c.SleepInterval, err)
	}
	if interval < 0 || interval > time.Duration(math.MaxInt64) {
		return 0, false, fmt.Errorf("sleep interval must be non-negative")
	}
	return interval, false, nil
}

// Validate validates values shared by all output modes.
func (c Config) Validate() error {
	switch c.MigStrategy {
	case "none", "single", "mixed":
	default:
		return fmt.Errorf("invalid MIG strategy %q", c.MigStrategy)
	}
	switch c.OutputMode {
	case "node", "file":
	default:
		return fmt.Errorf("invalid output mode %q; expected node or file", c.OutputMode)
	}
	if c.OutputMode == "node" && strings.TrimSpace(c.NodeName) == "" {
		return fmt.Errorf("node name is required in node output mode")
	}
	_, _, err := c.Interval()
	return err
}

// Overrides parses repeated logical-name=full-key options.
func (c Config) Overrides() (map[string]string, error) {
	overrides := make(map[string]string, len(c.LabelOverrides))
	for _, item := range c.LabelOverrides {
		name, key, found := strings.Cut(item, "=")
		name, key = strings.TrimSpace(name), strings.TrimSpace(key)
		if !found || name == "" || key == "" {
			return nil, fmt.Errorf("invalid label override %q; expected logical-name=full-key", item)
		}
		if _, exists := overrides[name]; exists {
			return nil, fmt.Errorf("label override for %q was specified more than once", name)
		}
		overrides[name] = key
	}
	return overrides, nil
}
