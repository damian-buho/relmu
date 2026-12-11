// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

//go:build !unix

package main

import "os"

// lockFile is a no-op where flock does not exist; the rename stays atomic.
func lockFile(*os.File) (func(), error) { return func() {}, nil }
