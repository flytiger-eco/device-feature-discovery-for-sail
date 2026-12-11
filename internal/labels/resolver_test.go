// Copyright 2026 flytiger
// SPDX-License-Identifier: Apache-2.0

package labels

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestResolverFormats(t *testing.T) {
	tests := []struct {
		name, prefix, expected string
	}{
		{name: "qualified", prefix: "example.com/accelerator", expected: "example.com/accelerator.count"},
		{name: "unqualified", prefix: "ppu", expected: "ppu.count"},
		{name: "existing name punctuation", prefix: "example.com/accelerator_ppu", expected: "example.com/accelerator_ppu.count"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			resolver, err := NewResolver(test.prefix, "", nil)
			require.NoError(t, err)
			require.Equal(t, test.expected, resolver.Key("count"))
			require.Equal(t, test.prefix+".mig", resolver.MigPrefix)
		})
	}
}

func TestResolverCompleteOverrides(t *testing.T) {
	resolver, err := NewResolver("example.com/ppu", "", map[string]string{
		"count":     "example.com/ppu_count",
		"timestamp": "discovery-time",
		"clique":    "fabric/clique-id",
	})
	require.NoError(t, err)
	require.Equal(t, "example.com/ppu_count", resolver.Key("count"))
	require.Equal(t, "discovery-time", resolver.Key("timestamp"))
	require.Equal(t, "example.com/ppu.product", resolver.Key("product"))
	require.Equal(t, "fabric/clique-id", resolver.Key("clique"))
}

func TestResolverRejectsInvalidConfiguration(t *testing.T) {
	_, err := NewResolver("", "", nil)
	require.Error(t, err)
	_, err = NewResolver("bad prefix", "", nil)
	require.Error(t, err)
	_, err = NewResolver("ppu", "", map[string]string{"unknown": "key"})
	require.Error(t, err)
	_, err = NewResolver("ppu", "", map[string]string{"count": "bad key"})
	require.Error(t, err)
}
