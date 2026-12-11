// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"bytes"
	"fmt"
	"os/exec"
	"strings"


	"kiota.ch/damian-buho/relmu/color"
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

// paged renders into a buffer at the terminal’s width, then pages it.
func (a *app) paged(render func()) error {
	width, fwd := a.columns(), a.stdout.Forward
	var buf bytes.Buffer
	a.width, a.stdout.Forward = width, &buf
	render()
	a.width, a.stdout.Forward = 0, fwd
	return a.page(buf.String())
}

// hexSwatch is the swatch of a hex colour, empty when it does not parse.
func (a *app) hexSwatch(hex string) string {
	c, err := color.Parse(hex)
	if err != nil {
		return ""
	}
	return a.swatch(c)
}
