// Copyright 2026 flytiger
// SPDX-License-Identifier: Apache-2.0

package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestInterval(t *testing.T) {
	cfg := Defaults()
	interval, infinite, err := cfg.Interval()
	require.NoError(t, err)
	require.False(t, infinite)
	require.Equal(t, time.Minute, interval)
	cfg.SleepInterval = "infinite"
	_, infinite, err = cfg.Interval()
	require.NoError(t, err)
	require.True(t, infinite)
	cfg.SleepInterval = "invalid"
	_, _, err = cfg.Interval()
	require.Error(t, err)
}

func TestDefaultLabelPrefix(t *testing.T) {
	require.Equal(t, "ppu", Defaults().LabelPrefix)
}

func TestOverrides(t *testing.T) {
	cfg := Defaults()
	cfg.LabelOverrides = []string{"count=example/ppu_count", "timestamp = custom-time"}
	overrides, err := cfg.Overrides()
	require.NoError(t, err)
	require.Equal(t, "example/ppu_count", overrides["count"])
	require.Equal(t, "custom-time", overrides["timestamp"])
	cfg.LabelOverrides = append(cfg.LabelOverrides, "count=duplicate")
	_, err = cfg.Overrides()
	require.Error(t, err)
}
