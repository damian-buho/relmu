// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// apply writes every target, then runs the hooks of the changed ones with the variant’s tags in the environment.
func TestApply_WritesTargetsAndRunsHooks(t *testing.T) {
	getenv, out := hostConfig(t, `  - {name: opencode, palette: deus, variant: light, format: opencode, output: OUT/opencode.json, hooks: [[sh, -c, 'printf "%s %s %s %s" "$RELMU_BG_HEX" "$RELMU_BG_R" "$RELMU_VARIANT" "$RELMU_TARGET" > OUT/hook.txt']]}
`)
	getenv = withState(t, getenv)
	hook := filepath.Join(out, "hook.txt")
	code, _, errb := runCLI(t, getenv, "apply", flagVocab, vocabFile, flagRules, t.TempDir(), "--dry-run")
	if _, err := os.Stat(hook); code != exitOK || err == nil || !strings.Contains(errb, "opencode: would run sh -c") {
		t.Fatalf("dry run: %d %v %s", code, err, errb)
	}
	code, _, errb = runCLI(t, getenv, "apply", flagVocab, vocabFile, flagRules, t.TempDir())
	if code != exitOK || !strings.Contains(errb, "opencode: wrote ") || !strings.Contains(errb, "opencode: ran sh -c") {
		t.Fatalf("%d %s", code, errb)
	}
	if got, want := readFile(t, filepath.Join(out, "opencode.json")), readFile(t, "../../testdata/opencode/deus.json"); got == want {
		t.Error("light-only target equals the two-variant golden")
	}
	code, vars, _ := runCLI(t, getenv, "env", deus, flagVocab, vocabFile, flagRules, t.TempDir(), "--variant", "light", "--format", "json")
	var m map[string]string
	if err := json.Unmarshal([]byte(vars), &m); code != exitOK || err != nil {
		t.Fatalf("env: %d %v", code, err)
	}
	if got, want := readFile(t, hook), m["RELMU_BG_HEX"]+" "+m["RELMU_BG_R"]+" light opencode"; got != want {
		t.Errorf("hook saw %q, want %q", got, want)
	}
	if err := os.Remove(hook); err != nil {
		t.Fatal(err)
	}
	code, _, errb = runCLI(t, getenv, "apply", flagVocab, vocabFile, flagRules, t.TempDir())
	if _, err := os.Stat(hook); code != exitOK || err == nil || !strings.Contains(errb, "already up to date") {
		t.Errorf("unchanged target ran its hook: %d %v %s", code, err, errb)
	}
}

// Two targets writing one file, or one marker region, write nothing; two regions of one file are fine.
func TestApply_SamePath(t *testing.T) {
	cases := map[string]int{
		"  - {name: a, palette: deus, format: opencode, output: OUT/x.json}\n  - {name: b, palette: deus, format: opencode, output: OUT/x.json}\n":                                                             exitFile,
		"  - {name: a, palette: deus, format: opencode, output: OUT/x.txt, markers: {start: s1, end: e1}}\n  - {name: b, palette: deus, format: opencode, output: OUT/x.txt}\n":                                exitFile,
		"  - {name: a, palette: deus, format: opencode, output: OUT/x.txt, markers: {start: s1, end: e1}}\n  - {name: b, palette: deus, format: opencode, output: OUT/x.txt, markers: {start: s1, end: e2}}\n": exitFile,
		"  - {name: a, palette: deus, format: opencode, output: OUT/x.txt, markers: {start: s1, end: e1}}\n  - {name: b, palette: deus, format: opencode, output: OUT/x.txt, markers: {start: s2, end: e2}}\n": exitOK,
	}
	for targets, want := range cases {
		getenv, out := hostConfig(t, targets)
		file := filepath.Join(out, "x.txt")
		if err := os.WriteFile(file, []byte("s1\ne1\ns2\ne2\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		code, _, errb := runCLI(t, getenv, "apply", flagVocab, vocabFile, flagRules, t.TempDir())
		if code != want {
			t.Errorf("%s: %d, want %d: %s", targets, code, want, errb)
		}
		if want == exitFile && (!strings.Contains(errb, "targets a and b both write") || readFile(t, file) != "s1\ne1\ns2\ne2\n") {
			t.Errorf("%s: wrote something: %s", targets, errb)
		}
	}
}

// A failing or slow hook exits 8 after the other hooks ran.
func TestApply_HookFails(t *testing.T) {
	getenv, out := hostConfig(t, `  - {name: a, palette: deus, format: opencode, output: OUT/a.json, hooks: [[sh, -c, 'exit 3']]}
  - {name: b, palette: deus, format: opencode, output: OUT/b.json, hooks: [[sh, -c, 'exec sleep 30']]}
  - {name: c, palette: deus, format: opencode, output: OUT/c.json, hooks: [[sh, -c, 'touch OUT/c.ran']]}
`)
	code, _, errb := runCLI(t, getenv, "apply", flagVocab, vocabFile, flagRules, t.TempDir(), "--hook-timeout", "200ms")
	if code != exitHook || !strings.Contains(errb, "a: hook sh -c exit 3 failed: exit status 3") || !strings.Contains(errb, "still running after 200ms") {
		t.Errorf("%d %s", code, errb)
	}
	if _, err := os.Stat(filepath.Join(out, "c.ran")); err != nil {
		t.Errorf("hook after the failures did not run: %v", err)
	}
	for _, v := range []string{"0s", "-1s"} {
		if code, _, _ := runCLI(t, getenv, "apply", "--hook-timeout", v); code != exitUsage {
			t.Errorf("--hook-timeout %s: %d", v, code)
		}
	}
}

// --no-hooks writes the files and runs nothing; a host config without targets applies nothing.
func TestApply_NoHooksAndNoTargets(t *testing.T) {
	getenv, out := hostConfig(t, "  - {name: a, palette: deus, format: opencode, output: OUT/a.json, hooks: [[sh, -c, 'touch OUT/ran']]}\n")
	code, _, errb := runCLI(t, getenv, "apply", flagVocab, vocabFile, flagRules, t.TempDir(), "--no-hooks")
	if _, err := os.Stat(filepath.Join(out, "ran")); code != exitOK || err == nil {
		t.Errorf("%d %v %s", code, err, errb)
	}
	code, _, errb = runCLI(t, env("XDG_CONFIG_HOME", t.TempDir()), "apply")
	if code != exitOK || !strings.Contains(errb, "lists no targets") {
		t.Errorf("no targets: %d %s", code, errb)
	}
}

// env prints the same variables in sh, fish and JSON, and refuses an unknown shell or variant.
func TestEnv_Shells(t *testing.T) {
	ember := "../../testdata/ember.yaml"
	code, sh, errb := runCLI(t, env(), "env", ember)
	if code != exitOK || errb != "" {
		t.Errorf("env says %q", errb)
	}
	_, fish, _ := runCLI(t, env(), "env", ember, "--shell", "fish")
	code, js, errb := runCLI(t, env(), "env", ember, "--format", "json")
	var m map[string]string
	if err := json.Unmarshal([]byte(js), &m); code != exitOK || err != nil {
		t.Fatalf("%d %v %s", code, err, errb)
	}
	if !strings.Contains(sh, "export RELMU_BG_HEX="+m["RELMU_BG_HEX"]+"\n") || !strings.Contains(fish, "set -gx RELMU_BG_HEX '"+m["RELMU_BG_HEX"]+"'\n") {
		t.Errorf("sh %q\nfish %q", sh, fish)
	}
	for _, line := range strings.Split(strings.TrimSuffix(fish, "\n"), "\n") {
		if !strings.Contains(line, " '") || !strings.HasSuffix(line, "'") {
			t.Errorf("fish line %q is not quoted", line)
		}
	}
	if strings.Count(sh, "\n") != len(m) || len(m)%4 != 0 {
		t.Errorf("%d lines, %d variables", strings.Count(sh, "\n"), len(m))
	}
	if code, _, _ := runCLI(t, env(), "env", ember, "--shell", "zsh"); code != exitUsage {
		t.Errorf("--shell zsh: %d", code)
	}
	if code, _, errb := runCLI(t, env("XDG_CONFIG_HOME", t.TempDir()), "env", ember, "--variant", "nope"); code != exitFile || !strings.Contains(errb, `no variant "nope"`) {
		t.Errorf("--variant nope: %d %s", code, errb)
	}
}

func TestEnvKey(t *testing.T) {
	for in, want := range map[string]string{"bg": "BG", "faint-red": "FAINT_RED", "h015": "H015", "a.b/C": "A_B_C", "é": "_"} {
		if got := envKey(in); got != want {
			t.Errorf("%q: %q, want %q", in, got, want)
		}
	}
}
