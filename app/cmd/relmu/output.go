// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"fmt"
	"os/exec"
	"strings"

	"charm.land/lipgloss/v2"

	"kiota.ch/damian-buho/relmu/app/internal/i18n"
	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/contrast"
)

// defaultPager pages only past one screen and keeps colour.
const defaultPager = "less -FIRX"

// page prints text through $PAGER when stdin and stdout are terminals, else straight to stdout.
func (a *app) page(text string) error {
	if a.tsv() || !isTTY(a.stdin) || !isTTY(a.stdout.Forward) {
		_, err := fmt.Fprint(a.stdout, text)
		return err
	}
	pager := a.getenv("PAGER")
	if pager == "" {
		pager = defaultPager
	}
	argv := strings.Fields(pager)
	cmd := exec.Command(argv[0], argv[1:]...) // #nosec G204 -- the user’s own $PAGER
	cmd.Stdin, cmd.Stdout, cmd.Stderr = strings.NewReader(text), a.stdout, a.stderr.Forward
	err := cmd.Run()
	a.log.Debug("paged", "pager", pager, "bytes", len(text), "error", err)
	if err != nil {
		_, err = fmt.Fprint(a.stdout, text)
	}
	return err
}

// buildSummary prints one line per variant, then every tag and hard pair below its tier.
func (a *app) buildSummary(r *palette.Report, input string) {
	var variants, below [][]string
	for _, v := range r.Variants {
		n := 0
		for _, t := range v.Tags {
			if t.Pass != nil && !*t.Pass {
				n++
				below = append(below, []string{v.Name, t.Tag, a.hexSwatch(t.Hex) + t.Hex, i18n.Tf("WCAG %.2f, APCA Lc %.0f", t.WCAG, t.APCA), i18n.Tf("needs %s", t.Tier)})
			}
		}
		for _, p := range v.TextOnBackground {
			if p.Hard && !p.Pass {
				n++
				below = append(below, []string{v.Name, i18n.Tf("%s on %s", p.FG, p.BG), "", i18n.Tf("WCAG %.2f, APCA Lc %.0f", p.WCAG, p.APCA), i18n.Tf("needs %s", p.Tier)})
			}
		}
		for _, p := range v.StatusColors {
			if p.Hard && !p.Pass {
				n++
				worst := contrast.Deficiencies[0]
				for _, d := range contrast.Deficiencies {
					if p.Seen[d].DeltaE < p.Seen[worst].DeltaE {
						worst = d
					}
				}
				below = append(below, []string{v.Name, p.A + " / " + p.B, "", i18n.Tf("as %s sees it: ΔE %.3f, ΔE00 %.1f", worst, p.Seen[worst].DeltaE, p.Seen[worst].DeltaE00), i18n.T("needs to stay apart")})
			}
		}
		status := i18n.T("all pass")
		if n > 0 {
			status = i18n.Tf("%d below tier", n)
		}
		a.log.Debug("variant summary", "variant", v.Name, "below", n)
		variants = append(variants, []string{v.Name, i18n.Tf("%d tags, %d pairs, %d nudges", len(v.Tags), len(v.TextOnBackground), len(v.Adjustments)), status})
	}
	if a.tsv() {
		for _, row := range variants {
			fmt.Fprintln(a.stdout, strings.Join(append([]string{"variant"}, row...), "\t"))
		}
		for _, row := range below {
			fmt.Fprintln(a.stdout, strings.Join(append([]string{"below"}, row...), "\t"))
		}
		return
	}
	fmt.Fprintln(a.stdout, styleHeading.Render(i18n.Tf("%s palette", r.Name)))
	a.table(variants, func(row, col int) lipgloss.Style {
		switch {
		case col != 2:
			return labelled(row, col)
		case variants[row][2] == i18n.T("all pass"):
			return stylePass
		}
		return styleFail
	})
	if len(below) > 0 {
		fmt.Fprintln(a.stdout, styleHeading.Render(i18n.T("Below tier:")))
		a.table(below, labelled)
	}
	fmt.Fprintln(a.stderr, styleDim.Render(i18n.Tf("Run relmu build %s --all for the full report.", input)))
}

// hexSwatch is the swatch of a hex colour, empty when it does not parse.
func (a *app) hexSwatch(hex string) string {
	c, err := color.Parse(hex)
	if err != nil {
		return ""
	}
	return a.swatch(c)
}
