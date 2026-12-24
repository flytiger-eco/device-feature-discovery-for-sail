// Copyright 2026 flytiger
// SPDX-License-Identifier: Apache-2.0

package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/flytiger-eco/device-feature-discovery-for-sail/internal/config"
	"github.com/flytiger-eco/device-feature-discovery-for-sail/internal/discovery"
	labelmanager "github.com/flytiger-eco/device-feature-discovery-for-sail/internal/labels"
)

type fakeSource struct {
	snapshot *discovery.Snapshot
	err      error
}

func (f fakeSource) Snapshot() (*discovery.Snapshot, error) { return f.snapshot, f.err }

type capturedOutput struct {
	mu     sync.Mutex
	labels []map[string]string
}

func (c *capturedOutput) Output(_ context.Context, labels map[string]string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.labels = append(c.labels, labels)
	return nil
}
func (c *capturedOutput) Cleanup() error { return nil }

func testRunnerConfig(t *testing.T) (config.Config, labelmanager.Resolver) {
	t.Helper()
	cfg := config.Defaults()
	cfg.OutputMode = "file"
	cfg.Oneshot = true
	cfg.MachineTypeFile = ""
	resolver, err := labelmanager.NewResolver("example.com/ppu", "", nil)
	require.NoError(t, err)
	return cfg, resolver
}

func TestRunnerOneshot(t *testing.T) {
	cfg, resolver := testRunnerConfig(t)
	machine := filepath.Join("..", "..", ".tmp", "machine-type")
	require.NoError(t, os.MkdirAll(filepath.Dir(machine), 0o755))
	require.NoError(t, os.WriteFile(machine, []byte("Test Machine\n"), 0o600))
	t.Cleanup(func() { _ = os.Remove(machine) })
	cfg.MachineTypeFile = machine
	publisher := &capturedOutput{}
	r := runner{config: cfg, resolver: resolver, output: publisher, source: fakeSource{snapshot: &discovery.Snapshot{
		DriverVersion: "1.2.3", Cards: []discovery.Card{{Name: "PPU-X", MemoryMiB: 1024}},
	}}}
	require.NoError(t, r.run(context.Background()))
	require.Len(t, publisher.labels, 1)
	require.Equal(t, "PPU-X", publisher.labels[0]["example.com/ppu.product"])
	require.Equal(t, "Test-Machine", publisher.labels[0]["example.com/ppu.machine"])
}

func TestRunnerDiscoveryFailurePolicy(t *testing.T) {
	for _, test := range []struct {
		name         string
		failOnError  bool
		expectError  bool
		expectLabels int
	}{
		{name: "fail", failOnError: true, expectError: true},
		{name: "degrade", failOnError: false, expectLabels: 1},
	} {
		t.Run(test.name, func(t *testing.T) {
			cfg, resolver := testRunnerConfig(t)
			cfg.FailOnInitError = test.failOnError
			publisher := &capturedOutput{}
			r := runner{config: cfg, resolver: resolver, output: publisher, source: fakeSource{err: fmt.Errorf("no HGML")}}
			err := r.run(context.Background())
			if test.expectError {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			require.Len(t, publisher.labels, 1)
			require.Len(t, publisher.labels[0], test.expectLabels)
			require.Contains(t, publisher.labels[0], "example.com/ppu.timestamp")
		})
	}
}
