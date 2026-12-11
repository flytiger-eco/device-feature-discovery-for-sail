// Copyright 2026 flytiger
// SPDX-License-Identifier: Apache-2.0

package discovery

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewHGMLDefaultLibraryPaths(t *testing.T) {
	source := NewHGML(nil)
	require.Equal(t, []string{"/host/usr/lib64", "/host/usr/lib"}, source.libraryPaths)
}

func TestFindNamedFilesFollowsSymlinks(t *testing.T) {
	tempRoot := filepath.Join("..", "..", ".tmp")
	require.NoError(t, os.MkdirAll(tempRoot, 0o755))
	root, err := os.MkdirTemp(tempRoot, "hgml-test-")
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.RemoveAll(root) })
	require.NoError(t, os.WriteFile(filepath.Join(root, "real-library"), []byte("library"), 0o600))
	require.NoError(t, os.Symlink(filepath.Join(root, "real-library"), filepath.Join(root, "libhgml.so")))
	files := findNamedFiles(root, "libhgml.so")
	require.Equal(t, []string{filepath.Join(root, "libhgml.so")}, files)
}
