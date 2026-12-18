// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/app/palette/examples"
)

// Every example palette passes every hard gate and holds a dark and a light variant.
func TestExamples_PassEveryGate(t *testing.T) {
	names := examples.Names()
	if len(names) < 4 {
		t.Fatalf("examples %v, want at least four", names)
	}
	for _, n := range names {
		code, _, errOut := runCLI(t, env("RELMU_NO_PACKS", "1"), "build", examples.Scheme+n, "--quiet")
		if code != exitOK {
			t.Errorf("build %s: exit %d\n%s", n, code, errOut)
		}
		data, _ := examples.Read(n)
		p, err := palette.Parse(data, n)
		if err != nil {
			t.Fatal(err)
		}
		kinds := map[string]bool{}
		for _, v := range p.Variants {
			kinds[v.Value.Kind] = true
		}
		if !kinds["dark"] || !kinds["light"] {
			t.Errorf("%s: kinds %v, want dark and light", n, kinds)
		}
	}
}

// Every palette in the repository’s examples directory builds with both variants.
func TestExamplesDir_Builds(t *testing.T) {
	files, err := filepath.Glob(filepath.Join("..", "..", "..", "examples", "*.yaml"))
	if err != nil || len(files) == 0 {
		t.Fatalf("examples: %v, %d files", err, len(files))
	}
	for _, f := range files {
		if code, _, errOut := runCLI(t, env("RELMU_NO_PACKS", "1"), "build", f, "--quiet"); code != exitOK {
			t.Errorf("build %s: exit %d\n%s", f, code, errOut)
		}
	}
}

// relmu example prints the embedded file without its SPDX header and refuses an unknown name.
func TestExample_PrintsTheFile(t *testing.T) {
	want, err := os.ReadFile(filepath.Join("..", "..", "palette", "examples", "dusk.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if code, out, _ := runCLI(t, env(), "example", "dusk"); code != exitOK || out != string(examples.Unlicensed(want)) || strings.Contains(out, "SPDX") {
		t.Errorf("example dusk: exit %d, output differs from dusk.yaml without its header", code)
	}
	if code, _, errOut := runCLI(t, env(), "example", "dus"); code != exitUsage || !strings.Contains(errOut, "dusk") {
		t.Errorf("example dus: exit %d %q, want usage error naming dusk", code, errOut)
	}
	if code, out, _ := runCLI(t, env(), "example", "--quiet"); code != exitOK || strings.Fields(out)[0] != "beacon" {
		t.Errorf("example --quiet: exit %d %q", code, out)
	}
}

// The example list prints as JSON with refs, and an unknown example: ref is a bad input.
func TestExample_ListAndRefs(t *testing.T) {
	if code, out, _ := runCLI(t, env(), "example", "--format", "json"); code != exitOK || !strings.Contains(out, `"ref": "example:dusk"`) {
		t.Errorf("example --format json: exit %d %q", code, out)
	}
	if code, out, _ := runCLI(t, env(), "example", "--format", "tsv"); code != exitOK || !strings.HasPrefix(out, "beacon\t") || strings.Contains(out, "Print one") {
		t.Errorf("example --format tsv: exit %d %q", code, out)
	}
	if code, _, errOut := runCLI(t, env(), "build", "example:nope"); code != exitFile || !strings.Contains(errOut, "beacon") {
		t.Errorf("build example:nope: exit %d %q", code, errOut)
	}
	if _, ok, _ := examples.Ref("ember.yaml"); ok {
		t.Error("a plain file name is no example ref")
	}
}
