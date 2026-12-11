// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package swatch

import (
	"bytes"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"kiota.ch/damian-buho/relmu/color"
)

// gpl is the GIMP palette, also Inkscape’s: a header, then `R G B<TAB>name` per line, 8-bit sRGB.
var gpl = syntax{name: "gpl", ext: ".gpl", write: writeGPL, read: readGPL}

func writeGPL(title string, es []entry) ([]byte, error) {
	var b bytes.Buffer
	fmt.Fprintf(&b, "GIMP Palette\nName: %s\nColumns: 0\n#\n", title)
	for _, e := range es {
		r, g, bl := e.c.RGB255()
		fmt.Fprintf(&b, "%3d %3d %3d\t%s\n", r, g, bl, e.name)
	}
	return b.Bytes(), nil
}

func readGPL(data []byte) (string, []entry, error) {
	lines := strings.Split(strings.ReplaceAll(strings.TrimPrefix(string(data), "\ufeff"), "\r\n", "\n"), "\n")
	if strings.TrimSpace(lines[0]) != "GIMP Palette" {
		return "", nil, errors.New(`line 1 is not "GIMP Palette"`)
	}
	var title string
	var es []entry
	for i, line := range lines[1:] {
		t := strings.TrimSpace(line)
		switch {
		case t == "" || strings.HasPrefix(t, "#"):
			continue
		case strings.HasPrefix(t, "Name:"):
			title = strings.TrimSpace(strings.TrimPrefix(t, "Name:"))
			continue
		case strings.HasPrefix(t, "Columns:"):
			continue
		}
		fields := strings.Fields(t)
		if len(fields) < 3 {
			return "", nil, fmt.Errorf("line %d: %q is not R G B [name]", i+2, t)
		}
		var rgb [3]float64
		for k, f := range fields[:3] {
			n, err := strconv.Atoi(f)
			if err != nil || n < 0 || n > 255 {
				return "", nil, fmt.Errorf("line %d: channel %q is not 0…255", i+2, f)
			}
			rgb[k] = float64(n) / 255
		}
		es = append(es, entry{strings.Join(fields[3:], " "), color.FromSRGB(rgb[0], rgb[1], rgb[2])})
	}
	if len(es) == 0 {
		return "", nil, errors.New("no colours")
	}
	return title, es, nil
}
