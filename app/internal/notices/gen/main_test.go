// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"testing"
)

// REUSE-IgnoreStart
const mitLicenseLine = "SPDX-License-Identifier: MIT\n"

// REUSE-IgnoreEnd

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

func writeFixture(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestRun_GoListError(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	if err := run(t.TempDir(), "../../../.."); err == nil {
		t.Error("missing go binary ran")
	}
}

func TestRun_BadModuleJSON(t *testing.T) {
	bin := t.TempDir()
	script := filepath.Join(bin, "go")
	if err := os.WriteFile(script, []byte("#!/bin/sh\necho '{bad'\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	if err := run(t.TempDir(), "../../../.."); err == nil {
		t.Error("broken go list JSON loaded")
	}
}

func TestRun_ModuleWithoutLicence(t *testing.T) {
	modDir := t.TempDir()
	bin := t.TempDir()
	script := filepath.Join(bin, "go")
	body := "#!/bin/sh\nprintf '%s\\n' '{\"Module\":{\"Path\":\"example.com/x\",\"Version\":\"v1.0.0\",\"Dir\":\"" + modDir + "\"}}'\n"
	if err := os.WriteFile(script, []byte(body), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
	if err := run(t.TempDir(), "../../../.."); err == nil {
		t.Error("module without licence accepted")
	}
}

func TestRun_ModuleDirAndOutputErrors(t *testing.T) {
	moduleRoot := "../../../.."
	if err := run(t.TempDir(), filepath.Join(t.TempDir(), "missing")); err == nil {
		t.Error("missing module dir accepted")
	}
	if err := run(filepath.Join(t.TempDir(), "missing"), moduleRoot); err == nil {
		t.Error("missing output dir accepted")
	}
	if err := run(t.TempDir(), t.TempDir()); err == nil {
		t.Error("module dir with no data accepted")
	}
}

func TestRun_EmbeddedDataErrors(t *testing.T) {
	first := "spectral/cie-xyz-1931-2deg.csv.license"
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, filepath.FromSlash(first)), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := run(t.TempDir(), dir); err == nil {
		t.Error("unreadable sidecar directory accepted")
	}

	noSPDX := t.TempDir()
	writeFixture(t, noSPDX, map[string]string{first: "no licence tag\n"})
	if err := run(t.TempDir(), noSPDX); err == nil {
		t.Error("data without SPDX accepted")
	}

	noLicence := t.TempDir()
	writeFixture(t, noLicence, map[string]string{
		first:                               mitLicenseLine,
		"spectral/pointer-1980.csv.license": mitLicenseLine,
		"contrast/machado-2009.csv.license": mitLicenseLine,
		"app/format/jetbrains/parents/DefaultColorSchemesManager.xml.license": mitLicenseLine,
		// REUSE-IgnoreStart
		"names/sets/x.tsv": "# SPDX-License-Identifier: MIT\nname\t#fff\n",
		// REUSE-IgnoreEnd
	})
	if err := run(t.TempDir(), noLicence); err == nil {
		t.Error("missing LICENSES text accepted")
	}
}

// fakeGo puts a script named go first on PATH, printing body as its stdout.
func fakeGo(t *testing.T, body string) {
	t.Helper()
	bin := t.TempDir()
	script := "#!/bin/sh\nprintf '%s' '" + body + "'\n"
	if err := os.WriteFile(filepath.Join(bin, "go"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", bin)
}

func TestRun_ModuleDirMissing(t *testing.T) {
	fakeGo(t, `{"Module":{"Path":"example.com/m","Version":"v1.0.0","Dir":"/nonexistent-module-dir-xyz"}}`)
	if err := run(t.TempDir(), "."); err == nil {
		t.Error("module with a missing directory accepted")
	}
}

func TestRun_LicenceUnreadable(t *testing.T) {
	dir := t.TempDir()
	licence := filepath.Join(dir, "LICENSE")
	if err := os.WriteFile(licence, []byte("MIT\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(licence, 0o000); err != nil {
		t.Fatal(err)
	}
	fakeGo(t, `{"Module":{"Path":"example.com/m","Version":"v1.0.0","Dir":"`+dir+`"}}`)
	if err := run(t.TempDir(), "."); err == nil {
		t.Error("unreadable licence file accepted")
	}
}
