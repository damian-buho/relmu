// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package preview writes a static HTML page: terminal colours, a code sample and the UI roles of every variant.
package preview

import (
	_ "embed"
	"fmt"
	"strings"

	"kiota.ch/damian-buho/relmu/app/format"
	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/contrast"
)

//go:embed table.json
var tableJSON []byte

// table holds the terminal slots, UI tags, default ls styles (sample, SGR, fg, bg) and the code sample (tag, text per token).
var table = format.MustTable[struct {
	ANSI []string
	UI   []string
	LS   [][4]string
	Code [][][2]string
}](tableJSON)

// escape matches Python’s html.escape with quote=True.
var escape = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#x27;").Replace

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

// SimulatedMarker opens the sections palette-lab’s preview never had: each variant under each colour-vision simulation.
const SimulatedMarker = "\n<!-- colour-vision simulations -->"

// WithoutSimulations cuts the simulated sections out of a rendered preview.html, leaving palette-lab’s page.
func WithoutSimulations(html []byte) []byte {
	s := string(html)
	start, end := strings.Index(s, SimulatedMarker), strings.LastIndex(s, "</body>")
	if start < 0 || end < start {
		return html
	}
	return []byte(s[:start] + s[end:])
}

// Export renders preview.html with one section per variant, then each variant as protan, deutan and tritan see it.
func (Exporter) Export(t *palette.Theme) (map[string][]byte, error) {
	var body strings.Builder
	pickers := make([]*format.Picker, 0, len(t.Variants)*(1+len(contrast.Deficiencies)))
	for _, v := range t.Variants {
		p := &format.Picker{V: v}
		section(&body, t.Name+" "+v.Name, p)
		pickers = append(pickers, p)
	}
	body.WriteString(SimulatedMarker)
	for _, v := range t.Variants {
		for _, d := range contrast.Deficiencies {
			p := &format.Picker{V: v, See: func(c color.Color) color.Color {
				seen, _ := contrast.Simulate(c, d, 1)
				return seen
			}}
			section(&body, fmt.Sprintf("%s %s, simulated %s (Machado 2009)", t.Name, v.Name, d), p)
			pickers = append(pickers, p)
		}
	}
	for _, p := range pickers {
		if p.Err != nil {
			return nil, p.Err
		}
	}
	return map[string][]byte{"preview.html": fmt.Appendf(nil, head, t.Name, body.String())}, nil
}

func section(b *strings.Builder, title string, p *format.Picker) {
	var term strings.Builder
	for _, n := range table.ANSI {
		bright := "bright-" + n
		if rest, ok := strings.CutPrefix(n, "ansi-"); ok {
			bright = "ansi-bright-" + rest
		}
		fmt.Fprintf(&term, `<div><span style="color:%s">■ %s</span> <span style="color:%s">■ bright</span></div>`, p.Hex(n), n, p.Hex(bright))
	}
	term.WriteString("<br>")
	for _, s := range table.LS {
		bg := "transparent"
		if s[3] != "" {
			bg = p.Hex(s[3])
		}
		fmt.Fprintf(&term, `<div><span style="color:%s;background:%s;font-weight:bold">%s</span> <small>%s</small></div>`, p.Hex(s[2]), bg, escape(s[0]), s[1])
	}
	lines := make([]string, len(table.Code))
	for i, line := range table.Code {
		var l strings.Builder
		for _, tok := range line {
			fmt.Fprintf(&l, `<span style="color:%s">%s</span>`, p.Hex(tok[0]), escape(tok[1]))
		}
		lines[i] = l.String()
	}
	var sw strings.Builder
	for _, tag := range table.UI {
		fmt.Fprintf(&sw, `<div class="sw"><i style="background:%s"></i>%s<br><code>%s</code></div>`, p.Hex(tag), tag, p.Hex(tag))
	}
	h := p.Hex
	fmt.Fprintf(b, `
<section style="background:%s;color:%s">
  <h2 style="color:%s">%s</h2>
  <div class="grid">
    <pre style="background:%s;border:1px solid %s"><span style="background:%s;display:block">%s</span>%s</pre>
    <div class="term" style="background:%s;border:1px solid %s">%s</div>
  </div>
  <div class="ui">%s</div>
  <p>Body text, <a style="color:%s">a link</a>, <span style="color:%s">muted</span>, <span style="background:%s">selection</span>, <span style="color:%s">error</span>, <span style="color:%s">warning</span>, <span style="color:%s">success</span>.</p>
</section>`,
		h("bg"), h("fg"), h("fg-heading"), escape(title),
		h("bg-panel"), h("border"), h("bg-line"), lines[0], strings.Join(lines[1:], "\n"),
		h("bg"), h("border"), term.String(), sw.String(),
		h("link"), h("fg-muted"), h("bg-selection"), h("error"), h("warning"), h("success"))
}
