// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"testing"
)

// gen rewrites the committed notices byte for byte; a dependency bump without go generate fails here.
func TestRun_MatchesCommitted(t *testing.T) {
	dir := t.TempDir()
	if err := run(dir, "../../../.."); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "third-party-notices.txt"))
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("../third-party-notices.txt")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Error("third-party-notices.txt is stale: run go generate ./internal/notices")
	}
}
