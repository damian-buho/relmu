// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// jargon maps a word a reader may not know to the glossary entry that explains it.
var jargon = []struct {
	re   *regexp.Regexp
	term string
}{
	{regexp.MustCompile(`(?i)\bAPCA\b|\bLc\b`), apcaWord},
	{regexp.MustCompile(`ΔE`), "ΔE"},
	{regexp.MustCompile(`(?i)\bok(lab|lch)\b`), "OKLCH"},
	{regexp.MustCompile(`(?i)\bgamut\b`), "gamut"},
	{regexp.MustCompile(`(?i)\bsouls?\b`), "tone"},
	{regexp.MustCompile(`(?i)\bpacks?\b`), "pack"},
	{regexp.MustCompile(`(?i)\brule packs?\b`), "rule pack"},
	{regexp.MustCompile(`(?i)\btiers?\b`), tierWord},
	{regexp.MustCompile(`(?i)\btags?\b`), "tag"},
	{regexp.MustCompile(`(?i)\bhald\b`), "Hald CLUT"},
	{regexp.MustCompile(`(?i)colour-vision|\bcvd\b`), "colour-vision deficiency"},
	{regexp.MustCompile(`\bMaterial\b`), "Material"},
	{regexp.MustCompile(`(?i)\bbase16\b`), "base16"},
	{regexp.MustCompile(`\bWCAG\b`), "contrast ratio"},
	{regexp.MustCompile(`(?i)\bsrgb\b`), "sRGB"},
	{regexp.MustCompile(`(?i)\bserves?\b`), "serves"},
	{regexp.MustCompile(`(?i)\badjustments?\b`), "adjustment"},
	{regexp.MustCompile(`(?i)\bstatus colou?rs\b`), "status colours"},
	{regexp.MustCompile(`(?i)\bfloors?\b`), "floor"},
	{regexp.MustCompile(`(?i)\bvocabulary\b`), "vocabulary"},
	{regexp.MustCompile(`(?i)\bvariants?\b`), "variant"},
	{regexp.MustCompile(`(?i)\bchroma\b`), "chroma"},
	{regexp.MustCompile(`(?i)\bhost config\b`), hostConfigWord},
	{regexp.MustCompile(`(?i)\bnamed sets?\b`), "named set"},
	{regexp.MustCompile(`(?i)\bseed\b`), "seed colour"},
	{regexp.MustCompile(`(?i)\bwheel step\b`), "hue wheel"},
}

// rulePack is “rule pack” in any case, which is not a pack.
var rulePack = regexp.MustCompile(`(?i)rule packs?`)

// walkCommands calls f on root and every command under it.
func walkCommands(c *cobra.Command, f func(*cobra.Command)) {
	f(c)
	for _, sub := range c.Commands() {
		walkCommands(sub, f)
	}
}

// Every jargon word in a command’s description or flags is defined in its help, and every defined word exists.
// Glossary words the tests name more than once.
const (
	tierWord       = "tier"
	hostConfigWord = "host config"
)

func TestHelp_JargonIsExplained(t *testing.T) {
	walkCommands(newApp(nil, nil, nil, env()).root(), func(c *cobra.Command) {
		if c.Name() == "glossary" {
			return
		}
		var words []string
		if w := c.Annotations[wordsAnnotation]; w != "" {
			words = strings.Split(w, ",")
		}
		for _, w := range words {
			if _, ok := lookup(w); !ok {
				t.Errorf("%s explains %q, which the glossary lacks", c.CommandPath(), w)
			}
		}
		text := c.Long
		c.LocalFlags().VisitAll(func(f *pflag.Flag) { text += "\n" + f.Usage })
		for _, j := range jargon {
			probe := text
			if j.term == "pack" {
				probe = rulePack.ReplaceAllString(text, "rules")
			}
			if j.re.MatchString(probe) && !slices.Contains(words, j.term) {
				t.Errorf("%s says %q but its help does not explain %s", c.CommandPath(), j.re.FindString(probe), j.term)
			}
		}
	})
}

// Lookups find a term by any spelling and the help command falls back to the glossary.
func TestGlossary_Lookup(t *testing.T) {
	for word, want := range map[string]string{"lc": apcaWord, "SOUL": "tone", "cvd": "colour-vision deficiency", "ΔE00": "ΔE", "host-config": hostConfigWord, "Host_Config": hostConfigWord, tierAmbient: tierWord} {
		if got, ok := lookup(word); !ok || got.Name != want {
			t.Errorf("lookup(%q) = %q, want %q", word, got.Name, want)
		}
	}
	if code, out, _ := runCLI(t, env(), "help", tierWord); code != exitOK || !strings.Contains(out, "body 7:1") || !strings.Contains(out, "ambient 3:1 and Lc 38") {
		t.Errorf("help tier: exit %d %q", code, out)
	}
	if code, _, errOut := runCLI(t, env(), "glossary", "contrast"); code != exitUsage || !strings.Contains(errOut, apcaWord) {
		t.Errorf("glossary contrast: exit %d %q, want the entries mentioning it", code, errOut)
	}
	if code, _, errOut := runCLI(t, env(), "glossary", "palettte"); code != exitUsage || !strings.Contains(errOut, "Did you mean palette?") {
		t.Errorf("glossary palettte: exit %d %q, want a did-you-mean", code, errOut)
	}
	for x, y := range map[[2]string]int{{"", ""}: 0, {"", "ab"}: 2, {tierWord, "tierz"}: 1, {"ΔE", "ΔF"}: 1, {"kitten", "sitting"}: 3} {
		if got := editDistance(x[0], x[1]); got != y {
			t.Errorf("editDistance(%q, %q) = %d, want %d", x[0], x[1], got, y)
		}
	}
	if code, _, _ := runCLI(t, env(), "help", "no-such-word"); code != exitUsage {
		t.Errorf("help no-such-word: exit %d", code)
	}
}

// docs/how-to/glossary.md is the glossary as the CLI prints it.
func TestGlossary_DocMatches(t *testing.T) {
	file := filepath.Join("..", "..", "..", "docs", "how-to", "glossary.md")
	if *update {
		if err := os.WriteFile(file, []byte(glossaryMarkdown()), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	got, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != glossaryMarkdown() {
		t.Errorf("%s is stale; rerun with -update", file)
	}
}

// The glossary prints as text, plain rows and JSON, one entry per name.
func TestGlossary_Formats(t *testing.T) {
	code, out, _ := runCLI(t, env(), "glossary")
	if code != exitOK || strings.Count(out, "\n\n") != len(glossary())-1 {
		t.Errorf("glossary: exit %d, %d blocks", code, strings.Count(out, "\n\n")+1)
	}
	if code, out, _ := runCLI(t, env(), "glossary", "tag", "--format", "tsv"); code != exitOK || !strings.HasPrefix(out, "tag\tA role") {
		t.Errorf("glossary tag --format tsv: exit %d %q", code, out)
	}
	if code, out, _ := runCLI(t, env(), "glossary", "hue", "--format", "json"); code != exitOK || !strings.Contains(out, `"name": "hue"`) {
		t.Errorf("glossary hue --format json: exit %d %q", code, out)
	}
	if code, _, errOut := runCLI(t, env(), "glossary", "zzz"); code != exitUsage || !strings.Contains(errOut, "relmu glossary to see") {
		t.Errorf("glossary zzz: exit %d %q", code, errOut)
	}
	if code, out, _ := runCLI(t, env(), "build", "--help"); code != exitOK || !strings.Contains(out, "Words used here:") || !strings.Contains(out, "  # try an example palette") {
		t.Errorf("build --help lacks the words or commented examples: %q", out)
	}
}
