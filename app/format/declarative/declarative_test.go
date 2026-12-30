// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package declarative

import (
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"kiota.ch/damian-buho/relmu/app/format"
	"kiota.ch/damian-buho/relmu/app/internal/deustest"
	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/app/palette/vocabulary"
	"kiota.ch/damian-buho/relmu/app/rules"
)

// files builds a targets directory from path → content pairs.
func files(kv ...string) fstest.MapFS {
	m := fstest.MapFS{}
	for i := 0; i < len(kv); i += 2 {
		m[kv[i]] = &fstest.MapFile{Data: []byte(kv[i+1])}
	}
	return m
}

// one loads dir and returns the exporter named name.
func one(t *testing.T, dir fstest.MapFS, name string) Exporter {
	t.Helper()
	es, err := Load(dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range es {
		if e.Name() == name {
			return e
		}
	}
	t.Fatalf("no target %s in %v", name, es)
	return Exporter{}
}

// hexOf is the tag’s colour in the named variant of the Deus theme.
func hexOf(t *testing.T, theme *palette.Theme, variant, tag string) string {
	t.Helper()
	for _, v := range theme.Variants {
		if v.Name == variant {
			c, err := v.Pick(tag)
			if err != nil {
				t.Fatal(err)
			}
			return c.Hex()
		}
	}
	t.Fatalf("no variant %s", variant)
	return ""
}

func TestExport_BothEngines(t *testing.T) {
	dir := files(
		"app.yaml", "version: 1\nname: app\nartifacts:\n  - {file: '{{.variant_slug}}.conf', template: app/conf.tmpl}\n  - {file: '{{variant_slug}}.css', template: app/css.mustache}\n",
		"app/conf.tmpl", `{{.name}} {{.kind}} bg={{.colors.bg.hex}} info={{tag "info" | hex}} sel={{tag "accent" | rgba 0.5}}`,
		"app/css.mustache", "{{slug}} {{kind}} bg={{colors.bg.hex_no_hash}} fg-faint={{colors.fg-faint.hex}}",
	)
	theme := deustest.Theme(t)
	out, err := one(t, dir, "app").Export(theme)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 2*len(theme.Variants) {
		t.Fatalf("rendered %v", slices.Sorted(mapKeys(out)))
	}
	for _, v := range theme.Variants {
		conf := string(out[strings.ToLower(v.Name)+".conf"])
		want := theme.Name + " " + v.Kind + " bg=" + hexOf(t, theme, v.Name, "bg") + " info=" + hexOf(t, theme, v.Name, "info")
		if !strings.HasPrefix(conf, want+" sel=rgba(") {
			t.Errorf("%s conf = %q, want prefix %q", v.Name, conf, want)
		}
		css := string(out[strings.ToLower(v.Name)+".css"])
		want = " " + v.Kind + " bg=" + strings.TrimPrefix(hexOf(t, theme, v.Name, "bg"), "#") + " fg-faint=" + hexOf(t, theme, v.Name, "fg-faint")
		if !strings.HasSuffix(css, want) {
			t.Errorf("%s css = %q, want suffix %q", v.Name, css, want)
		}
	}
}

// frameworkTheme serves a css-- variable, which deustest’s Deus does not.
func frameworkTheme(t *testing.T) *palette.Theme {
	t.Helper()
	vocab, err := vocabulary.Default()
	if err != nil {
		t.Fatal(err)
	}
	rs, err := rules.Load("")
	if err != nil {
		t.Fatal(err)
	}
	p, err := palette.Parse([]byte(`version: 1
name: apps
colors: {ink: '#101010', paper: '#f0f0f0'}
variants:
  dark:
    kind: dark
    tone: {normal: paper, bright: paper}
    colors:
      bg: {value: ink}
      bg-line: {value: ink}
      fg: {value: paper}
      accent: {value: paper, serves: [css--pico-primary]}
`), "test")
	if err != nil {
		t.Fatal(err)
	}
	th, err := palette.Resolve(p, palette.Options{Vocabulary: vocab, Rules: rs})
	if err != nil {
		t.Fatal(err)
	}
	return th
}

// A served framework variable reaches .colors in both engines, and tag too.
func TestExport_FrameworkTag(t *testing.T) {
	dir := files(
		"f.yaml", "version: 1\nname: f\nartifacts:\n  - {file: f.txt, template: f.tmpl}\n  - {file: fm.txt, template: f.mustache}\n",
		"f.tmpl", `{{index .colors "css--pico-primary" "hex"}} {{tag "css--pico-primary" | hex}}`,
		"f.mustache", "{{colors.css--pico-primary.hex}}",
	)
	out, err := one(t, dir, "f").Export(frameworkTheme(t))
	if err != nil {
		t.Fatal(err)
	}
	for file, want := range map[string]string{"f.txt": "#f0f0f0 #f0f0f0", "fm.txt": "#f0f0f0"} {
		if got := string(out[file]); got != want {
			t.Errorf("%s = %q, want %q", file, got, want)
		}
	}
}

func TestExport_KindLimitsVariants(t *testing.T) {
	dir := files(
		"k.yaml", "version: 1\nname: k\nartifacts:\n  - {file: dark.txt, template: d.tmpl, kind: dark}\n  - {file: light.txt, template: d.tmpl, kind: light}\n",
		"d.tmpl", "{{.variant}}",
	)
	out, err := one(t, dir, "k").Export(deustest.Theme(t))
	if err != nil {
		t.Fatal(err)
	}
	for file, kind := range map[string]string{"dark.txt": palette.KindDark, "light.txt": palette.KindLight} {
		theme := deustest.Theme(t)
		i := slices.IndexFunc(theme.Variants, func(v *palette.Variant) bool { return v.Kind == kind })
		if got := string(out[file]); got != theme.Variants[i].Name {
			t.Errorf("%s = %q, want %q", file, got, theme.Variants[i].Name)
		}
	}
}

func TestExport_SameFileTwiceFails(t *testing.T) {
	dir := files("s.yaml", "version: 1\nname: s\nartifacts:\n  - {file: one.txt, template: t.tmpl}\n", "t.tmpl", "x")
	_, err := one(t, dir, "s").Export(deustest.Theme(t))
	if err == nil || !strings.Contains(err.Error(), "both write one.txt") {
		t.Errorf("err = %v", err)
	}
	if _, ok := errors.AsType[format.UsageError](err); !ok {
		t.Errorf("err %v is not a UsageError", err)
	}
}

// A file name rendered outside the output is a usage error: the target declares a bad template.
func TestExport_FileOutsideOutputFails(t *testing.T) {
	for _, name := range []string{"../x", "/etc/x", ""} {
		dir := files("o.yaml", "version: 1\nname: o\nartifacts:\n  - {file: 'x{{\"\"}}', template: t.tmpl, kind: dark}\n", "t.tmpl", "x")
		dir["o.yaml"].Data = []byte(strings.Replace(string(dir["o.yaml"].Data), "x{{\"\"}}", name+"{{\"\"}}", 1))
		_, err := one(t, dir, "o").Export(deustest.Theme(t))
		if err == nil {
			t.Errorf("file %q rendered", name)
			continue
		}
		if _, ok := errors.AsType[format.UsageError](err); !ok {
			t.Errorf("file %q: err %v is not a UsageError", name, err)
		}
	}
}

func TestExport_UnknownTagFails(t *testing.T) {
	dir := files("u.yaml", "version: 1\nname: u\nartifacts:\n  - {file: u.txt, template: t.tmpl, kind: dark}\n", "t.tmpl", `{{tag "no-such-tag" | hex}}`)
	if _, err := one(t, dir, "u").Export(deustest.Theme(t)); err == nil || !strings.Contains(err.Error(), "no-such-tag") {
		t.Errorf("err = %v", err)
	}
}

func TestExport_MustacheTypoFails(t *testing.T) {
	dir := files("m.yaml", "version: 1\nname: m\nartifacts:\n  - {file: m.txt, template: t.mustache, kind: dark}\n", "t.mustache", "{{colors.bgg.hex}}")
	if _, err := one(t, dir, "m").Export(deustest.Theme(t)); err == nil || !strings.Contains(err.Error(), `missing variable "colors.bgg.hex"`) {
		t.Errorf("err = %v", err)
	}
}

func TestLoad_ExtendsReplacesSameFile(t *testing.T) {
	dir := files(
		"base.yaml", "version: 1\nname: base\nartifacts:\n  - {file: a.txt, template: base/a.tmpl, kind: dark}\n  - {file: b.txt, template: base/b.tmpl, kind: dark}\n",
		"base/a.tmpl", "base a", "base/b.tmpl", "base b",
		"mine.yaml", "version: 1\nname: mine\nextends: base\nartifacts:\n  - {file: a.txt, template: mine/a.tmpl, kind: dark}\n  - {file: c.txt, template: mine/c.tmpl, kind: dark}\n",
		"mine/a.tmpl", "mine a", "mine/c.tmpl", "mine c",
	)
	e := one(t, dir, "mine")
	var order []string
	for _, a := range e.artifacts {
		order = append(order, a.File)
	}
	if !slices.Equal(order, []string{"a.txt", "b.txt", "c.txt"}) {
		t.Errorf("artifact order %v", order)
	}
	out, err := e.Export(deustest.Theme(t))
	if err != nil {
		t.Fatal(err)
	}
	for file, want := range map[string]string{"a.txt": "mine a", "b.txt": "base b", "c.txt": "mine c"} {
		if got := string(out[file]); got != want {
			t.Errorf("%s = %q, want %q", file, got, want)
		}
	}
}

// A target’s gamut is its own, else its parent’s, else sRGB.
func TestLoad_GamutInherits(t *testing.T) {
	const art = "artifacts:\n  - {file: a, template: t.tmpl}\n"
	dir := files("base.yaml", "version: 1\nname: base\ngamut: display-p3\n"+art, "kid.yaml", "version: 1\nname: kid\nextends: base\n"+art,
		"own.yaml", "version: 1\nname: own\nextends: base\ngamut: rec2020\n"+art, "plain.yaml", "version: 1\nname: plain\n"+art, "t.tmpl", "")
	for name, want := range map[string]string{"base": "display-p3", "kid": "display-p3", "own": "rec2020", "plain": "srgb"} {
		if got := format.GamutOf(one(t, dir, name)).Name; got != want {
			t.Errorf("%s: gamut %s, want %s", name, got, want)
		}
	}
}

// extends crosses directories, each template read from its own; one name in two directories names both files.
func TestLoadDirs_AcrossDirs(t *testing.T) {
	user := Dir{"user", files("base.yaml", "version: 1\nname: base\nartifacts:\n  - {file: a.txt, template: a.tmpl, kind: dark}\n", "a.tmpl", "user a")}
	pk := Dir{"pack", files("mine.yaml", "version: 1\nname: mine\nextends: base\nartifacts:\n  - {file: b.txt, template: b.tmpl, kind: dark}\n", "b.tmpl", "pack b")}
	es, err := LoadDirs(nil, user, pk)
	if err != nil || len(es) != 2 || es[1].Name() != "mine" || es[1].Origin() != "pack/mine.yaml" {
		t.Fatalf("%v %v", es, err)
	}
	out, err := es[1].Export(deustest.Theme(t))
	if err != nil || string(out["a.txt"]) != "user a" || string(out["b.txt"]) != "pack b" {
		t.Errorf("%q %v", out, err)
	}
	clash := Dir{"other", files("x.yaml", "version: 1\nname: base\nartifacts:\n  - {file: x, template: a.tmpl}\n", "a.tmpl", "x")}
	if _, err := LoadDirs(nil, user, clash); err == nil || err.Error() != "target base is declared in both user/base.yaml and other/x.yaml" {
		t.Errorf("clash: %v", err)
	}
}

func TestLoad_Errors(t *testing.T) {
	const art = "artifacts:\n  - {file: a, template: t.tmpl}\n"
	for name, c := range map[string]struct {
		dir  fstest.MapFS
		want string
	}{
		"cycle":       {files("a.yaml", "version: 1\nname: a\nextends: b\n"+art, "b.yaml", "version: 1\nname: b\nextends: a\n"+art, "t.tmpl", ""), "cycle: a → b → a"},
		"self":        {files("a.yaml", "version: 1\nname: a\nextends: a\n"+art, "t.tmpl", ""), "cycle: a → a"},
		"unknown":     {files("a.yaml", "version: 1\nname: a\nextends: nope\n"+art, "t.tmpl", ""), "a extends nope"},
		"twice":       {files("a.yaml", "version: 1\nname: x\n"+art, "b.yaml", "version: 1\nname: x\n"+art, "t.tmpl", ""), "both a.yaml and b.yaml"},
		"outside":     {files("a.yaml", "version: 1\nname: a\nartifacts:\n  - {file: a, template: ../t.tmpl}\n"), "outside the targets directory"},
		"missing":     {files("a.yaml", "version: 1\nname: a\n"+art), "t.tmpl"},
		"no artifact": {files("a.yaml", "version: 1\nname: a\n"), "has no artifacts"},
		"bad kind":    {files("a.yaml", "version: 1\nname: a\nartifacts:\n  - {file: a, template: t.tmpl, kind: dim}\n"), `kind "dim"`},
		"version":     {files("a.yaml", "version: 2\nname: a\n"+art), "version 2"},
		"no name":     {files("a.yaml", "version: 1\n"+art), "needs a name"},
		"no file":     {files("a.yaml", "version: 1\nname: a\nartifacts:\n  - {template: t.tmpl}\n"), "needs file and template"},
		"unknown key": {files("a.yaml", "version: 1\nname: a\nformat: x\n"+art), "format"},
		"bad gamut":   {files("a.yaml", "version: 1\nname: a\ngamut: p3\n"+art, "t.tmpl", ""), `gamut "p3"`},
	} {
		if _, err := Load(c.dir, nil); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: err = %v, want %q", name, err, c.want)
		}
	}
}

func TestLoad_EmptyDirHasNone(t *testing.T) {
	for _, dir := range []fstest.MapFS{{}, files("README.md", "not a target")} {
		if es, err := Load(dir, nil); err != nil || es != nil {
			t.Errorf("%v %v", es, err)
		}
	}
	if es, err := Load(os.DirFS(t.TempDir()+"/missing"), nil); err != nil || es != nil {
		t.Errorf("missing dir: %v %v", es, err)
	}
}

// The published schema lists exactly the fields Target and Artifact decode.
func TestSchema_MatchesTarget(t *testing.T) {
	data, err := os.ReadFile("../../../schema/target-v1.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Properties map[string]json.RawMessage `json:"properties"`
		Defs       map[string]struct {
			Properties map[string]json.RawMessage `json:"properties"`
		} `json:"$defs"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	for what, c := range map[string]struct {
		props map[string]json.RawMessage
		typ   reflect.Type
	}{
		"target":   {doc.Properties, reflect.TypeFor[Target]()},
		"artifact": {doc.Defs["artifact"].Properties, reflect.TypeFor[Artifact]()},
	} {
		got := slices.Sorted(mapKeys(c.props))
		var want []string
		for f := range c.typ.Fields() {
			want = append(want, strings.Split(f.Tag.Get("yaml"), ",")[0])
		}
		slices.Sort(want)
		if !slices.Equal(got, want) {
			t.Errorf("%s: schema %v, Go %v", what, got, want)
		}
	}
}

func mapKeys[V any](m map[string]V) func(func(string) bool) {
	return func(yield func(string) bool) {
		for k := range m {
			if !yield(k) {
				return
			}
		}
	}
}
