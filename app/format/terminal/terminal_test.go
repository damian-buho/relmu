// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package terminal

import (
	"bytes"
	"flag"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"kiota.ch/damian-buho/relmu/app/internal/importtest"
	"kiota.ch/damian-buho/relmu/app/internal/labtest"
	"kiota.ch/damian-buho/relmu/app/palette"
)

// Names repeated across the tests.
const (
	kittyF = "kitty"
	warpF  = "warp"
	wtF    = "windows-terminal"
	red    = "red"
)

var update = flag.Bool("update", false, "rewrite testdata/terminal from the exporters")

// golden is testdata/terminal/<format>, found from this file.
func golden(name string) string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Join(filepath.Dir(file), "..", "..", "testdata", "terminal", name)
}

// byName finds one format.
func byName(t *testing.T, name string) Format {
	t.Helper()
	for _, f := range Formats(nil) {
		if f.Name() == name {
			return f
		}
	}
	t.Fatalf("no format %s", name)
	return Format{}
}

// Deus under the embedded vocabulary, every format, file for file.
func TestExport_Deus(t *testing.T) {
	theme := labtest.EmbeddedTheme(t)
	for _, f := range Formats(nil) {
		files, err := f.Export(theme)
		if err != nil {
			t.Fatalf("%s: %v", f.Name(), err)
		}
		dir := golden(f.Name())
		if *update {
			if err := os.MkdirAll(dir, 0o750); err != nil {
				t.Fatal(err)
			}
			for name, data := range files {
				if err := os.WriteFile(filepath.Join(dir, name), data, 0o600); err != nil {
					t.Fatal(err)
				}
			}
		}
		for name, got := range files {
			want, err := os.ReadFile(filepath.Join(dir, name))
			if err != nil || !bytes.Equal(got, want) {
				t.Errorf("%s/%s differs (%v); rerun with -update and review the diff", f.Name(), name, err)
			}
		}
	}
}

// Every exported file imports and exports again byte for byte, under the same file name.
func TestImport_RoundTrip(t *testing.T) {
	theme := labtest.EmbeddedTheme(t)
	for _, f := range Formats(nil) {
		files, err := f.Export(theme)
		if err != nil {
			t.Fatal(err)
		}
		for name, in := range files {
			p, err := f.Import(in)
			if err != nil {
				t.Fatalf("%s/%s: %v", f.Name(), name, err)
			}
			if p.Name == "" {
				p.Name = "Deus"
			}
			out, err := f.Export(importtest.Resolve(t, p))
			if err != nil {
				t.Fatalf("%s/%s: %v", f.Name(), name, err)
			}
			if len(out) != 1 || !bytes.Equal(out[name], in) {
				t.Errorf("%s/%s: round trip differs, got %d files:\n%s", f.Name(), name, len(out), out[name])
			}
		}
	}
}

// Hand-written files in each terminal’s own spellings: 0x hex, bare hex, keywords, legacy sections, comments.
func TestImport_HandWritten(t *testing.T) {
	cases := []struct {
		format, in, variant string
		want                map[string]string
	}{
		{
			"alacritty", "[colors.primary]\nbackground = '0x1d1f21'\nforeground = \"#c5c8c6\"\n[colors.cursor]\ntext = 'CellBackground'\ncursor = 'CellForeground'\n[colors.normal]\nred = '#cc6666'\n", palette.KindDark,
			map[string]string{"bg": "#1d1f21", "fg": "#c5c8c6", red: "#cc6666"},
		},
		{
			kittyF, "## name: Paper Light\nbackground   #f8f8f8\nforeground #222222\nselection_foreground none\ncursor_text_color background\ncolor1 #aa0000\n", palette.KindLight,
			map[string]string{"bg": "#f8f8f8", "fg": "#222222", red: "#aa0000"},
		},
		{
			"ghostty", "# comment\nbackground = 101010\nforeground = #e0e0e0\ncursor-color = cell-foreground\npalette = 0x9=#ff5555\npalette=1=#aa0000\n", palette.KindDark,
			map[string]string{"bg": "#101010", "fg": "#e0e0e0", red: "#aa0000", "bright-red": "#ff5555"},
		},
		{
			"foot", "[main]\nfont=monospace\n[colors]\nbackground=242424  # dark grey\nforeground=ffffff\ncursor=111111 dddddd\nregular1=f62b5a\n", palette.KindDark,
			map[string]string{"bg": "#242424", "fg": "#ffffff", "cursor-text": "#111111", "cursor": "#dddddd", red: "#f62b5a"},
		},
		{
			warpF, "name: Sand\ndetails: lighter\naccent: '#268bd2'\nbackground: '#fdf6e3'\nforeground: '#586e75'\nterminal_colors:\n  normal:\n    black: '#073642'\n    red: '#dc322f'\n", palette.KindLight,
			map[string]string{"bg": "#fdf6e3", "accent": "#268bd2", "ansi-black": "#073642", red: "#dc322f"},
		},
		{
			warpF, "name: Dusk\ndetails: darker\naccent:\n  left: '#ff8800'\n  right: '#ffcc00'\nbackground:\n  top: '#101020'\n  bottom: '#202040'\nforeground: '#eeeeee'\nterminal_colors: {normal: {black: '#000000'}}\n", palette.KindDark,
			map[string]string{"bg": "#101020", "accent": "#ff8800"},
		},
		{
			"wezterm", "[colors]\nbackground = '#000000'\nforeground = '#ffffff'\nansi = ['#000000', '#ff0000']\nbrights = ['#808080', '#ff8080']\n[metadata]\nname = 'Ink'\n", palette.KindDark,
			map[string]string{"bg": "#000000", red: "#ff0000", "bright-red": "#ff8080", "ansi-bright-black": "#808080"},
		},
		{
			wtF, "{\n  // settings.json keeps comments\n  \"profiles\": {},\n  \"schemes\": [\n    {\"name\": \"Night\", \"background\": \"#0C0C0C\", \"foreground\": \"#CCCCCC\", \"purple\": \"#881798\", \"brightPurple\": \"#B4009E\"},\n    {\"name\": \"Day\", \"background\": \"#FFFFFF\", \"foreground\": \"#333333\", \"purple\": \"#881798\"}\n  ]\n}\n", palette.KindLight,
			map[string]string{"bg": "#ffffff", "fg": "#333333", "magenta": "#881798"},
		},
	}
	for _, c := range cases {
		p, err := byName(t, c.format).Import([]byte(c.in))
		if err != nil {
			t.Fatalf("%s: %v", c.format, err)
		}
		importtest.Expect(t, importtest.Resolve(t, p), c.variant, c.want)
	}
}

// Windows Terminal schemes sharing a kind become variants named by their title less the palette name; distinct kinds stay keyed by kind.
func TestImport_WindowsTerminalSameKind(t *testing.T) {
	in := `{"schemes": [
  {"name": "Deus Dark", "background": "#101010", "foreground": "#d0d0d0", "brightPurple": "#ff00ff"},
  {"name": "Deus Dark High Contrast", "background": "#000000", "foreground": "#fefefe", "brightPurple": "#ff00ff"},
  {"name": "Deus Light", "background": "#fafafa", "foreground": "#202020", "brightPurple": "#ff00ff"}
]}`
	p, err := byName(t, wtF).Import([]byte(in))
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, v := range p.Variants {
		got = append(got, v.Key+":"+v.Value.Kind)
	}
	if p.Name != "Deus" || strings.Join(got, " ") != "dark:dark dark-high-contrast:dark light:light" {
		t.Errorf("%q %v", p.Name, got)
	}
	importtest.Expect(t, importtest.Resolve(t, p), "dark-high-contrast", map[string]string{"bg": "#000000", "fg": "#fefefe"})
}

// A name ending in the variant kind names the palette without it.
func TestImport_Names(t *testing.T) {
	for format, in := range map[string]string{
		kittyF:    "## name: Paper Light\nbackground #ffffff\nforeground #000000\n",
		"wezterm": "[colors]\nbackground = '#ffffff'\nforeground = '#000000'\n[metadata]\nname = 'Paper Light'\n",
		warpF:     "name: Paper Light\ndetails: lighter\nbackground: '#ffffff'\nforeground: '#000000'\nterminal_colors: {normal: {black: '#000000'}}\n",
		wtF:       `{"name": "Paper Light", "background": "#ffffff", "foreground": "#000000", "brightPurple": "#ff00ff"}`,
	} {
		p, err := byName(t, format).Import([]byte(in))
		if err != nil {
			t.Fatalf("%s: %v", format, err)
		}
		if p.Name != "Paper" {
			t.Errorf("%s: name = %q, want Paper", format, p.Name)
		}
	}
}

// Bad input names the format and the key; an optional key the palette serves is written, one it does not is left out.
func TestImport_Errors(t *testing.T) {
	for format, in := range map[string]string{
		kittyF:      "background #zzzzzz\nforeground #000000\n",
		"foot":      "[colors-dark]\ncursor=111111\n",
		"ghostty":   "background\n",
		"alacritty": "[colors.primary\n",
		wtF:         `{"profiles": {}}`,
		warpF:       "name: [\n",
	} {
		_, err := byName(t, format).Import([]byte(in))
		if err == nil || !strings.HasPrefix(err.Error(), format+":") {
			t.Errorf("%s: err = %v, want one naming the format", format, err)
		}
	}
}

// cursor-text and selected-text are optional: written only when served; foot’s cursor pair falls back to bg.
func TestExport_Optional(t *testing.T) {
	plain := "## name: X Dark\nbackground #101010\nforeground #eeeeee\n"
	p, err := byName(t, kittyF).Import([]byte(plain + "cursor_text_color #222222\n"))
	if err != nil {
		t.Fatal(err)
	}
	served := importtest.Resolve(t, p)
	p, err = byName(t, kittyF).Import([]byte(plain))
	if err != nil {
		t.Fatal(err)
	}
	bare := importtest.Resolve(t, p)
	for _, c := range []struct {
		theme      *palette.Theme
		kitty, ftt string
	}{{served, "cursor_text_color #222222\n", "cursor=222222 "}, {bare, "", "cursor=101010 "}} {
		kf, err := byName(t, kittyF).Export(c.theme)
		if err != nil {
			t.Fatal(err)
		}
		ff, err := byName(t, "foot").Export(c.theme)
		if err != nil {
			t.Fatal(err)
		}
		k, f := string(kf["x-dark.conf"]), string(ff["x.ini"])
		if strings.Contains(k, "cursor_text_color") != (c.kitty != "") || !strings.Contains(k, c.kitty) {
			t.Errorf("kitty cursor_text_color: want %q in\n%s", c.kitty, k)
		}
		if !strings.Contains(f, c.ftt) {
			t.Errorf("foot: want %q in\n%s", c.ftt, f)
		}
	}
}
