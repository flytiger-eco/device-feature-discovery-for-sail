// Copyright 2026 flytiger
// SPDX-License-Identifier: Apache-2.0

package discovery

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestFormatClusterUUID(t *testing.T) {
	uuid := [16]byte{0x01, 0x23, 0x45, 0x67, 0x89, 0xab, 0xcd, 0xef, 0x01, 0x23, 0x45, 0x67, 0x89, 0xab, 0xcd, 0xef}
	require.Equal(t, "01234567-89AB-CDEF-0123-456789ABCDEF", formatClusterUUID(uuid))
}
