// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package preview writes a static HTML page: terminal colours, a code sample and the UI roles of every variant.
package preview

import (
	"fmt"
	"strings"

	"kiota.ch/damian-buho/relmu/format"
	"kiota.ch/damian-buho/relmu/palette"
)

var (
	ansi = []string{"ansi-black", "red", "green", "yellow", "blue", "magenta", "cyan", "ansi-white"}
	ui   = []string{"bg", "bg-panel", "bg-element", "bg-line", "bg-selection", "border", "fg", "fg-heading", "fg-muted", "fg-faint", "accent", "accent-strong", "error", "warning", "success", "info"}
	// escape matches Python’s html.escape with quote=True.
	escape = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#x27;").Replace
)

// lsStyle is a default dircolors style: sample, SGR, foreground tag, background tag; bold draws the bright slot.
type lsStyle struct{ sample, sgr, fg, bg string }

var ls = []lsStyle{
	{"src/", "01;34", "bright-blue", ""},
	{"run.sh", "01;32", "bright-green", ""},
	{"link -> target", "01;36", "bright-cyan", ""},
	{".steampath -> missing", "40;31;01", "bright-red", "ansi-black"},
	{"pipe|", "40;33", "yellow", "ansi-black"},
	{"/dev/sda", "40;33;01", "bright-yellow", "ansi-black"},
	{"setuid", "37;41", "ansi-white", "red"},
	{"tmp/ (sticky, o+w)", "30;42", "ansi-black", "green"},
	{"shared/ (o+w)", "34;42", "blue", "green"},
	{"sticky/", "37;44", "ansi-white", "blue"},
}

// code is the sample, one token list per line: syntax tag, text.
var code = [][][2]string{
	{{"decorator", "@dataclass"}},
	{{"keyword", "class "}, {"type", "Augment"}, {"punctuation", "("}, {"type", "Base"}, {"punctuation", "):"}},
	{{"comment", "    # Sarif Industries, Detroit 2027"}},
	{{"variable", "    "}, {"field", "serial"}, {"punctuation", ": "}, {"builtin", "int"}, {"operator", " = "}, {"number", "0x2027"}},
	{{"variable", "    "}, {"field", "model"}, {"punctuation", ": "}, {"builtin", "str"}, {"operator", " = "}, {"string", `"Icarus`}, {"escape", `\n`}, {"string", `"`}},
	{},
	{{"keyword", "    def "}, {"function", "activate"}, {"punctuation", "("}, {"keyword", "self"}, {"punctuation", ", "}, {"parameter", "energy"}, {"punctuation", ": "}, {"builtin", "float"}, {"punctuation", ") -> "}, {"builtin", "bool"}, {"punctuation", ":"}},
	{{"keyword", "        if "}, {"parameter", "energy"}, {"operator", " < "}, {"constant", "MIN_CHARGE"}, {"punctuation", ":"}},
	{{"keyword", "            return "}, {"constant", "False"}},
	{{"keyword", "        return "}, {"function", "jensen"}, {"punctuation", "("}, {"parameter", "energy"}, {"operator", "="}, {"parameter", "energy"}, {"punctuation", ")"}},
}

const head = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><title>%s preview</title>
<style>
body{margin:0;font:15px/1.5 system-ui,sans-serif} section{padding:1.5rem 2rem} h2{margin:0 0 1rem}
.grid{display:grid;grid-template-columns:2fr 1fr;gap:1rem} pre,.term{margin:0;padding:1rem;font:14px/1.5 monospace;border-radius:4px}
.ui{display:grid;grid-template-columns:repeat(8,1fr);gap:.5rem;margin-top:1rem;font-size:12px} .sw i{display:block;height:2rem;border:1px solid #8884;border-radius:3px}
</style></head><body>%s</body></html>
`

// Exporter is the HTML preview.
type Exporter struct{}

// Name is the format name.
func (Exporter) Name() string { return "preview" }

// Export renders preview.html with one section per variant.
func (Exporter) Export(t *palette.Theme) (map[string][]byte, error) {
	var body strings.Builder
	for _, v := range t.Variants {
		p := &format.Picker{V: v}
		section(&body, t.Name, p)
		if p.Err != nil {
			return nil, p.Err
		}
	}
	return map[string][]byte{"preview.html": fmt.Appendf(nil, head, t.Name, body.String())}, nil
}

func section(b *strings.Builder, theme string, p *format.Picker) {
	var term strings.Builder
	for _, n := range ansi {
		bright := "bright-" + n
		if rest, ok := strings.CutPrefix(n, "ansi-"); ok {
			bright = "ansi-bright-" + rest
		}
		fmt.Fprintf(&term, `<div><span style="color:%s">■ %s</span> <span style="color:%s">■ bright</span></div>`, p.Hex(n), n, p.Hex(bright))
	}
	term.WriteString("<br>")
	for _, s := range ls {
		bg := "transparent"
		if s.bg != "" {
			bg = p.Hex(s.bg)
		}
		fmt.Fprintf(&term, `<div><span style="color:%s;background:%s;font-weight:bold">%s</span> <small>%s</small></div>`, p.Hex(s.fg), bg, escape(s.sample), s.sgr)
	}
	lines := make([]string, len(code))
	for i, line := range code {
		var l strings.Builder
		for _, tok := range line {
			fmt.Fprintf(&l, `<span style="color:%s">%s</span>`, p.Hex(tok[0]), escape(tok[1]))
		}
		lines[i] = l.String()
	}
	var sw strings.Builder
	for _, tag := range ui {
		fmt.Fprintf(&sw, `<div class="sw"><i style="background:%s"></i>%s<br><code>%s</code></div>`, p.Hex(tag), tag, p.Hex(tag))
	}
	h := p.Hex
	fmt.Fprintf(b, `
<section style="background:%s;color:%s">
  <h2 style="color:%s">%s %s</h2>
  <div class="grid">
    <pre style="background:%s;border:1px solid %s"><span style="background:%s;display:block">%s</span>%s</pre>
    <div class="term" style="background:%s;border:1px solid %s">%s</div>
  </div>
  <div class="ui">%s</div>
  <p>Body text, <a style="color:%s">a link</a>, <span style="color:%s">muted</span>, <span style="background:%s">selection</span>, <span style="color:%s">error</span>, <span style="color:%s">warning</span>, <span style="color:%s">success</span>.</p>
</section>`,
		h("bg"), h("fg"), h("fg-heading"), theme, p.V.Name,
		h("bg-panel"), h("border"), h("bg-line"), lines[0], strings.Join(lines[1:], "\n"),
		h("bg"), h("border"), term.String(), sw.String(),
		h("link"), h("fg-muted"), h("bg-selection"), h("error"), h("warning"), h("success"))
}
