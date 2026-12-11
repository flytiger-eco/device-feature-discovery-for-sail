// Copyright 2026 flytiger
// SPDX-License-Identifier: Apache-2.0

// Package output publishes labels directly to a Node or to a key=value file.
package output

import (
	"context"
)

// Output publishes one complete label set.
type Output interface {
	Output(context.Context, map[string]string) error
	Cleanup() error
}
