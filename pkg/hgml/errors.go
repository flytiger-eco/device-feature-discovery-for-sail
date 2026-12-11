// Copyright 2026 flytiger
// SPDX-License-Identifier: Apache-2.0

package hgml

import "sync"

var nativeError = struct {
	sync.RWMutex
	message string
}{}

func setLoadError(err error) {
	nativeError.Lock()
	defer nativeError.Unlock()
	if err == nil {
		nativeError.message = ""
		return
	}
	nativeError.message = err.Error()
}

func getLoadError() string {
	nativeError.RLock()
	defer nativeError.RUnlock()
	return nativeError.message
}
