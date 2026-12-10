// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package template renders Mustache and Go text/template files over colours, both through one table of colour filters.
package template

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	gotemplate "text/template"
	"unicode"
	"unicode/utf8"

	"github.com/cbroglie/mustache"
	"golang.org/x/text/unicode/norm"

	"kiota.ch/damian-buho/relmu/color"
)

// Filters maps each filter name to its function; parameters come first, the colour last, so a pipe ends in it.
var Filters = map[string]any{
	"hex":         func(c color.Color) string { return c.Hex() },
	"hex_no_hash": func(c color.Color) string { return strings.TrimPrefix(c.Hex(), "#") },
	"hex_upper":   func(c color.Color) string { return strings.ToUpper(c.Hex()) },
	"rgb": func(c color.Color) string {
		r, g, b := c.RGB255()
		return fmt.Sprintf("rgb(%d, %d, %d)", r, g, b)
	},
	"rgba": func(alpha float64, c color.Color) (string, error) {
		if err := unit("rgba", alpha); err != nil {
			return "", err
		}
		r, g, b := c.RGB255()
		return fmt.Sprintf("rgba(%d, %d, %d, %s)", r, g, b, strconv.FormatFloat(alpha, 'f', -1, 64)), nil
	},
	"rgb_csv": func(c color.Color) string {
		r, g, b := c.RGB255()
		return fmt.Sprintf("%d,%d,%d", r, g, b)
	},
	"rgb_float": func(c color.Color) string {
		r, g, b := c.RGB255()
		return Dec(r) + " " + Dec(g) + " " + Dec(b)
	},
	"oklch":   func(c color.Color) string { return c.String() },
	"ansi256": ANSI256,
	"alpha": func(alpha float64, c color.Color) (color.Color, error) {
		if err := unit("alpha", alpha); err != nil {
			return c, err
		}
		return c.WithAlpha(alpha), nil
	},
	"lighten": func(p float64, c color.Color) (color.Color, error) { return shiftL("lighten", p, c) },
	"darken":  func(p float64, c color.Color) (color.Color, error) { return shiftL("darken", -p, c) },
}

// unit rejects a parameter outside 0…1.
func unit(name string, x float64) error {
	if !(x >= 0 && x <= 1) {
		return fmt.Errorf("%s: %s is outside 0…1", name, strconv.FormatFloat(x, 'g', -1, 64))
	}
	return nil
}

// shiftL moves OKLCH lightness by d, clamped to 0…1; |d| above 1 is an error.
func shiftL(name string, d float64, c color.Color) (color.Color, error) {
	if err := unit(name, math.Abs(d)); err != nil {
		return c, err
	}
	out := c
	out.L = min(1, max(0, c.L+d))
	return out, nil
}

// Slug is the Tinted Theming slugify of a name: ASCII by NFD minus combining marks, lowercase, spaces to dashes,
// then only letters, digits and dashes.
func Slug(name string) string {
	var b strings.Builder
	for _, r := range norm.NFD.String(name) {
		switch {
		case r == ' ':
			b.WriteByte('-')
		case r < unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-'):
			b.WriteRune(unicode.ToLower(r))
		}
	}
	return b.String()
}

// Dec is an 8-bit channel as a 0…1 fraction with 8 decimals, the Tinted Theming `dec` form.
func Dec(v uint8) string { return strconv.FormatFloat(float64(v)/255, 'f', 8, 64) }

// ANSI256 is the xterm colour 16…255 nearest to c in OKLab; 0…15 are left out, terminals theme them.
func ANSI256(c color.Color) int { return color.ANSI256(c) }

// Fields is every parameterless filter applied to c, keyed by filter name, for Mustache’s `{{tag.hex}}`.
func Fields(c color.Color) map[string]any {
	out := map[string]any{}
	for name, f := range Filters {
		switch f := f.(type) {
		case func(color.Color) string:
			out[name] = f(c)
		case func(color.Color) int:
			out[name] = f(c)
		}
	}
	return out
}

// Names lists the filter names, sorted.
func Names() []string {
	out := make([]string, 0, len(Filters))
	for n := range Filters {
		out = append(out, n)
	}
	slices.Sort(out)
	return out
}

// noPartials answers every partial with an error, so a template never reads a file.
type noPartials struct{}

func (noPartials) Get(name string) (string, error) {
	return "", fmt.Errorf("partial %q: templates cannot include files", name)
}

// Mustache renders a Mustache template over ctx; a missing variable is empty, values are HTML-escaped as the spec says.
func Mustache(text string, ctx any) (string, error) {
	t, err := mustache.ParseStringPartials(text, noPartials{})
	if err != nil {
		return "", fmt.Errorf("mustache: %w", err)
	}
	return render(t, ctx)
}

// MustacheStrict is Mustache where a variable must resolve: every one outside a section, and inside one each whose first name is a key of ctx.
func MustacheStrict(text string, ctx map[string]any) (string, error) {
	t, err := mustache.ParseStringPartials(text, noPartials{})
	if err != nil {
		return "", fmt.Errorf("mustache: %w", err)
	}
	if err := resolves(t.Tags(), ctx, false); err != nil {
		return "", fmt.Errorf("mustache: %w", err)
	}
	return render(t, ctx)
}

// resolves checks the variables of tags against ctx; inside a section, which pushes a context, names whose first part ctx lacks pass.
func resolves(tags []mustache.Tag, ctx map[string]any, inSection bool) error {
	for _, tag := range tags {
		switch tag.Type() {
		case mustache.Variable:
			name := tag.Name()
			first, _, _ := strings.Cut(name, ".")
			if _, root := ctx[first]; name == "." || (inSection && !root) {
				continue
			}
			if !lookup(ctx, name) {
				return fmt.Errorf("missing variable %q", name)
			}
		case mustache.Section, mustache.InvertedSection:
			if err := resolves(tag.Tags(), ctx, inSection || tag.Type() == mustache.Section); err != nil {
				return err
			}
		}
	}
	return nil
}

// lookup reports whether a dotted name walks nested maps of ctx to a value.
func lookup(ctx map[string]any, name string) bool {
	var cur any = ctx
	for part := range strings.SplitSeq(name, ".") {
		m, ok := cur.(map[string]any)
		if !ok {
			return false
		}
		if cur, ok = m[part]; !ok {
			return false
		}
	}
	return true
}

// render executes a parsed template.
func render(t *mustache.Template, ctx any) (string, error) {
	out, err := t.Render(ctx)
	if err != nil {
		return "", fmt.Errorf("mustache: %w", err)
	}
	return out, nil
}

// Title upper-cases the first letter of every space-separated word: `Deus dark` reads `Deus Dark`.
func Title(s string) string {
	words := strings.Split(s, " ")
	for i, w := range words {
		if r, size := utf8.DecodeRuneInString(w); size > 0 {
			words[i] = string(unicode.ToUpper(r)) + w[size:]
		}
	}
	return strings.Join(words, " ")
}

// Go renders a text/template over data with every filter, `title` and each extra as a function; a missing key is an error.
func Go(name, text string, data any, extra ...gotemplate.FuncMap) (string, error) {
	t := gotemplate.New(name).Option("missingkey=error").Funcs(Filters).Funcs(gotemplate.FuncMap{"title": Title})
	for _, f := range extra {
		t = t.Funcs(f)
	}
	t, err := t.Parse(text)
	if err != nil {
		return "", err
	}
	var b strings.Builder
	err = t.Execute(&b, data)
	return b.String(), err
}
