// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/spf13/cobra"

	"kiota.ch/damian-buho/relmu/app/format"
	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/app/palette/vocabulary"
	"kiota.ch/damian-buho/relmu/app/passport"
	"kiota.ch/damian-buho/relmu/app/rules"
	"kiota.ch/damian-buho/relmu/color"
)

func TestDescribed_MalformedBuildsStay(t *testing.T) {
	for in, want := range map[string]string{
		"v1.2.3":                "v1.2.3",
		"v1.2-g123":             "v1.2-g123",
		"v1.2-3-gabc":           "v1.2-3-gabc",
		"v1.2.3-x-gabc":         "v1.2.3-x-gabc",
		"v1.2.3-4-gdeadbee":     "v1.2.4-0.4.gdeadbee",
		"app/v1.2.3-4-gh-dirty": "v1.2.4-0.4.gh",
	} {
		if got := described(in); got != want {
			t.Errorf("described(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestFetchTag_Errors(t *testing.T) {
	ctx := context.Background()
	client := &http.Client{}
	if _, err := fetchTag(ctx, client, "://bad url"); err == nil {
		t.Error("bad URL accepted")
	}
	closed := httptest.NewServer(http.NotFoundHandler())
	url := closed.URL
	closed.Close()
	if _, err := fetchTag(ctx, client, url); err == nil {
		t.Error("unreachable server accepted")
	}
	cases := map[string]string{
		"not json":       "x",
		"no tag_name":    "{}",
		"empty tag_name": `{"tag_name": ""}`,
	}
	for name, body := range cases {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
			_, _ = w.Write([]byte(body))
		}))
		if _, err := fetchTag(ctx, client, srv.URL); err == nil {
			t.Errorf("%s accepted", name)
		}
		srv.Close()
	}
}

func TestLatestTag_CancelledAndNilContext(t *testing.T) {
	var out, errb bytes.Buffer
	a := newApp(strings.NewReader(""), &out, &errb, env())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, n, err := latestTag(ctx, "http://127.0.0.1:1/latest", time.Second, a); err == nil || n != 1 {
		t.Errorf("cancelled: n=%d err=%v", n, err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadGateway)
	}))
	var nilCtx context.Context
	defer srv.Close()
	if _, n, err := latestTag(nilCtx, srv.URL, time.Second, a); err == nil || n != updateAttempts {
		t.Errorf("nil ctx 502: n=%d err=%v", n, err)
	}
}

func TestProfile_NeverAndForce2(t *testing.T) {
	var out, errb bytes.Buffer
	a := newApp(strings.NewReader(""), &out, &errb, env())
	a.colorMode = "never"
	if _, why := a.profile(&bytes.Buffer{}); why != "--color never" {
		t.Errorf("never: why=%q", why)
	}
	b := newApp(strings.NewReader(""), &out, &errb, env("FORCE_COLOR", "2"))
	if got, why := b.profile(&bytes.Buffer{}); got != colorprofile.ANSI256 || why != forceColor {
		t.Errorf("force 2: got=%v why=%q", got, why)
	}
}

func TestColumns_WidthWins(t *testing.T) {
	var out, errb bytes.Buffer
	a := newApp(strings.NewReader(""), &out, &errb, env())
	a.width = 42
	if got := a.columns(); got != 42 {
		t.Errorf("columns = %d, want 42", got)
	}
}

func TestWrapWidest_WrapsWidestNotLast(t *testing.T) {
	rows := [][]string{{"a quite long first column here", "x"}}
	got := wrapWidest(rows, 10)
	if !strings.Contains(got[0][0], "\n") {
		t.Errorf("widest column not wrapped: %q", got[0][0])
	}
	short := [][]string{{"tiny", "x"}}
	if got := wrapWidest(short, 5); got[0][0] != "tiny" {
		t.Errorf("short rows wrapped: %q", got[0][0])
	}
}

func TestGamutTitle_All(t *testing.T) {
	for in, want := range map[string]string{
		color.SRGBSpace.Name: "sRGB", "display-p3": "Display P3", "dci-p3": "DCI-P3", "a98-rgb": "Adobe RGB (1998)",
		"prophoto-rgb": "ProPhoto RGB", "rec2020": "Rec. 2020", "acescg": "ACEScg", "otherthing": "otherthing",
	} {
		if got := gamutTitle(in); got != want {
			t.Errorf("gamutTitle(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestLightText_Branches(t *testing.T) {
	plain := lightText(passport.Physical{Real: true, Pointer: true})
	if !strings.Contains(plain, "achromatic") {
		t.Errorf("achromatic: %q", plain)
	}
	comp := lightText(passport.Physical{Real: false, Wavelength: &passport.Wavelength{NM: 500, Complementary: true, Purity: 0.5}})
	if !strings.Contains(comp, "complementary") || !strings.Contains(comp, "outside the spectral locus") {
		t.Errorf("complementary: %q", comp)
	}
}

func TestPassportFacts_TemperatureAndNoGamut(t *testing.T) {
	for colour, want := range map[string]string{
		"#808080":             "temperature",
		"oklch(65% 0.38 140)": "none of the checked gamuts",
	} {
		code, out, errb := runCLI(t, env(), "color", colour)
		if code != exitOK {
			t.Fatalf("%s: %d %s", colour, code, errb)
		}
		if !strings.Contains(out, want) {
			t.Errorf("%s output lacks %q:\n%s", colour, want, out)
		}
	}
}

func TestWidestGamut_NoPicksIsSRGB(t *testing.T) {
	vocab, err := vocabulary.Default()
	if err != nil {
		t.Fatal(err)
	}
	rs, err := rules.Load("")
	if err != nil {
		t.Fatal(err)
	}
	p, err := palette.Parse([]byte("version: 1\nname: T\ncolors: {s: '#808080'}\nvariants:\n  v:\n    kind: dark\n    tone: {normal: s, bright: s}\n    colors:\n      bg: {value: '#000000'}\n      fg: {value: '#ffffff'}\n"), "test")
	if err != nil {
		t.Fatal(err)
	}
	th, err := palette.Resolve(p, palette.Options{Vocabulary: vocab, Rules: rs})
	if err != nil {
		t.Fatal(err)
	}
	if got := widestGamut(th.Variants[0]); got != color.SRGBSpace.Name {
		t.Errorf("widestGamut without picks = %q, want %q", got, color.SRGBSpace.Name)
	}
}

func TestInspect_WideColourAndBlindStatus(t *testing.T) {
	file := filepath.Join(t.TempDir(), "wild.yaml")
	body := "version: 1\nname: wild\ncolors:\n  wide: \"oklch(65% 0.38 140)\"\n  ink: '#101010'\n  paper: '#f5f5f5'\n  bad: '#cc2222'\n" +
		"variants:\n  dark:\n    kind: dark\n    tone: {normal: wide, bright: wide}\n    colors:\n      bg: {value: ink}\n      fg: {value: paper}\n      error: {value: bad}\n      warning: {value: bad}\n      success: {value: bad}\n"
	if err := os.WriteFile(file, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	code, out, errb := runCLI(t, env(), "inspect", file)
	if code != exitOK {
		t.Fatalf("%d %s", code, errb)
	}
	for _, want := range []string{"fits none of the checked gamuts", "look alike"} {
		if !strings.Contains(out, want) {
			t.Errorf("inspect lacks %q:\n%s", want, out)
		}
	}
}

func TestInspect_Errors(t *testing.T) {
	if code, _, _ := runCLI(t, env(), "inspect", filepath.Join(t.TempDir(), "missing.yaml")); code == exitOK {
		t.Error("missing palette inspected")
	}
	broken := filepath.Join(t.TempDir(), "broken.yaml")
	if err := os.WriteFile(broken, []byte("version: 2\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, _, _ := runCLI(t, env(), "inspect", broken); code != exitFile {
		t.Errorf("broken palette: exit %d, want %d", code, exitFile)
	}
	ember := filepath.Join(repoRoot(t), "testdata", "ember.yaml")
	if code, _, _ := runCLI(t, env(), "inspect", ember, "--vocabulary", filepath.Join(t.TempDir(), "nope.yaml")); code == exitOK {
		t.Error("missing vocabulary inspected")
	}
	chained := filepath.Join(t.TempDir(), "chained.yaml")
	body := "version: 1\nname: chained\ncolors:\n  a: '#112233'\n  b: a\nvariants:\n  dark:\n    kind: dark\n    tone: {normal: a, bright: a}\n    colors:\n      bg: {value: b}\n      fg: {value: a}\n"
	if err := os.WriteFile(chained, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, _, errb := runCLI(t, env(), "inspect", chained); code == exitOK {
		t.Errorf("chained colour inspected:\n%s", errb)
	}
}

func TestPassport_DuplicateNamedSet(t *testing.T) {
	data := t.TempDir()
	dir := filepath.Join(data, "relmu", "names")
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "css.tsv"), []byte("# title: dup\nname\t#fff\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if code, _, _ := runCLI(t, env("XDG_DATA_HOME", data), "color", "red"); code != exitFile {
		t.Errorf("duplicate named set: exit %d, want %d", code, exitFile)
	}
}

func TestFlagMessage_PlainError(t *testing.T) {
	if got := flagMessage(errors.New("boom")); got != "boom" {
		t.Errorf("flagMessage = %q", got)
	}
}

func TestOnceString_NilAndType(t *testing.T) {
	o := &onceString{}
	if o.String() != "" || o.Type() != "string" {
		t.Errorf("nil onceString = %q/%q", o.String(), o.Type())
	}
}

func TestUsageFunc_PrintsHelp(t *testing.T) {
	var out, errb bytes.Buffer
	a := newApp(strings.NewReader(""), &out, &errb, env())
	root := a.root()
	if err := root.UsageFunc()(root); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(errb.String(), "Usage:") {
		t.Errorf("usage func wrote %q", errb.String())
	}
}

func TestHelpText_UngroupedCommands(t *testing.T) {
	var out, errb bytes.Buffer
	a := newApp(strings.NewReader(""), &out, &errb, env())
	root := &cobra.Command{Use: relmuFormat, Short: "test root"}
	root.AddCommand(&cobra.Command{Use: "one", Short: "first", RunE: func(*cobra.Command, []string) error { return nil }})
	if got := a.helpText(root, false); !strings.Contains(got, "Commands:") {
		t.Errorf("help lacks Commands section:\n%s", got)
	}
}

func TestPickModel_InitAndControlKeys(t *testing.T) {
	m := pickModel{items: []format.App{{Name: kittyApp}}, chosen: []bool{false}, getenv: env()}
	if cmd := m.Init(); cmd != nil {
		t.Errorf("Init cmd = %v, want nil", cmd)
	}
	if _, cmd := m.Update(tea.WindowSizeMsg{Width: 80}); cmd != nil {
		t.Errorf("window size cmd = %v, want nil", cmd)
	}
	got, cmd := m.Update(tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl})
	if !got.(pickModel).interrupted || cmd == nil {
		t.Errorf("ctrl+c: model=%+v cmd=%v", got.(pickModel), cmd)
	}
}

func TestSpinModel_InitTicks(t *testing.T) {
	m := spinModel{spin: spinner.New(spinner.WithSpinner(spinner.Dot)), label: "working"}
	if cmd := m.Init(); cmd == nil {
		t.Error("spin Init returned no tick")
	}
}

func TestPromptConfirm_CancelledContext(t *testing.T) {
	var out, errb bytes.Buffer
	a := newApp(strings.NewReader(""), &out, &errb, env())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := a.prompt(ctx, "palette"); err == nil {
		t.Error("prompt under a cancelled context succeeded")
	}
	if _, err := a.confirm(ctx, "Replace?"); err == nil {
		t.Error("confirm under a cancelled context succeeded")
	}
}

func TestPickApps_FoundEmptyUsesKnown(t *testing.T) {
	var out, errb bytes.Buffer
	a := newApp(strings.NewReader(" \r"), &out, &errb, env())
	known := []format.App{{Name: kittyApp}, {Name: "zed"}}
	got, err := a.pickApps(context.Background(), known, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Name != kittyApp {
		t.Errorf("picked = %+v", got)
	}
}

func TestPickApps_CancelledContext(t *testing.T) {
	var out, errb bytes.Buffer
	a := newApp(strings.NewReader(""), &out, &errb, env())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := a.pickApps(ctx, []format.App{{Name: kittyApp}}, nil); err == nil {
		t.Error("picker under a cancelled context succeeded")
	}
}

func devNull(t *testing.T) *os.File {
	t.Helper()
	f, err := os.OpenFile(os.DevNull, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.Close() })
	return f
}

func TestSpin_RunsOnTerminalStream(t *testing.T) {
	var out, errb bytes.Buffer
	a := newApp(strings.NewReader(""), &out, &errb, env())
	a.stderr.Forward = devNull(t)
	if err := a.spin(context.Background(), "working", func() error { return nil }); err != nil {
		t.Errorf("spin success: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	err := a.spin(ctx, "working", func() error { <-ctx.Done(); return ctx.Err() })
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("spin killed: %v, want deadline", err)
	}
}

func TestGuard_PromptEOFReturnsError(t *testing.T) {
	var out, errb bytes.Buffer
	a := newApp(devNull(t), &out, &errb, env())
	a.stderr.Forward = devNull(t)
	if !a.canPrompt() {
		t.Fatal("devnull streams do not read as terminals")
	}
	var ran bool
	root := &cobra.Command{Use: relmuFormat, SilenceUsage: true, SilenceErrors: true}
	sub := &cobra.Command{Use: "build <palette>", Args: cobra.ExactArgs(1), RunE: func(*cobra.Command, []string) error { ran = true; return nil }}
	root.AddCommand(sub)
	a.guard(sub)
	root.SetArgs([]string{"build"})
	if err := root.Execute(); err == nil {
		t.Error("guard ran the command without its argument")
	}
	if ran {
		t.Error("command ran despite the missing argument")
	}
}

// openPTY opens a pseudo-terminal pair so the guard can prompt on char-device streams with real input.
func openPTY(t *testing.T) (master, slave *os.File) {
	t.Helper()
	master, err := os.OpenFile("/dev/ptmx", os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	var n uint32
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, master.Fd(), syscall.TIOCGPTN, uintptr(unsafe.Pointer(&n))); errno != 0 {
		t.Fatalf("TIOCGPTN: %v", errno)
	}
	unlock := int32(0)
	if _, _, errno := syscall.Syscall(syscall.SYS_IOCTL, master.Fd(), syscall.TIOCSPTLCK, uintptr(unsafe.Pointer(&unlock))); errno != 0 {
		t.Fatalf("TIOCSPTLCK: %v", errno)
	}
	slave, err = os.OpenFile("/dev/pts/"+strconv.Itoa(int(n)), os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	return master, slave
}

func TestGuard_PromptsAndRuns(t *testing.T) {
	master, slave := openPTY(t)
	defer master.Close()
	defer slave.Close()
	var out, errb bytes.Buffer
	a := newApp(slave, &out, &errb, env())
	a.stderr.Forward = devNull(t)
	var got []string
	root := &cobra.Command{Use: relmuFormat, SilenceUsage: true, SilenceErrors: true}
	sub := &cobra.Command{Use: "build <palette>", Args: cobra.ExactArgs(1), RunE: func(_ *cobra.Command, args []string) error { got = append(got, args...); return nil }}
	root.AddCommand(sub)
	a.guard(sub)
	root.SetArgs([]string{"build"})
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	root.SetContext(ctx)
	done := make(chan error, 1)
	go func() { done <- root.Execute() }()
	// Poll until bubbletea has put the slave in raw mode, then type the answer.
	deadline := time.Now().Add(9 * time.Second)
	for {
		var termios syscall.Termios
		_, _, errno := syscall.Syscall(syscall.SYS_IOCTL, slave.Fd(), syscall.TCGETS, uintptr(unsafe.Pointer(&termios)))
		if errno == 0 && termios.Lflag&syscall.ICANON == 0 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("slave never entered raw mode")
		}
		time.Sleep(10 * time.Millisecond)
	}
	if _, err := master.WriteString("ember\r"); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatalf("guarded build: %v", err)
	}
	if len(got) != 1 || got[0] != "ember" {
		t.Errorf("command args = %v, want [ember]", got)
	}
}
