// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// gen rewrites the committed notices byte for byte; a dependency bump without go generate fails here.
func TestRun_MatchesCommitted(t *testing.T) {
	out := filepath.Join(t.TempDir(), "notices.txt")
	if err := run("../../../cmd/relmu", out); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(out)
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

// A package go list cannot load is an error, not an empty file.
func TestRun_BadPackage(t *testing.T) {
	err := run("./no-such-package", filepath.Join(t.TempDir(), "x.txt"))
	if err == nil || !strings.Contains(err.Error(), "go list") {
		t.Errorf("error %v, want one naming go list", err)
	}
}
