// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package notices

import (
	"os/exec"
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
