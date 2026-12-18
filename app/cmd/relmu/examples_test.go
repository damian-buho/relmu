// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// exampleSkips are help examples needing data the sandbox cannot hold, with the reason.
var exampleSkips = map[string]string{
	"relmu convert ember-dark.colorscheme --templates ~/src/tinted-terminal --output out/": "needs a Tinted Theming checkout",
	"relmu check-updates":                       "asks the network",
	"relmu check-updates --quiet --timeout 30s": "asks the network",
}

// flagSkips are flags no example shows, with the reason.
var flagSkips = map[string]string{
	"help": "every command has it",
	"url":  "hidden, for tests",
}

// Every flag of every command appears in one of its examples, so the help shows each use.
func TestHelpExamples_CoverEveryFlag(t *testing.T) {
	walkCommands(newApp(nil, nil, nil, env()).root(), func(c *cobra.Command) {
		if !c.Runnable() || !c.HasParent() {
			return
		}
		c.LocalFlags().VisitAll(func(f *pflag.Flag) {
			if _, ok := flagSkips[f.Name]; ok {
				return
			}
			short := f.Shorthand != "" && strings.Contains(c.Example, " -"+f.Shorthand+" ")
			if !strings.Contains(c.Example, "--"+f.Name) && !short {
				t.Errorf("%s: no example shows --%s", c.CommandPath(), f.Name)
			}
		})
		lines := strings.Split(c.Example, "\n")
		if len(lines) < 2 || !strings.HasPrefix(strings.TrimSpace(lines[0]), "# ") {
			t.Errorf("%s: examples should open with a comment saying what they do", c.CommandPath())
		}
	})
}

// Every example in every help screen runs as written, in a sandbox holding the files it names.
func TestHelpExamples_RunAsWritten(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "relmu")
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v %s", err, out)
	}
	var examples []string
	var walk func(*cobra.Command)
	walk = func(c *cobra.Command) {
		for line := range strings.Lines(c.Example) {
			if ex := strings.TrimSpace(line); !strings.HasPrefix(ex, "#") {
				examples = append(examples, ex)
			}
		}
		for _, sub := range c.Commands() {
			walk(sub)
		}
	}
	walk(newApp(nil, nil, nil, env()).root())
	for _, ex := range examples {
		if why, ok := exampleSkips[ex]; ok {
			t.Logf("skip %q: %s", ex, why)
			continue
		}
		dir, home := t.TempDir(), t.TempDir()
		for src, dst := range map[string]string{
			"../../testdata/ember.yaml":             "ember.yaml",
			"../../testdata/ember.yaml#":            "palettes/ember.yaml",
			"../../testdata/ember-dark.colorscheme": "ember-dark.colorscheme",
			wallpaperPNG:                            "wallpaper.png",
			"../../palette/vocabulary/default.yaml": "vocabulary.yaml",
		} {
			data, err := os.ReadFile(strings.TrimSuffix(src, "#"))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.MkdirAll(filepath.Join(dir, filepath.Dir(dst)), 0o750); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(dir, dst), data, 0o600); err != nil {
				t.Fatal(err)
			}
		}
		for _, sub := range []string{filepath.Join(home, ".local/share/bash-completion/completions"), filepath.Join(home, ".config/fish/completions"), filepath.Join(home, "fpath"), filepath.Join(dir, "rules"), filepath.Join(dir, "targets")} {
			if err := os.MkdirAll(sub, 0o750); err != nil {
				t.Fatal(err)
			}
		}
		shell := "bash"
		if strings.Contains(ex, "zsh") {
			shell = "zsh"
		}
		if _, err := exec.LookPath(shell); err != nil {
			t.Logf("skip %q: no %s", ex, shell)
			continue
		}
		cmd := exec.Command(shell, "-c", "fpath=(\"$HOME/fpath\"); "+ex)
		cmd.Dir = dir
		cmd.Env = []string{"PATH=" + filepath.Dir(bin) + ":/usr/bin:/bin", "HOME=" + home, "XDG_CONFIG_HOME=" + filepath.Join(home, ".config"), "XDG_DATA_HOME=" + filepath.Join(home, ".local/share"), "XDG_CONFIG_DIRS=" + home, "LANG=C.UTF-8"}
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("%q: %v\n%s", ex, err, out)
		}
	}
	if len(examples) < 20 {
		t.Errorf("found %d examples, want every command’s", len(examples))
	}
}
