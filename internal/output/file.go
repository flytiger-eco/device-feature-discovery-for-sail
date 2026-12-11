// Copyright 2026 flytiger
// SPDX-License-Identifier: Apache-2.0

package output

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/google/renameio"
	"k8s.io/klog/v2"
)

type fileOutput struct {
	path string
}

// ToFile writes labels atomically. An empty path selects stdout.
func ToFile(path string) Output { return &fileOutput{path: path} }

func (f *fileOutput) Output(_ context.Context, labels map[string]string) error {
	buffer := bytes.NewBuffer(nil)
	keys := make([]string, 0, len(labels))
	for key := range labels {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		if _, err := fmt.Fprintf(buffer, "%s=%s\n", key, labels[key]); err != nil {
			return err
		}
	}
	if f.path == "" {
		_, err := os.Stdout.Write(buffer.Bytes())
		return err
	}
	if err := os.MkdirAll(filepath.Dir(f.path), 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}
	if err := renameio.WriteFile(f.path, buffer.Bytes(), 0o644); err != nil {
		return fmt.Errorf("atomically write %s: %w", f.path, err)
	}
	klog.Infof("Wrote %d labels to %s", len(labels), f.path)
	return nil
}

func (f *fileOutput) Cleanup() error {
	if f.path == "" {
		return nil
	}
	if err := os.Remove(f.path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
