// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package notices

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// The notices name exactly the modules relmu links, at their versions; rerun go generate ./internal/notices when this fails.
func TestModules_MatchTheBuild(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", "-f", "{{with .Module}}{{if .Version}}{{.Path}} {{.Version}}{{end}}{{end}}", "../../cmd/relmu").Output()
	if err != nil {
		t.Fatal(err)
	}
	var want []string
	for _, line := range strings.Split(string(out), "\n") {
		if line != "" && !slices.Contains(want, line) {
			want = append(want, line)
		}
	}
	slices.Sort(want)
	var got []string
	for _, m := range Modules() {
		got = append(got, m[0]+" "+m[1])
	}
	if !slices.Equal(got, want) {
		t.Errorf("notices name\n%s\nthe build links\n%s\nrun go generate ./internal/notices", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
	if !strings.Contains(Text, "== module github.com/Nadim147c/material/v3 ") || !strings.Contains(Text, "\n-- NOTICE --\n") || !strings.Contains(Text, "CC-BY-SA-4.0") {
		t.Error("an Apache-2.0 NOTICE or the CIE attribution is missing")
	}
}

// Every embedded named set is listed with its header, and every licence it names is quoted without relmu’s holder.
func TestNamedSets_QuoteTheirLicences(t *testing.T) {
	sets, err := filepath.Glob("../../../names/sets/*.tsv")
	if err != nil || len(sets) == 0 {
		t.Fatal(sets, err)
	}
	for _, set := range sets {
		data, err := os.ReadFile(set)
		if err != nil {
			t.Fatal(err)
		}
		_, id, _ := strings.Cut(string(data), "# SPDX-License-"+"Identifier: ")
		id, _, _ = strings.Cut(id, "\n")
		name := "names/sets/" + filepath.Base(set)
		if !strings.Contains(Text, "\n== data "+name+" ==\n") {
			t.Errorf("%s is not listed", name)
		}
		if !strings.Contains(Text, "\n== licence "+id+" ==\n") {
			t.Errorf("%s: licence %s is not quoted", name, id)
		}
	}
	for _, name := range []string{"spectral/pointer-1980.csv", "contrast/machado-2009.csv"} {
		if !strings.Contains(Text, "\n== data "+name+" ==\n") {
			t.Errorf("%s is not attributed", name)
		}
	}
	if strings.Contains(Text, "Damián") {
		t.Error("a quoted licence names relmu’s author as holder")
	}
}
