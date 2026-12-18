// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf8"

	"kiota.ch/damian-buho/relmu/app/passport"
	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/names"
)

func env(kv ...string) func(string) string {
	m := map[string]string{}
	for i := 0; i+1 < len(kv); i += 2 {
		m[kv[i]] = kv[i+1]
	}
	return func(k string) string { return m[k] }
}

func runCLI(t *testing.T, getenv func(string) string, args ...string) (int, string, string) {
	t.Helper()
	return runStdin(t, getenv, "", args...)
}

func runStdin(t *testing.T, getenv func(string) string, stdin string, args ...string) (int, string, string) {
	t.Helper()
	var out, errb bytes.Buffer
	state := t.TempDir()
	inTemp := func(k string) string {
		if v := getenv(k); v != "" || k != "XDG_STATE_HOME" {
			return v
		}
		return state
	}
	code := run(t.Context(), args, strings.NewReader(stdin), &out, &errb, inTemp)
	return code, out.String(), errb.String()
}

func TestVersion(t *testing.T) {
	version = "v9.9.9"
	t.Cleanup(func() { version = "" })
	for _, flag := range []string{"--version", "-V"} {
		code, out, _ := runCLI(t, env(), flag)
		if code != exitOK || out != "relmu v9.9.9\n" {
			t.Errorf("%s: %d %q", flag, code, out)
		}
	}
	version = "app/v9.9.9-3-gabc1234"
	if code, out, _ := runCLI(t, env(), "--version"); code != exitOK || out != "relmu v9.9.9-3-gabc1234\n" {
		t.Errorf("module prefix: %d %q", code, out)
	}
}

func TestNoArgsShowsHelp(t *testing.T) {
	code, out, _ := runCLI(t, env())
	if code != exitOK || !strings.Contains(out, "relmu use example:dusk --for kitty --yes") || !strings.Contains(out, "Run relmu --help for every flag.") || strings.Contains(out, "Palette commands:") {
		t.Fatalf("%d %q", code, out)
	}
}

func TestColor_TextAndJSON(t *testing.T) {
	code, out, _ := runCLI(t, env(), "color", "#eab308")
	if code != exitOK || !strings.HasPrefix(out, "#eab308\n  RGB          hex           #eab308\n") || !strings.Contains(out, "\n               oklch         oklch(79.52% 0.1617 86.05)\n") || !strings.Contains(out, "  gamut           inside sRGB\n") || !strings.Contains(out, "  nearest name    Trumpet Gold (meodai), the same to the eye\n") || !strings.Contains(out, "  on black        WCAG 2 10.95:1, APCA Lc 66\n") {
		t.Fatalf("%d %q", code, out)
	}
	if strings.Contains(out, "\x1b[") {
		t.Error("swatch printed to a non-terminal")
	}
	code, out, _ = runCLI(t, env(), "color", "oklch(70% 0.3 150)", "--format", "json")
	var got passport.Passport
	if err := json.Unmarshal([]byte(out), &got); code != exitOK || err != nil || got.Gamut.Spaces[0].Inside || got.Gamut.Spaces[0].Mapped == "" {
		t.Fatalf("%d %v %q", code, err, out)
	}
	if got.Perception.Shown != got.Gamut.Spaces[0].Hex || len(got.Names.Nearest) != len(names.Builtin()) {
		t.Errorf("shown %s, sRGB mapping %s, %d sets", got.Perception.Shown, got.Gamut.Spaces[0].Hex, len(got.Names.Nearest))
	}
}

func TestColor_SwatchSwitches(t *testing.T) {
	_, out, _ := runCLI(t, env(strings.Fields("COLORTERM truecolor TERM xterm")...), "color", "gold", "--color", "always")
	if !strings.Contains(out, "\x1b[48;2;255;215;0m") {
		t.Errorf("--color always printed no swatch: %q", out)
	}
	for _, e := range [][]string{{"NO_COLOR", "1"}, {"RELMU_NO_COLOR", "1"}, {"TERM", "dumb"}} {
		_, out, _ := runCLI(t, env(e[0], e[1], "FORCE_COLOR", ""), "color", "gold")
		if strings.Contains(out, "\x1b[") {
			t.Errorf("%s set but a swatch printed", e[0])
		}
	}
	_, out, _ = runCLI(t, env("FORCE_COLOR", "1"), "color", "gold")
	if !strings.Contains(out, "\x1b[") {
		t.Error("FORCE_COLOR printed no swatch")
	}
	if code, _, _ := runCLI(t, env(), "color", "gold", "--color", "sometimes"); code != exitUsage {
		t.Errorf("bad --color exit %d", code)
	}
}

func TestContrast_TierExitCodes(t *testing.T) {
	code, out, _ := runCLI(t, env(), "contrast", "#000", "#fff", "--tier", tierBody)
	if code != exitOK || !strings.Contains(out, "21.00:1") {
		t.Fatalf("%d %q", code, out)
	}
	code, out, _ = runCLI(t, env(), "contrast", "#777", "#888", "--tier", tierLegible)
	if code != exitBelowTier || !strings.Contains(out, "Too faint for just legible (needs 3:1 and Lc 30).") || !strings.Contains(out, "#3d3d3d  WCAG 2 3.06:1, APCA Lc 30  for just legible") {
		t.Fatalf("%d %q", code, out)
	}
	code, out, _ = runCLI(t, env(), "contrast", "#999", whiteName)
	if code != exitOK || !strings.Contains(out, "Too faint for any use, even just legible.") || !strings.Contains(out, "#767676  WCAG 2 4.54:1, APCA Lc 72  for code meaning and text\n") || strings.Contains(out, "#949494  WCAG 2 3.03:1, APCA Lc 57  for body") {
		t.Fatalf("grouped fixes: %d %q", code, out)
	}
	code, out, _ = runCLI(t, env(), "contrast", "#7a5c21", "#fcf9f0")
	if code != exitOK || !strings.Contains(out, "Readable as code structure and anything fainter; too faint for body text and code that must stand out.") || strings.Count(out, "\n  #") != 1 {
		t.Fatalf("only failing tiers get a fix: %d %q", code, out)
	}
	if code, _, errb := runCLI(t, env(), "contrast", "#777", "#888", "--tier", "loud"); code != exitUsage || !strings.Contains(errb, "loud") {
		t.Fatalf("unknown tier: %d %q", code, errb)
	}
	code, out, _ = runCLI(t, env(), "contrast", "#7a5c21", "#fcf9f0", "-q")
	if code != exitOK || out != "5.90 77.3\n" {
		t.Fatalf("quiet: %d %q", code, out)
	}
}

// #767676 is the lightest grey reaching WCAG 4.5 on white; #777 misses it by 0.02.
func TestContrast_NearestJSON(t *testing.T) {
	code, out, _ := runCLI(t, env(), "contrast", "#777", "#fff", "--format", "json")
	if code != exitOK || !strings.Contains(out, `"text": "oklch(56.75% 0 0)"`) || !strings.Contains(out, `"dim": "oklch(56.93% 0 0)"`) {
		t.Fatalf("%d %q", code, out)
	}
	if code, out, _ = runCLI(t, env(), "contrast", "#777", "#888", "--format", "json"); !strings.Contains(out, `"body": null`) || !strings.Contains(out, `"nearestBackground"`) || !strings.Contains(out, `"closestPair"`) {
		t.Fatalf("unreachable: %d %q", code, out)
	}
	if code, out, _ = runCLI(t, env(), "contrast", "#000", "#fff", "--format", "json"); strings.Contains(out, `"closestPair"`) {
		t.Fatalf("a passing pair needs no fix: %d %q", code, out)
	}
	if hex := color.MustParse("oklch(56.75% 0 0)").Hex(); hex != "#767676" {
		t.Errorf("nearest text grey is %s", hex)
	}
}

// --format markdown renders the measures, the verdict and the fixing colours as a document.
func TestContrast_Markdown(t *testing.T) {
	code, out, _ := runCLI(t, env(), "contrast", "#7a5c21", "#fcf9f0", "--format", "markdown")
	if code != exitOK || !strings.HasPrefix(out, "# `#7a5c21` on `#fcf9f0`\n\nWCAG 2 ") || !strings.Contains(out, "\n## Closest colours that are readable enough\n") {
		t.Fatalf("%d %q", code, out)
	}
	code, out, _ = runCLI(t, env(), "contrast", "#000", "#fff", "--format", "markdown")
	if code != exitOK || !strings.Contains(out, "Readable for every use, body text included.") || strings.Contains(out, "Closest colours") {
		t.Errorf("passing: %d %q", code, out)
	}
	code, out, _ = runCLI(t, env(), "contrast", "#777", "#888", "--format", "markdown", "--tier", tierBody)
	if code != exitBelowTier || !strings.Contains(out, "Too faint for body") {
		t.Errorf("--tier: %d %q", code, out)
	}
}

// Equal floors and equal colours give one TSV row per colour, not one per tier.
func TestContrast_TSVGroupsTiers(t *testing.T) {
	code, out, _ := runCLI(t, env(), "contrast", "#888", "#999", "--format", "tsv")
	if code != exitOK {
		t.Fatalf("%d %q", code, out)
	}
	if !strings.Contains(out, "nearest\tbody, critical,") {
		t.Errorf("body and critical do not share a row:\n%s", out)
	}
	seen := map[string]bool{}
	for _, line := range strings.Split(out, "\n") {
		f := strings.Split(line, "\t")
		if len(f) != 3 || (f[0] != "nearest" && f[0] != "nearest-background") {
			continue
		}
		if seen[f[0]+f[2]] {
			t.Errorf("%s repeats %s: %s", f[0], f[2], line)
		}
		seen[f[0]+f[2]] = true
	}
}

func TestBadColour_Exit3NamesPosition(t *testing.T) {
	code, _, errb := runCLI(t, env(), "color", "#12g")
	if code != exitBadColour || !strings.Contains(errb, `"#12g" as a colour at position 4`) {
		t.Fatalf("%d %q", code, errb)
	}
}

func TestUsageErrors_Exit2(t *testing.T) {
	for _, args := range [][]string{
		{"color"},
		{"mix", "red", "navy", "--amount", "101"},
		{"mix", "crimson", blueHue, "--space", "hsl"},
		{cmdScale, tomatoName, flagRatio, "3"},
		{cmdScale, tomatoName, flagOn, whiteName, flagRatio, "0"},
		{cmdScale, tomatoName, flagOn, whiteName, flagRatio, "-1"},
		{cmdScale, tomatoName, flagOn, whiteName, flagRatio, "NaN"},
		{"gradient", "coral", "blue", "--steps", "1"},
		{"nonsense"},
		{"color", "salmon", "-q", "-v"},
	} {
		if code, _, _ := runCLI(t, env(), args...); code != exitUsage {
			t.Errorf("%v: exit %d", args, code)
		}
	}
}

func TestMixScaleGradient(t *testing.T) {
	code, out, _ := runCLI(t, env(), "mix", "gold", whiteName, "--amount", "100", "-q")
	if code != exitOK || out != "oklch(100% 0 0)\n" {
		t.Errorf("mix: %d %q", code, out)
	}
	code, out, _ = runCLI(t, env(), cmdScale, "#3b82f6", "-q")
	if code != exitOK || strings.Count(out, "\n") != 9 {
		t.Errorf("scale: %d %q", code, out)
	}
	code, out, _ = runCLI(t, env(), cmdScale, "#3b82f6", flagOn, whiteName, flagRatio, "3", flagRatio, "4.5")
	if code != exitOK || !strings.HasPrefix(out, "  3:1    oklch(") || !strings.Contains(out, "4.5:1") {
		t.Errorf("contrast scale: %d %q", code, out)
	}
	code, out, errb := runCLI(t, env(), cmdScale, "#3b82f6", flagOn, whiteName, flagRatio, "3", flagRatio, "30", flagRatio, "4.5")
	if code != exitBelowTier || !strings.Contains(out, "3:1") || !strings.Contains(out, "4.5:1") || strings.Contains(out, "30:1") || !strings.Contains(errb, "no shade of #3b82f6 reaches 30:1 on white") {
		t.Errorf("partly reachable ratios: %d %q %q", code, out, errb)
	}
	if code, out, errb := runCLI(t, env(), cmdScale, "#777", flagOn, "#888", flagRatio, "22"); code != exitBelowTier || out != "" || !strings.Contains(errb, "no shade of #777 reaches 22:1 on #888") {
		t.Errorf("unreachable ratio: %d %q %q", code, out, errb)
	}
	code, out, _ = runCLI(t, env(), "gradient", "black", whiteName, "--steps", "2", "-q")
	if code != exitOK || out != "oklch(0% 0 0)\noklch(100% 0 0)\n" {
		t.Errorf("gradient: %d %q", code, out)
	}
}

func TestCheckUpdates_RetriesThenReports(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if calls.Add(1) == 1 {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		_, _ = w.Write([]byte(`{"tag_name":"v0.2.0"}`))
	}))
	defer srv.Close()
	version = "v0.1.0"
	t.Cleanup(func() { version = "" })
	code, out, errb := runCLI(t, env(), "check-updates", "--url", srv.URL)
	if code != exitOK || !strings.Contains(out, "latest release is v0.2.0") || !strings.Contains(errb, "2 request(s)") {
		t.Fatalf("%d %q %q", code, out, errb)
	}
}

// A pseudo-version above the latest tag is newer, not out of date; a build with no version reads as older.
func TestCheckUpdates_ComparesSemver(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(`{"tag_name":"v0.10.0"}`))
	}))
	defer srv.Close()
	t.Cleanup(func() { version = "" })
	for cur, want := range map[string]string{
		"v0.10.0":                               "relmu v0.10.0 is the latest release.\n",
		"app/v0.10.0":                           "relmu v0.10.0 is the latest release.\n",
		"v0.10.1-0.20261209120000-5d82a6a0b1c2": "relmu v0.10.1-0.20261209120000-5d82a6a0b1c2 is newer than the latest release, v0.10.0.\n",
		"app/v0.10.0-21-g6b513e7":               "relmu v0.10.0-21-g6b513e7 is newer than the latest release, v0.10.0.\n",
		"v0.10.1-4-gabc1234":                    "relmu v0.10.1-4-gabc1234 is newer than the latest release, v0.10.0.\n",
		"v0.9.0-4-gabc1234":                     "relmu v0.9.0-4-gabc1234 is installed; the latest release is v0.10.0.\n",
		"v0.9.0":                                "relmu v0.9.0 is installed; the latest release is v0.10.0.\n",
		"v0.10.0-rc.1":                          "relmu v0.10.0-rc.1 is installed; the latest release is v0.10.0.\n",
		"(devel)":                               "relmu (devel) is installed; the latest release is v0.10.0.\n",
	} {
		version = cur
		if code, out, _ := runCLI(t, env(), "check-updates", "--url", srv.URL, "-q"); code != exitOK || out != want {
			t.Errorf("%s: %d %q, want %q", cur, code, out, want)
		}
	}
	version = "app/v0.108.2-21-g6b513e7"
	if code, out, _ := runCLI(t, env(), "check-updates", "--url", srv.URL, "--format", "json"); code != exitOK || !strings.Contains(out, `"upToDate": true`) {
		t.Errorf("json: %d %q", code, out)
	}
}

func TestCheckUpdates_GivesUpWithExit5(t *testing.T) {
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		calls.Add(1)
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()
	code, _, errb := runCLI(t, env(), "check-updates", "--url", srv.URL, "--timeout", "1s")
	if code != exitNetworkErr || calls.Load() != updateAttempts || !strings.Contains(errb, "HTTP 404") {
		t.Fatalf("%d after %d calls: %q", code, calls.Load(), errb)
	}
}

func TestSpanishMessages(t *testing.T) {
	_, _, errb := runCLI(t, env("LANG", "es_ES.UTF-8"), "color", "#12g")
	if strings.Contains(errb, "Can’t read") {
		t.Fatalf("LANG=es printed English: %q", errb)
	}
}

// check-updates keeps the default transport, whose proxy comes from HTTPS_PROXY, ALL_PROXY and NO_PROXY.
func TestCheckUpdates_HonoursProxyVariables(t *testing.T) {
	if c := updateClient(time.Second); c.Transport != nil {
		t.Fatalf("custom transport %T drops the proxy variables", c.Transport)
	}
	proxy := http.DefaultTransport.(*http.Transport).Proxy
	if reflect.ValueOf(proxy).Pointer() != reflect.ValueOf(http.ProxyFromEnvironment).Pointer() {
		t.Fatal("http.DefaultTransport no longer reads the proxy from the environment")
	}
}

// Tables wrap to COLUMNS; 0, a negative or a non-number leaves the piped output unwrapped.
func TestTable_WrapsToColumns(t *testing.T) {
	widest := func(out string) int {
		n := 0
		for line := range strings.Lines(out) {
			n = max(n, utf8.RuneCountInString(strings.TrimRight(line, "\n")))
		}
		return n
	}
	for cols, wrapped := range map[string]bool{"50": true, "0": false, "-3": false, "wide": false} {
		code, out, _ := runCLI(t, env("COLUMNS", cols), "color", "oklch(70% 0.3 150)")
		if got := widest(out); code != exitOK || (got <= 50) != wrapped {
			t.Errorf("COLUMNS=%s: exit %d, widest line %d runes, wrapped want %v:\n%s", cols, code, got, wrapped, out)
		}
	}
}

// RELMU_VERBOSE turns on the log; a flag beats the opposite default, and two clashing defaults are a usage error.
func TestDefaults_QuietVerbose(t *testing.T) {
	if _, _, errb := runCLI(t, env("RELMU_VERBOSE", "1"), "color", "red"); !strings.Contains(errb, "msg=parsed") {
		t.Errorf("RELMU_VERBOSE=1 logged nothing: %q", errb)
	}
	if code, _, errb := runCLI(t, env("RELMU_QUIET", "1"), "color", "red", "-v"); code != exitOK || !strings.Contains(errb, "msg=parsed") {
		t.Errorf("-v over RELMU_QUIET: %d %q", code, errb)
	}
	if code, out, errb := runCLI(t, env("RELMU_VERBOSE", "1"), "color", "red", "-q"); code != exitOK || errb != "" || out != "oklch(62.8% 0.2577 29.23)\n" {
		t.Errorf("-q over RELMU_VERBOSE: %d %q %q", code, out, errb)
	}
	if code, _, _ := runCLI(t, env("RELMU_VERBOSE", "1", "RELMU_QUIET", "1"), "color", "red"); code != exitUsage {
		t.Errorf("both defaults: %d, want %d", code, exitUsage)
	}
}

// DEBUG turns on the log only when its comma- or space-separated list holds the word relmu.
func TestDefaults_DebugNamesRelmu(t *testing.T) {
	for v, want := range map[string]bool{"relmu": true, "express,relmu": true, "vite relmu": true, "relmux": false, "*": false, "1": false, "": false} {
		_, _, errb := runCLI(t, env("DEBUG", v), "color", "red")
		if got := strings.Contains(errb, "msg=parsed"); got != want {
			t.Errorf("DEBUG=%q: verbose %v, want %v: %q", v, got, want, errb)
		}
	}
	if code, _, errb := runCLI(t, env("DEBUG", "relmu"), "color", "red", "-q"); code != exitOK || errb != "" {
		t.Errorf("-q over DEBUG=relmu: %d %q", code, errb)
	}
}
