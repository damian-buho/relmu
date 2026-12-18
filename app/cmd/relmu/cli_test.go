// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"bytes"
	"context"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"github.com/spf13/cobra"

	"kiota.ch/damian-buho/relmu/app/format"
	"kiota.ch/damian-buho/relmu/app/internal/notices"
	"kiota.ch/damian-buho/relmu/color"
)

// Flags beat RELMU_<FLAG>, which beats the user config, which beats the system config.
func TestDefaults_Precedence(t *testing.T) {
	user, system := t.TempDir(), t.TempDir()
	for _, dir := range []string{user, system} {
		if err := os.MkdirAll(filepath.Join(dir, "relmu"), 0o750); err != nil {
			t.Fatal(err)
		}
	}
	write := func(dir, body string) {
		if err := os.WriteFile(filepath.Join(dir, "relmu", "config.yaml"), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(system, "version: 1\ndefaults: {tier: body, steps: \"3\"}\n")
	write(user, "version: 1\ndefaults: {tier: text}\n")
	base := []string{"XDG_CONFIG_HOME", user, "XDG_CONFIG_DIRS", system}
	pair := []string{"contrast", "#767676", "#ffffff", "-q"}
	for _, c := range []struct {
		env  []string
		args []string
		want int
	}{
		{nil, nil, exitOK},
		{[]string{"RELMU_TIER", tierBody}, nil, exitBelowTier},
		{[]string{"RELMU_TIER", tierBody}, []string{"--tier", tierText}, exitOK},
	} {
		code, _, errb := runCLI(t, env(append(base, c.env...)...), append(pair, c.args...)...)
		if code != c.want {
			t.Errorf("%v %v: exit %d, want %d (%q)", c.env, c.args, code, c.want, errb)
		}
	}
	if code, out, _ := runCLI(t, env(base...), "gradient", "black", whiteName, "-q"); code != exitOK || strings.Count(out, "\n") != 3 {
		t.Errorf("system default steps: %d %q", code, out)
	}
	write(user, "version: 1\ndefaults: {teir: text}\n")
	if code, _, errb := runCLI(t, env(base...), "color", "red"); code != exitFile || !strings.Contains(errb, "defaults names --teir") {
		t.Errorf("typo: %d %q", code, errb)
	}
	write(user, "version: 1\n")
	if code, _, errb := runCLI(t, env(append(base, "RELMU_STEPS", "many")...), "gradient", "black", whiteName); code != exitUsage || !strings.Contains(errb, "RELMU_STEPS sets --steps") {
		t.Errorf("bad env value: %d %q", code, errb)
	}
}

func TestColor_ToOneModel(t *testing.T) {
	code, out, _ := runCLI(t, env(), "color", "#eab308", "--to", "HCT")
	if code != exitOK || out != "hct(87.25 57.41 75.92)\n" {
		t.Errorf("--to hct: %d %q", code, out)
	}
	if code, _, errb := runCLI(t, env(), "color", "#eab308", "--to", "munsell"); code != exitUsage || !strings.Contains(errb, "ansi16") {
		t.Errorf("--to munsell: %d %q", code, errb)
	}
	if code, _, errb := runCLI(t, env(), "color", "#eab308", "--to", "hct", "--to", "oklch"); code != exitUsage || !strings.Contains(errb, "--to is given twice") {
		t.Errorf("--to twice: %d %q", code, errb)
	}
	code, out, _ = runCLI(t, env(), "color", "#eab308", "--to", "oklch", "--format", "json")
	if code != exitOK || !strings.Contains(out, `"model": "oklch"`) || !strings.Contains(out, `"value": "oklch(`) {
		t.Errorf("--to json: %d %q", code, out)
	}
}

func TestPlain_OneRecordPerLine(t *testing.T) {
	code, out, _ := runCLI(t, env("FORCE_COLOR", "3"), "color", "#eab308", "--format", "tsv")
	if code != exitOK || !strings.HasPrefix(out, "hex\t#eab308\nrgb\trgb(234 179 8)\n") || !strings.Contains(out, "\noklch\toklch(79.52% 0.1617 86.05)\n") || strings.Contains(out, "\x1b") || strings.Contains(out, "  ") {
		t.Errorf("color: %d %q", code, out)
	}
	code, out, _ = runCLI(t, env(), "gradient", "black", whiteName, "--steps", "2", "--format", "tsv")
	if code != exitOK || out != "1\toklch(0% 0 0)\t#000000\n2\toklch(100% 0 0)\t#ffffff\n" {
		t.Errorf("gradient: %d %q", code, out)
	}
}

func TestBuild_QuietPrintsNothing(t *testing.T) {
	code, out, errb := runCLI(t, env(), "build", deus, flagRules, t.TempDir(), "-q")
	if code != exitOK || out != "" || errb != "" {
		t.Errorf("%d %q %q", code, out, errb)
	}
}

func TestFileErrors_Exit6WithFix(t *testing.T) {
	code, _, errb := runCLI(t, env(), "build", "nofile.yaml")
	if code != exitFile || errb != "error: Can’t open nofile.yaml: no such file.\nCheck the path, then run the command again.\n" {
		t.Errorf("%d %q", code, errb)
	}
}

func TestUnexpectedError_ReportsBug(t *testing.T) {
	a := newApp(strings.NewReader(""), &bytes.Buffer{}, &bytes.Buffer{}, env())
	var errb bytes.Buffer
	a.stderr.Forward = &errb
	root := a.root()
	if code := a.exitCode(t.Context(), root, strings.Fields("color secret-arg"), os.ErrClosed); code != exitInternal {
		t.Fatalf("exit %d", code)
	}
	if !strings.Contains(errb.String(), issuesURL+"/new?") || strings.Contains(errb.String(), "secret-arg") {
		t.Errorf("%q", errb.String())
	}
}

func TestCrash_WritesStateFile(t *testing.T) {
	state := t.TempDir()
	var errb bytes.Buffer
	a := newApp(strings.NewReader(""), &bytes.Buffer{}, &errb, env("XDG_STATE_HOME", state))
	if code := a.crash(a.root(), strings.Fields("build /home/me/secret.yaml"), "boom"); code != exitInternal {
		t.Fatalf("exit %d", code)
	}
	files, _ := filepath.Glob(filepath.Join(state, "relmu", "crash-*.txt"))
	if len(files) != 1 {
		t.Fatalf("crash files %v; stderr %q", files, errb.String())
	}
	data, _ := os.ReadFile(files[0])
	if !strings.Contains(string(data), "panic: boom") || !strings.Contains(errb.String(), files[0]) || strings.Contains(errb.String(), "secret.yaml") {
		t.Errorf("%q / %q", data, errb.String())
	}
}

func TestInterrupted_Exit130(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	var out, errb bytes.Buffer
	if code := run(ctx, []string{"fmt", "x.yaml"}, strings.NewReader(""), &out, &errb, env()); code != exitInterrupted || errb.String() != "Stopped.\n" {
		t.Errorf("%d %q", code, errb.String())
	}
}

func TestCompletion_BashZshAndFish(t *testing.T) {
	for _, shell := range []string{shellBash, shellZsh, shellFish} {
		if code, out, _ := runCLI(t, env(), "completion", shell); code != exitOK || !strings.Contains(out, "relmu") {
			t.Errorf("%s: %d %d bytes", shell, code, len(out))
		}
	}
}

func TestConvert_OutputDashIsStdout(t *testing.T) {
	code, out, _ := runCLI(t, env(), "convert", deusDark, flagTo, konsoleFormat, "-o", "-", flagRules, t.TempDir(), "-q")
	if code != exitOK || !strings.Contains(out, "[Background]") {
		t.Errorf("%d %q", code, out[:min(len(out), 80)])
	}
}

// Every message color.Parse fails with has a translation entry.
func TestParseFormats_CoverParser(t *testing.T) {
	file, err := parser.ParseFile(token.NewFileSet(), "../../../color/parse.go", nil, 0)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	ast.Inspect(file, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		if sel, isSel := call.Fun.(*ast.SelectorExpr); isSel && sel.Sel.Name == "fail" && len(call.Args) > 1 {
			lit := call.Args[1].(*ast.BasicLit)
			format, _ := strconv.Unquote(lit.Value)
			if _, ok := parseFormats(format); !ok {
				t.Errorf("no translation entry for %q", format)
			}
			n++
		}
		return true
	})
	if n == 0 {
		t.Fatal("found no p.fail call")
	}
}

func TestPlaceholders_FromUseLine(t *testing.T) {
	for use, want := range map[string]string{"fmt <palette.yaml>...": "palette.yaml", "contrast <foreground> <background>": "foreground background", "list": "", "help [command]": ""} {
		if got := strings.Join(placeholders(&cobra.Command{Use: use}), " "); got != want {
			t.Errorf("%q: %q, want %q", use, got, want)
		}
	}
}

func TestPromptModel_EnterTypesEscCancels(t *testing.T) {
	in := textinput.New()
	in.Focus()
	var m tea.Model = promptModel{input: in}
	_ = m.Init()
	m, _ = m.Update(tea.KeyPressMsg{Code: 'r', Text: "r"})
	m, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if got := m.(promptModel); got.input.Value() != "r" || got.cancelled || cmd == nil || !strings.Contains(m.View().Content, "r") {
		t.Errorf("enter: %+v", got.input.Value())
	}
	m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if !m.(promptModel).cancelled {
		t.Error("esc did not cancel")
	}
}

func TestSpinModel_QuitsWhenDone(t *testing.T) {
	var m tea.Model = spinModel{spinner.New(), "working"}
	if m.Init() == nil || !strings.Contains(m.View().Content, "working") {
		t.Fatal("no tick or label")
	}
	m, _ = m.Update(m.(spinModel).spin.Tick())
	if _, cmd := m.Update(spinDone{}); cmd == nil {
		t.Error("done did not quit")
	}
}

func TestVerbose_LogsWithoutTimestamps(t *testing.T) {
	code, _, errb := runCLI(t, env(), "color", "red", "-v")
	if code != exitOK || !strings.Contains(errb, "level=DEBUG") || strings.Contains(errb, "time=") {
		t.Errorf("%d %q", code, errb)
	}
	code, _, errb = runCLI(t, env(), "color", "red", "-v", "--format", "json")
	if code != exitOK || !strings.HasPrefix(errb, `{"level":"DEBUG"`) {
		t.Errorf("json: %d %q", code, errb)
	}
}

func TestHelpCommand(t *testing.T) {
	if code, out, _ := runCLI(t, env("LANGUAGE", "es"), "help", "color"); code != exitOK || !strings.Contains(out, "docs/es/USAGE.md#relmu-color") {
		t.Errorf("help color: %d %q", code, out)
	}
	if code, _, errb := runCLI(t, env(), "help", "nope"); code != exitUsage || !strings.Contains(errb, `no command or glossary entry "nope"`) {
		t.Errorf("help nope: %d %q", code, errb)
	}
}

func TestFileErrors_DirectoryAndPermission(t *testing.T) {
	dir := t.TempDir()
	if code, _, errb := runCLI(t, env(), "build", dir); code != exitFile || !strings.Contains(errb, "it is a directory") {
		t.Errorf("dir: %d %q", code, errb)
	}
	locked := filepath.Join(dir, "locked.yaml")
	if err := os.WriteFile(locked, nil, 0o000); err != nil {
		t.Fatal(err)
	}
	if os.Geteuid() == 0 {
		t.Skip("root reads any file")
	}
	if code, _, errb := runCLI(t, env(), "build", locked); code != exitFile || !strings.Contains(errb, "permission denied") || !strings.Contains(errb, "ls -l "+locked) {
		t.Errorf("perm: %d %q", code, errb)
	}
}

func TestFlagErrors_ShorthandAndSyntax(t *testing.T) {
	for args, want := range map[string]string{"color red -z": "no flag -z", "color red ---x": `can’t read "---x" as a flag`} {
		if code, _, errb := runCLI(t, env(), strings.Fields(args)...); code != exitUsage || !strings.Contains(errb, want) {
			t.Errorf("%s: %d %q", args, code, errb)
		}
	}
}

func TestParseMessage_FallsBackToEnglish(t *testing.T) {
	if got := parseMessage(&color.ParseError{Msg: "new reason", Format: "new %s"}); got != "new reason" {
		t.Errorf("%q", got)
	}
}

// Every help screen links a heading of the English usage page that exists.
func TestDocsLink_AnchorExists(t *testing.T) {
	doc, err := os.ReadFile(filepath.Join("..", "..", "..", "docs", "USAGE.md"))
	if err != nil {
		t.Fatal(err)
	}
	anchors := map[string]bool{}
	for line := range strings.Lines(string(doc)) {
		if title, ok := strings.CutPrefix(strings.TrimLeft(line, "#"), " "); ok && strings.HasPrefix(line, "#") {
			anchors[strings.ReplaceAll(strings.ToLower(strings.Trim(strings.TrimSpace(title), "`")), " ", "-")] = true
		}
	}
	var walk func(*cobra.Command)
	walk = func(c *cobra.Command) {
		if _, anchor, ok := strings.Cut(docsLink(c), "#"); ok && c.Name() != helpName && !anchors[anchor] {
			t.Errorf("%s links #%s, which no heading of docs/USAGE.md makes", c.CommandPath(), anchor)
		}
		for _, sub := range c.Commands() {
			walk(sub)
		}
	}
	walk(newApp(nil, &bytes.Buffer{}, &bytes.Buffer{}, env()).root())
}

// --tier takes any floor of the loaded rule packs, user ones included, and gates at the floor’s edge (#767676 on white is 4.54:1).
func TestContrast_TierFromRulePacks(t *testing.T) {
	conf := t.TempDir()
	rulesDir := filepath.Join(conf, "relmu", "rules")
	if err := os.MkdirAll(rulesDir, 0o750); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		floor string
		want  int
	}{{"4.54", exitOK}, {"4.55", exitBelowTier}} {
		pack := "version: 1\nname: house\nsource: {citation: test}\nlookups:\n  floors:\n    - {name: house, wcag: " + c.floor + ", apca: 0.0}\n"
		if err := os.WriteFile(filepath.Join(rulesDir, "house.yaml"), []byte(pack), 0o600); err != nil {
			t.Fatal(err)
		}
		code, _, errb := runCLI(t, env("XDG_CONFIG_HOME", conf, "RELMU_NO_PACKS", "1"), "contrast", "#767676", "#ffffff", "--tier", "house", "-q")
		if code != c.want {
			t.Errorf("floor %s: exit %d, want %d (%q)", c.floor, code, c.want, errb)
		}
	}
	if code, _, _ := runCLI(t, env(), "contrast", "#767676", "#ffffff", "--tier", tierAmbient, "-q"); code != exitOK {
		t.Errorf("syntax-role tier ambient: exit %d", code)
	}
	if code, _, errb := runCLI(t, env(), "contrast", "#767676", "#ffffff", "--tier", "nope"); code != exitUsage || !strings.Contains(errb, "body, critical, structural") {
		t.Errorf("unknown tier: %d %q", code, errb)
	}
}

// notices prints the embedded third-party text untouched.
func TestNotices_PrintsEmbeddedText(t *testing.T) {
	code, out, _ := runCLI(t, env(), "notices")
	if code != exitOK || out != notices.Text {
		t.Errorf("exit %d, %d bytes of %d", code, len(out), len(notices.Text))
	}
}

// --format yaml prints the JSON keys in order, quoting only where YAML must; markdown belongs to a few commands; RELMU_FORMAT sets it.
func TestFormat_Values(t *testing.T) {
	code, out, _ := runCLI(t, env(), "color", "teal", "--format", "yaml")
	if code != exitOK || !strings.HasPrefix(out, "color: oklch(54.31% 0.0927 194.77)\nhex: '#008080'\n") {
		t.Errorf("yaml: %d %q", code, out[:min(80, len(out))])
	}
	if code, _, errb := runCLI(t, env(), "color", "teal", "--format", "markdown"); code != exitUsage || !strings.Contains(errb, "relmu color has no Markdown output") {
		t.Errorf("markdown on color: %d %q", code, errb)
	}
	if code, _, errb := runCLI(t, env(), "color", "teal", "--format", "xml"); code != exitUsage || !strings.Contains(errb, `not "xml"`) {
		t.Errorf("xml: %d %q", code, errb)
	}
	if code, out, _ := runCLI(t, env("RELMU_FORMAT", "json"), "color", "teal"); code != exitOK || !strings.HasPrefix(out, "{\n") {
		t.Errorf("RELMU_FORMAT=json: %d %q", code, out[:min(40, len(out))])
	}
	if code, out, _ := runCLI(t, env(), "build", "example:dusk", "--format", "markdown", flagRules, t.TempDir()); code != exitOK || !strings.HasPrefix(out, "# Dusk palette report") {
		t.Errorf("build markdown: %d %q", code, out[:min(40, len(out))])
	}
}

// The app picker moves, wraps, toggles, accepts and cancels.
func TestPickModel_Keys(t *testing.T) {
	var m tea.Model = pickModel{items: []format.App{{Name: kittyApp, Title: kittyApp}, {Name: zedApp, Title: "Zed"}}, chosen: []bool{true, true}}
	m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyUp})
	m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeySpace, Text: " "})
	if view := m.View().Content; !strings.Contains(view, "> [ ] Zed (zed)") || !strings.Contains(view, "  [x] kitty (kitty)") {
		t.Errorf("view after up and space:\n%s", view)
	}
	m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	if m.(pickModel).cursor != 0 {
		t.Errorf("cursor %d after down from the last item, want 0", m.(pickModel).cursor)
	}
	m, _ = m.Update(tea.KeyPressMsg{Code: 'a', Text: "a"})
	if got := m.(pickModel).chosen; !got[0] || !got[1] {
		t.Errorf("a picked %v, want all", got)
	}
	m, _ = m.Update(tea.KeyPressMsg{Code: 'a', Text: "a"})
	if got := m.(pickModel).chosen; got[0] || got[1] {
		t.Errorf("a again left %v, want none", got)
	}
	if _, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter}); cmd == nil {
		t.Error("enter does not quit")
	}
	m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if !m.(pickModel).cancelled {
		t.Error("escape does not cancel")
	}
}

// A cancelled picker ends quietly, Ctrl-C keeps its code, and accepting nothing is a usage error.
func TestPickedApps_CancelInterruptAndEmpty(t *testing.T) {
	items := []format.App{{Name: kittyApp}, {Name: zedApp}}
	if apps, err := pickedApps(pickModel{items: items, chosen: []bool{false, false}, cancelled: true}); apps != nil || !errors.Is(err, errCancelled) {
		t.Errorf("cancel: %v %v", apps, err)
	}
	if _, err := pickedApps(pickModel{items: items, chosen: []bool{false, false}, interrupted: true}); errors.Is(err, errCancelled) || !strings.Contains(err.Error(), "Stopped.") {
		t.Errorf("interrupt: %v", err)
	}
	var ee *exitError
	if _, err := pickedApps(pickModel{items: items, chosen: []bool{false, false}}); !errors.As(err, &ee) || ee.code != exitUsage {
		t.Errorf("empty: %v", err)
	}
	if apps, err := pickedApps(pickModel{items: items, chosen: []bool{false, true}}); err != nil || len(apps) != 1 || apps[0].Name != zedApp {
		t.Errorf("picked: %v %v", apps, err)
	}
}
