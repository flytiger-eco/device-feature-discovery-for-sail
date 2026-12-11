// Copyright 2026 flytiger
// SPDX-License-Identifier: Apache-2.0

package labels

import (
	"regexp"
	"strings"
)

var invalidValueCharacters = regexp.MustCompile(`[^A-Za-z0-9_.-]+`)

// SanitizeValue converts arbitrary hardware strings to legal label values.
func SanitizeValue(value string) string {
	value = invalidValueCharacters.ReplaceAllString(strings.TrimSpace(value), "-")
	value = strings.Trim(value, "-_.")
	if len(value) > 63 {
		value = value[:63]
		value = strings.TrimRight(value, "-_.")
	}
	return value
}
