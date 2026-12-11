// Copyright 2026 flytiger
// SPDX-License-Identifier: Apache-2.0

package output

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

func projectTempDir(t *testing.T) string {
	t.Helper()
	root := filepath.Join("..", "..", ".tmp")
	require.NoError(t, os.MkdirAll(root, 0o755))
	directory, err := os.MkdirTemp(root, "output-test-")
	require.NoError(t, err)
	t.Cleanup(func() { _ = os.RemoveAll(directory) })
	return directory
}

func TestFileOutputIsSortedAndReplaced(t *testing.T) {
	path := filepath.Join(projectTempDir(t), "features", "pfd")
	output := ToFile(path)
	require.NoError(t, output.Output(context.Background(), map[string]string{"z/key": "last", "a/key": "first"}))
	contents, err := os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "a/key=first\nz/key=last\n", string(contents))
	require.NoError(t, output.Output(context.Background(), map[string]string{"new": "value"}))
	contents, err = os.ReadFile(path)
	require.NoError(t, err)
	require.Equal(t, "new=value\n", string(contents))
	require.NoError(t, output.Cleanup())
	_, err = os.Stat(path)
	require.True(t, os.IsNotExist(err))
}
