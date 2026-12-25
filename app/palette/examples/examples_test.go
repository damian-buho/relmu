// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package examples

import (
	"bytes"
	"errors"
	"slices"
	"strings"
	"testing"
)

// spdx is the SPDX tag prefix, split so REUSE does not read the fixtures as this file’s licence.
const spdx = "# SPDX" + "-"

// Unlicensed drops only the leading SPDX block and the blank line after it.
func TestUnlicensed(t *testing.T) {
	for in, want := range map[string]string{
		spdx + "FileCopyrightText: x\n#\n" + spdx + "License-Identifier: MIT\n\n---\nversion: 1\n": "---\nversion: 1\n",
		"# mine\nversion: 1\n":                            "# mine\nversion: 1\n",
		"version: 1\n" + spdx + "License-Identifier: x\n": "version: 1\n" + spdx + "License-Identifier: x\n",
		"": "",
	} {
		if got := string(Unlicensed([]byte(in))); got != want {
			t.Errorf("Unlicensed(%q) = %q, want %q", in, got, want)
		}
	}
	for _, n := range Names() {
		data, _ := Read(n)
		if out := Unlicensed(data); bytes.Contains(out, []byte("SPDX")) || !bytes.HasPrefix(out, []byte("---\n")) {
			t.Errorf("%s keeps its header: %.80q", n, out)
		}
	}
}

// Dusk is the tutorial: the first line naming each key of the palette format carries a comment.
func TestDusk_EveryKeyExplained(t *testing.T) {
	data, err := Read("dusk")
	if err != nil {
		t.Fatal(err)
	}
	keys := []string{"version:", "name:", "description:", "author:", "colors:", "variants:", "kind:", "tone:", "value:", "serves:", "pairs:", "tier:", "mix("}
	for _, k := range keys {
		found := false
		for line := range strings.Lines(string(data)) {
			if strings.Contains(line, k) && !strings.HasPrefix(strings.TrimSpace(line), "#") {
				if !strings.Contains(line, " # ") {
					t.Errorf("first line with %s has no comment: %q", k, line)
				}
				found = true
				break
			}
		}
		if !found {
			t.Errorf("dusk shows no %s", k)
		}
	}
}

func TestRef_ReadsExamplesAndRefusesUnknown(t *testing.T) {
	if got := Names(); !slices.IsSorted(got) || !slices.Contains(got, "dusk") {
		t.Errorf("Names() = %v", got)
	}
	data, ok, err := Ref(Scheme + "dusk")
	if !ok || err != nil || len(data) == 0 {
		t.Errorf("Ref(dusk) = %d bytes, ok %v, err %v", len(data), ok, err)
	}
	if data, ok, err := Ref("dusk"); ok || err != nil || data != nil {
		t.Errorf("Ref(plain) = %q, ok %v, err %v", data, ok, err)
	}
	if _, ok, err := Ref(Scheme + "nope"); !ok || err == nil || !strings.Contains(err.Error(), "no example palette") {
		t.Errorf("Ref(nope) = ok %v, err %v", ok, err)
	}
	if _, err := Read("nope"); err == nil || !errors.Is(err, err) {
		t.Errorf("Read(nope) = %v", err)
	}
}
