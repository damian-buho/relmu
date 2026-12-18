// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package palette

import (
	"fmt"
	"strings"

	"kiota.ch/damian-buho/relmu/app/rules"
	"kiota.ch/damian-buho/relmu/color"
)

// spreadStep is the chroma the spreader adds per try; spreadRounds bounds its passes over every pair.
const (
	spreadStep   = 0.001
	spreadRounds = 4
)

// huePairs lists every two different generated hue names, plain and bright, in vocabulary order.
func (t *Theme) huePairs() [][2]string {
	var hues []string
	for _, pre := range []string{"", "bright-"} {
		for _, h := range t.vocab.Hues {
			if h.Generated() {
				hues = append(hues, pre+h.Name)
			}
		}
	}
	var out [][2]string
	for i, a := range hues {
		for _, b := range hues[i+1:] {
			if strings.TrimPrefix(a, "bright-") != strings.TrimPrefix(b, "bright-") {
				out = append(out, [2]string{a, b})
			}
		}
	}
	return out
}

// spreading lists the hues gates the solver may pass by raising chroma.
func (t *Theme) spreading() []*rules.Gate {
	var out []*rules.Gate
	for _, g := range t.hues {
		if g.Solve == rules.SolveChroma {
			out = append(out, g)
		}
	}
	return out
}

// failing counts the chroma-solvable hue gates a pair of colours misses.
func (t *Theme) failing(a, b color.Color) (int, error) {
	n := 0
	for _, g := range t.spreading() {
		ok, _, err := g.Eval(a, b, nil)
		if err != nil {
			return 0, err
		}
		if !ok {
			n++
		}
	}
	return n, nil
}

// spread raises the chroma of generated hues a hue gate finds too close, best effort; declared colours never move.
func (v *Variant) spread() error {
	if v.theme.faithful || len(v.theme.spreading()) == 0 {
		return nil
	}
	// Pick every pair side first: a pair fix moves lightness, and the spread must measure the moved colour.
	// A tag that does not resolve is left to the build’s own report.
	for _, p := range v.theme.Pairs {
		for _, tag := range []string{p.FG, p.BG} {
			if _, err := v.Pick(tag); err != nil {
				v.theme.log.Debug("pair side does not resolve before the spread", "variant", v.Name, "tag", tag, "error", err)
			}
		}
	}
	pairs := v.theme.huePairs()
	for round := range spreadRounds {
		moved := false
		for _, p := range pairs {
			ok, err := v.spreadPair(p)
			if err != nil {
				return err
			}
			moved = moved || ok
		}
		v.theme.log.Debug("hue spread round", "variant", v.Name, "round", round, "moved", moved)
		if !moved {
			return nil
		}
	}
	return nil
}

// spreadPair raises both generated members of a failing pair by the smallest chroma that clears the most gates.
func (v *Variant) spreadPair(p [2]string) (bool, error) {
	name := [2]string{v.served[p[0]], v.served[p[1]]}
	cur := [2]color.Color{v.pickedColor(p[0]), v.pickedColor(p[1])}
	base, err := v.theme.failing(cur[0], cur[1])
	if err != nil || base == 0 {
		return false, err
	}
	var own []int
	for i, n := range name {
		if n == p[i] && v.origin[n].Kind == SourceGenerated {
			own = append(own, i)
		}
	}
	if len(own) == 0 {
		v.theme.log.Debug("hue pair too close, both declared", "variant", v.Name, "a", p[0], "b", p[1])
		return false, nil
	}
	best, bestFail := cur, base
	for step := 1; ; step++ {
		next, grew := cur, false
		for _, i := range own {
			next[i] = v.theme.clip(color.OKLCH(cur[i].L, cur[i].C+spreadStep*float64(step), cur[i].H))
			grew = grew || next[i].C > cur[i].C+spreadStep*float64(step-1)+1e-9
		}
		if !grew {
			break
		}
		f, err := v.theme.failing(next[0], next[1])
		if err != nil {
			return false, err
		}
		if f < bestFail {
			best, bestFail = next, f
		}
		if f == 0 {
			break
		}
	}
	if bestFail == base {
		v.theme.log.Info("hue pair too close, chroma cannot part it", "variant", v.Name, "a", p[0], "b", p[1], "failing", base)
		return false, nil
	}
	for _, i := range own {
		c, err := v.fix(name[i], best[i], v.onSurfaces(v.strictest(v.tagsOf[name[i]])), nil)
		if err != nil {
			return false, err
		}
		var gates []string
		for _, g := range v.theme.spreading() {
			gates = append(gates, g.String())
		}
		n := Adjustment{Tag: name[i], From: cur[i], To: c, Tiers: []string{"distinct from " + p[1-i]}, Gates: gates}
		n.Note = fmt.Sprintf(" (chroma %.3f → %.3f)", cur[i].C, c.C)
		v.Adjustments = append(v.Adjustments, n)
		v.theme.log.Info("hue spread", "variant", v.Name, "tag", name[i], "from", cur[i].Hex(), "to", c.Hex(), "apart_from", p[1-i])
		v.setColor(name[i], c)
	}
	return true, nil
}

// pickedColor is the colour a tag answers now: its pick after any pair fix, else the served colour.
func (v *Variant) pickedColor(tag string) color.Color {
	if p, ok := v.picked[tag]; ok {
		return p.Color
	}
	if n, ok := v.served[tag]; ok {
		return v.colors[n]
	}
	return v.colors[tag]
}

// setColor changes a served colour and every picked tag that answers it, so no pick keeps the old one.
func (v *Variant) setColor(name string, c color.Color) {
	v.colors[name] = c
	for tag, n := range v.served {
		if n != name {
			continue
		}
		if p, ok := v.picked[tag]; ok {
			p.Color = c
			v.picked[tag] = p
		}
	}
}
