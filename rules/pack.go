// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package rules

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"

	"cel.dev/cel-go/cel"
	"go.yaml.in/yaml/v3"

	"kiota.ch/damian-buho/relmu/color"
)

// Gate levels and the scopes a gate applies to.
const (
	Hard = "hard"
	Soft = "soft"
	// AppliesTiered checks every tag that has a tier, on each surface and pair, with `floor` from the `floors` lookup.
	AppliesTiered = "tiered"
	// AppliesHues checks every pair of distinct generated hue names.
	AppliesHues = "hues"
	// AppliesStatus checks every two tags of each vocabulary status group.
	AppliesStatus = "status"
	// SolveChroma lets the solver raise generated hues’ chroma to pass a hues gate.
	SolveChroma = "chroma"
)

//go:embed packs/*.yaml
var builtin embed.FS

// Source cites where a pack’s numbers come from.
type Source struct {
	Citation   string `yaml:"citation" json:"citation"`
	URL        string `yaml:"url,omitempty" json:"url,omitempty"`
	Licence    string `yaml:"licence,omitempty" json:"licence,omitempty"`
	Population string `yaml:"population,omitempty" json:"population,omitempty"`
	Year       int    `yaml:"year,omitempty" json:"year,omitempty"`
	Note       string `yaml:"note,omitempty" json:"note,omitempty"`
}

// GateSpec is a gate as written: CEL `pass` (bool) and optional `margin` (double, 1 or more passes).
type GateSpec struct {
	Level   string `yaml:"level" json:"level"`
	Applies string `yaml:"applies" json:"applies"`
	Pass    string `yaml:"pass" json:"pass"`
	Margin  string `yaml:"margin,omitempty" json:"margin,omitempty"`
	Solve   string `yaml:"solve,omitempty" json:"solve,omitempty"`
	Doc     string `yaml:"doc,omitempty" json:"doc,omitempty"`
}

// Pack is a rule pack file, format v1.
type Pack struct {
	Version int                         `yaml:"version" json:"version"`
	Name    string                      `yaml:"name" json:"name"`
	Source  Source                      `yaml:"source" json:"source"`
	Metrics map[string]string           `yaml:"metrics,omitempty" json:"metrics,omitempty"`
	Gates   map[string]GateSpec         `yaml:"gates,omitempty" json:"gates,omitempty"`
	Lookups map[string][]map[string]any `yaml:"lookups,omitempty" json:"lookups,omitempty"`
}

// Gate is a compiled gate with the metrics of its pack.
type Gate struct {
	Pack, Name, Level, Applies string
	// Solve names what the solver may move to pass a hues gate (`chroma`), or is empty.
	Solve        string
	metrics      []metric
	pass, margin cel.Program
}

type metric struct {
	name string
	prg  cel.Program
}

// Set is every loaded pack, embedded ones overridden by name by user packs.
type Set struct {
	Packs map[string]*Pack
	// From names the file each pack was read from, `embedded:` prefixed for built-in ones.
	From  map[string]string
	gates []*Gate
}

// ParsePack reads one pack strictly: unknown keys and a version other than 1 are errors.
func ParsePack(data []byte, origin string) (*Pack, error) {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	var p Pack
	if err := dec.Decode(&p); err != nil {
		return nil, fmt.Errorf("rule pack %s: %w", origin, err)
	}
	if p.Version != 1 {
		return nil, fmt.Errorf("rule pack %s: version %d, expected 1", origin, p.Version)
	}
	if p.Name == "" || p.Source.Citation == "" {
		return nil, fmt.Errorf("rule pack %s: name and source.citation are required", origin)
	}
	return &p, nil
}

// Load reads the embedded packs, then every `*.yaml` in each dir (missing is fine), and compiles all gates; a name in two dirs is an error naming both.
func Load(dirs ...string) (*Set, error) {
	packs, from := map[string]*Pack{}, map[string]string{}
	read := func(fsys fs.FS, dir, origin string) error {
		names, err := fs.Glob(fsys, dir+"/*.yaml")
		if err != nil {
			return err
		}
		sort.Strings(names)
		for _, n := range names {
			data, err := fs.ReadFile(fsys, n)
			if err != nil {
				return err
			}
			p, err := ParsePack(data, origin+n)
			if err != nil {
				return err
			}
			if prev, dup := from[p.Name]; dup && !strings.HasPrefix(prev, "embedded:") {
				return fmt.Errorf("rule pack %s is declared in both %s and %s", p.Name, prev, origin+n)
			}
			packs[p.Name], from[p.Name] = p, origin+n
		}
		return nil
	}
	if err := read(builtin, "packs", "embedded:"); err != nil {
		return nil, err
	}
	for _, d := range dirs {
		if d == "" {
			continue
		}
		if _, err := os.Stat(d); err == nil {
			if err := read(os.DirFS(d), ".", filepath.Clean(d)+"/"); err != nil {
				return nil, err
			}
		} else if !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
	}
	s, err := Compile(packs)
	if err != nil {
		return nil, err
	}
	s.From = from
	return s, nil
}

// Compile type-checks every metric and gate; an error names the pack, the rule and the position.
func Compile(packs map[string]*Pack) (*Set, error) {
	s := &Set{Packs: packs}
	for _, pn := range sortedKeys(packs) {
		p := packs[pn]
		vars := []string{}
		for _, m := range sortedKeys(p.Metrics) {
			vars = append(vars, "m."+m)
		}
		vars = append(vars, floorVars(p)...)
		env, err := newEnv(vars)
		if err != nil {
			return nil, fmt.Errorf("rule pack %s: %w", pn, err)
		}
		var metrics []metric
		for _, mn := range sortedKeys(p.Metrics) {
			prg, err := program(env, p.Metrics[mn], cel.DoubleType)
			if err != nil {
				return nil, fmt.Errorf("rule pack %s, metric %s: %w", pn, mn, err)
			}
			metrics = append(metrics, metric{mn, prg})
		}
		for _, gn := range sortedKeys(p.Gates) {
			g := p.Gates[gn]
			if g.Level != Hard && g.Level != Soft {
				return nil, fmt.Errorf("rule pack %s, gate %s: level %q, expected hard or soft", pn, gn, g.Level)
			}
			if g.Applies != AppliesTiered && g.Applies != AppliesHues && g.Applies != AppliesStatus {
				return nil, fmt.Errorf("rule pack %s, gate %s: applies %q, expected tiered, hues or status", pn, gn, g.Applies)
			}
			if g.Solve != "" && (g.Solve != SolveChroma || g.Applies != AppliesHues) {
				return nil, fmt.Errorf("rule pack %s, gate %s: solve %q, expected chroma on a hues gate", pn, gn, g.Solve)
			}
			pass, err := program(env, g.Pass, cel.BoolType)
			if err != nil {
				return nil, fmt.Errorf("rule pack %s, gate %s, pass: %w", pn, gn, err)
			}
			cg := &Gate{Pack: pn, Name: gn, Level: g.Level, Applies: g.Applies, Solve: g.Solve, metrics: metrics, pass: pass}
			if g.Margin != "" {
				if cg.margin, err = program(env, g.Margin, cel.DoubleType); err != nil {
					return nil, fmt.Errorf("rule pack %s, gate %s, margin: %w", pn, gn, err)
				}
			}
			s.gates = append(s.gates, cg)
		}
	}
	return s, nil
}

// floorVars declares `floor.<column>` for every numeric column of the pack’s `floors` lookup.
func floorVars(p *Pack) []string {
	cols := map[string]bool{}
	for _, row := range p.Lookups["floors"] {
		for k, v := range row {
			if _, ok := number(v); ok {
				cols["floor."+k] = true
			}
		}
	}
	return sortedKeys(cols)
}

func program(env *cel.Env, src string, want *cel.Type) (cel.Program, error) {
	ast, iss := env.Compile(src)
	if iss.Err() != nil {
		return nil, iss.Err()
	}
	if !ast.OutputType().IsExactType(want) && !ast.OutputType().IsExactType(cel.DynType) {
		return nil, fmt.Errorf("%q gives %s, expected %s", src, ast.OutputType(), want)
	}
	return env.Program(ast, cel.CostLimit(CostLimit))
}

// Gates returns every compiled gate applying to scope, in pack then gate name order.
func (s *Set) Gates(applies string) []*Gate {
	var out []*Gate
	for _, g := range s.gates {
		if g.Applies == applies {
			out = append(out, g)
		}
	}
	return out
}

// Floors returns the `floors` lookup rows of every pack, by row name; later packs override earlier ones.
func (s *Set) Floors() map[string]map[string]float64 {
	out := map[string]map[string]float64{}
	for _, pn := range sortedKeys(s.Packs) {
		for _, row := range s.Packs[pn].Lookups["floors"] {
			name, _ := row["name"].(string)
			vals := map[string]float64{}
			for k, v := range row {
				if f, ok := number(v); ok {
					vals[k] = f
				}
			}
			out[name] = vals
		}
	}
	return out
}

// Strings returns the string column col of lookup name across packs, in row order.
func (s *Set) Strings(name, col string) []string {
	var out []string
	for _, pn := range sortedKeys(s.Packs) {
		for _, row := range s.Packs[pn].Lookups[name] {
			if v, ok := row[col].(string); ok {
				out = append(out, v)
			}
		}
	}
	return out
}

// Eval measures fg on bg, then evaluates the gate with the given floor row.
func (g *Gate) Eval(fg, bg color.Color, floor map[string]float64) (pass bool, margin float64, err error) {
	act := map[string]any{"fg": NewColour(fg), "bg": NewColour(bg)}
	for _, m := range g.metrics {
		v, _, err := m.prg.Eval(act)
		if err != nil {
			return false, 0, fmt.Errorf("rule pack %s, metric %s: %w", g.Pack, m.name, err)
		}
		act["m."+m.name] = v.Value()
	}
	return g.eval(act, floor)
}

// EvalMetrics evaluates the gate on given metric values, without measuring colours.
func (g *Gate) EvalMetrics(metrics, floor map[string]float64) (bool, float64, error) {
	act := map[string]any{}
	for k, v := range metrics {
		act["m."+k] = v
	}
	return g.eval(act, floor)
}

func (g *Gate) eval(act map[string]any, floor map[string]float64) (bool, float64, error) {
	for k, v := range floor {
		act["floor."+k] = v
	}
	pv, _, err := g.pass.Eval(act)
	if err != nil {
		return false, 0, fmt.Errorf("rule pack %s, gate %s, pass: %w", g.Pack, g.Name, err)
	}
	pass, _ := pv.Value().(bool)
	if g.margin == nil {
		if pass {
			return true, 1, nil
		}
		return false, 0, nil
	}
	mv, _, err := g.margin.Eval(act)
	if err != nil {
		return false, 0, fmt.Errorf("rule pack %s, gate %s, margin: %w", g.Pack, g.Name, err)
	}
	m, _ := mv.Value().(float64)
	return pass, m, nil
}

// Names lists the packs’ names, sorted.
func (s *Set) Names() []string { return sortedKeys(s.Packs) }

func number(v any) (float64, bool) {
	switch n := v.(type) {
	case int:
		return float64(n), true
	case float64:
		return n, true
	}
	return 0, false
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

// String names the gate as `pack/gate`.
func (g *Gate) String() string { return strings.Join([]string{g.Pack, g.Name}, "/") }
