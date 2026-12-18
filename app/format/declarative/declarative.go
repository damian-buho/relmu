// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package declarative turns target files (YAML naming artifacts and their templates) into exporters, so an app needs no Go code.
package declarative

import (
	"bytes"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"maps"
	"path"
	"slices"
	"strings"
	gotemplate "text/template"

	"go.yaml.in/yaml/v3"

	"kiota.ch/damian-buho/relmu/app/format"
	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/app/template"
	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/gamut"
)

// Artifact is one file a target renders: its name and body are templates, Kind limits it to dark or light variants.
type Artifact struct {
	File     string `yaml:"file" json:"file"`
	Template string `yaml:"template" json:"template"`
	Kind     string `yaml:"kind,omitempty" json:"kind,omitempty"`
}

// Target is a target file, schema v1.
type Target struct {
	Version     int        `yaml:"version" json:"version"`
	Name        string     `yaml:"name" json:"name"`
	Description string     `yaml:"description,omitempty" json:"description,omitempty"`
	Extends     string     `yaml:"extends,omitempty" json:"extends,omitempty"`
	Gamut       string     `yaml:"gamut,omitempty" json:"gamut,omitempty"`
	Artifacts   []Artifact `yaml:"artifacts,omitempty" json:"artifacts,omitempty"`
}

// artifact is an Artifact with its template text read from beside the file that declared it.
type artifact struct {
	Artifact
	text, origin string
	mustache     bool
}

// Exporter renders a declared target’s artifacts for every variant they apply to.
type Exporter struct {
	name, origin string
	artifacts    []artifact
	space        *color.RGBSpace
	log          *slog.Logger
}

// Gamut is the declared gamut, inherited through extends; nil means sRGB.
func (e Exporter) Gamut() *color.RGBSpace { return e.space }

// Origin is the file that declared the target.
func (e Exporter) Origin() string { return e.origin }

// Name is the target name.
func (e Exporter) Name() string { return e.name }

// Dir is a directory of target files and the name its files are reported under.
type Dir struct {
	Name string
	FS   fs.FS
}

// source is where a target was declared.
type source struct {
	fsys        fs.FS
	file, shown string
}

// Load reads every `*.yaml` target at the top of dir, resolves `extends` and returns one exporter per target, by name; a missing dir has none.
func Load(dir fs.FS, log *slog.Logger) ([]Exporter, error) {
	return LoadDirs(log, Dir{FS: dir})
}

// LoadDirs reads the targets of every dir as one set, so `extends` crosses dirs; a name declared twice is an error naming both files.
func LoadDirs(log *slog.Logger, dirs ...Dir) ([]Exporter, error) {
	if log == nil {
		log = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	defs, from := map[string]Target{}, map[string]source{}
	for _, d := range dirs {
		files, err := fs.Glob(d.FS, "*.yaml")
		if err != nil || len(files) == 0 {
			log.Debug("no declarative targets", "dir", d.Name, "err", err)
			continue
		}
		for _, f := range files {
			shown := path.Join(d.Name, f)
			t, err := parse(d.FS, f, shown)
			if err != nil {
				return nil, err
			}
			if prev, dup := from[t.Name]; dup {
				return nil, fmt.Errorf("target %s is declared in both %s and %s", t.Name, prev.shown, shown)
			}
			defs[t.Name], from[t.Name] = t, source{d.FS, f, shown}
			log.Debug("target declared", "target", t.Name, "file", shown, "extends", t.Extends, "artifacts", len(t.Artifacts))
		}
	}
	var out []Exporter
	for _, name := range slices.Sorted(maps.Keys(defs)) {
		arts, err := resolve(name, defs, from, nil)
		if err != nil {
			return nil, err
		}
		if len(arts) == 0 {
			return nil, fmt.Errorf("target %s (%s) has no artifacts", name, from[name].shown)
		}
		var space *color.RGBSpace
		for t := defs[name]; space == nil; t = defs[t.Extends] {
			if t.Gamut != "" {
				space = gamut.Lookup(t.Gamut)
			}
			if t.Extends == "" {
				break
			}
		}
		log.Debug("target gamut", "target", name, "gamut", space)
		out = append(out, Exporter{name: name, origin: from[name].shown, artifacts: arts, space: space, log: log})
	}
	return out, nil
}

// parse decodes one target file strictly and checks its fields.
func parse(dir fs.FS, file, shown string) (Target, error) {
	data, err := fs.ReadFile(dir, file)
	if err != nil {
		return Target{}, err
	}
	file = shown
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	var t Target
	if err := dec.Decode(&t); err != nil {
		return Target{}, fmt.Errorf("target file %s: %w", file, err)
	}
	switch {
	case t.Version != 1:
		return Target{}, fmt.Errorf("target file %s: version %d, expected 1", file, t.Version)
	case t.Name == "":
		return Target{}, fmt.Errorf("target file %s needs a name", file)
	}
	if t.Gamut != "" && gamut.Lookup(t.Gamut) == nil {
		return Target{}, fmt.Errorf("target file %s: gamut %q is not one of %s", file, t.Gamut, strings.Join(spaceNames(), ", "))
	}
	for i, a := range t.Artifacts {
		switch {
		case a.File == "" || a.Template == "":
			return Target{}, fmt.Errorf("target file %s: artifact %d needs file and template", file, i+1)
		case a.Kind != "" && a.Kind != palette.KindDark && a.Kind != palette.KindLight:
			return Target{}, fmt.Errorf("target file %s: artifact %s has kind %q, expected dark or light", file, a.File, a.Kind)
		}
	}
	return t, nil
}

// resolve is the target’s artifacts after its parents’: one with the same file replaces the inherited one in place.
func resolve(name string, defs map[string]Target, from map[string]source, chain []string) ([]artifact, error) {
	if slices.Contains(chain, name) {
		return nil, fmt.Errorf("targets extend in a cycle: %s", strings.Join(append(chain, name), " → "))
	}
	t, ok := defs[name]
	if !ok {
		return nil, fmt.Errorf("target %s extends %s, which no target file declares", chain[len(chain)-1], name)
	}
	var out []artifact
	if t.Extends != "" {
		var err error
		if out, err = resolve(t.Extends, defs, from, append(chain, name)); err != nil {
			return nil, err
		}
	}
	for _, a := range t.Artifacts {
		src := from[name]
		p := path.Join(path.Dir(src.file), a.Template)
		if !fs.ValidPath(p) {
			return nil, fmt.Errorf("target %s: template %q is outside the targets directory", name, a.Template)
		}
		text, err := fs.ReadFile(src.fsys, p)
		if err != nil {
			return nil, fmt.Errorf("target %s: %w", name, err)
		}
		origin := path.Join(path.Dir(src.shown), a.Template)
		own := artifact{a, string(text), origin, strings.HasSuffix(p, ".mustache")}
		if i := slices.IndexFunc(out, func(o artifact) bool { return o.File == a.File }); i >= 0 {
			out[i] = own
			continue
		}
		out = append(out, own)
	}
	return out, nil
}

// Export renders each artifact for each variant of its kind; two renders writing one file fail.
func (e Exporter) Export(t *palette.Theme) (map[string][]byte, error) {
	out, writer := map[string][]byte{}, map[string]string{}
	for _, v := range t.Variants {
		ctx, tag := context(t, v, e.log)
		for _, a := range e.artifacts {
			if a.Kind != "" && a.Kind != v.Kind {
				e.log.Debug("artifact skipped", "target", e.name, "file", a.File, "kind", a.Kind, "variant", v.Name, "variantKind", v.Kind)
				continue
			}
			file, err := render(a.origin+" file name", a.mustache, a.File, ctx, tag)
			if err != nil {
				return nil, fmt.Errorf("target %s: %w", e.name, err)
			}
			file = path.Clean(file)
			if !fs.ValidPath(file) || file == "." {
				return nil, format.UsageError{Err: fmt.Errorf("target %s: artifact %s renders file %q, not a relative path inside the output", e.name, a.File, file)}
			}
			if by, dup := writer[file]; dup {
				return nil, format.UsageError{Err: fmt.Errorf("target %s: variants %s and %s both write %s; put the variant in the file name", e.name, by, v.Name, file)}
			}
			body, err := render(a.origin, a.mustache, a.text, ctx, tag)
			if err != nil {
				return nil, fmt.Errorf("target %s: variant %s: %w", e.name, v.Name, err)
			}
			writer[file], out[file] = v.Name, []byte(body)
			e.log.Debug("artifact rendered", "target", e.name, "variant", v.Name, "file", file, "bytes", len(body))
		}
	}
	return out, nil
}

// context is what a template sees of one variant, and the `tag` function picking any tag through its fallback chain.
func context(t *palette.Theme, v *palette.Variant, log *slog.Logger) (map[string]any, func(string) (color.Color, error)) {
	colors := map[string]any{}
	for _, tag := range v.Tags() {
		c, err := v.Pick(tag)
		if err != nil {
			log.Debug("tag left out of colors", "variant", v.Name, "tag", tag, "err", err)
			continue
		}
		colors[tag] = template.Fields(c)
	}
	ctx := map[string]any{
		"name": t.Name, "slug": template.Slug(t.Name), "description": t.Description, "author": t.Author,
		"variant": v.Name, "variant_slug": template.Slug(v.Name), "kind": v.Kind, "colors": colors,
	}
	return ctx, v.Pick
}

// render is Mustache for a `.mustache` template, else Go text/template with `tag` added.
func render(origin string, mustache bool, text string, ctx map[string]any, tag func(string) (color.Color, error)) (string, error) {
	var (
		out string
		err error
	)
	if mustache {
		out, err = template.MustacheStrict(text, ctx)
	} else {
		out, err = template.Go(origin, text, ctx, gotemplate.FuncMap{"tag": tag})
	}
	if err != nil {
		return "", fmt.Errorf("%s: %w", origin, err)
	}
	return out, nil
}

// spaceNames lists the gamuts a target may declare, narrowest first.
func spaceNames() []string {
	out := make([]string, 0, len(gamut.Spaces))
	for _, s := range gamut.Spaces {
		out = append(out, s.Name)
	}
	return out
}
