//go:build !amd64
// +build !amd64

// Copyright 2026 Canonical Ltd.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Non-amd64 platforms cannot execute CPUID or XGETBV. These zero-value stubs
// let architecture-independent consumers reference this package's constants.

package cpuid

func cpuid_low(uint32, uint32) (uint32, uint32, uint32, uint32) {
	return 0, 0, 0, 0
}

func xgetbv_low(uint32) (uint32, uint32) {
	return 0, 0
}
