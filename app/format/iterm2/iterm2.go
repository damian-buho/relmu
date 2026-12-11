// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package iterm2 reads iTerm2 colour presets (`.itermcolors`, an XML property list).
package iterm2

import (
	"bytes"
	_ "embed"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"strconv"

	"kiota.ch/damian-buho/relmu/app/format"
	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/color"
)

//go:embed table.json
var tableJSON []byte

// slots maps each preset key to the tag it serves, in claim order.
var slots = format.MustTable[struct{ Slots [][2]string }](tableJSON).Slots

// Importer reads an iTerm2 preset; keys suffixed “ (Dark)” and “ (Light)” make two variants.
type Importer struct {
	Log *slog.Logger
}

// Name is the format name.
func (Importer) Name() string { return "iterm2" }

// Extensions is the preset suffix.
func (Importer) Extensions() []string { return []string{".itermcolors"} }

// Import reads the preset into one variant, or a dark and a light one when it holds per-mode keys; presets carry no name, so it is empty.
func (im Importer) Import(data []byte) (*palette.Palette, error) {
	log := im.Log
	if log == nil {
		log = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	dict, err := parsePlist(data)
	if err != nil {
		return nil, fmt.Errorf("iterm2: %w", err)
	}
	var schemes []format.Scheme
	for _, mode := range []struct{ suffix, kind string }{{" (Dark)", palette.KindDark}, {" (Light)", palette.KindLight}} {
		if _, ok := dict["Background Color"+mode.suffix]; ok {
			s, err := scheme(dict, mode.suffix, mode.kind)
			if err != nil {
				return nil, err
			}
			schemes = append(schemes, s)
		}
	}
	if len(schemes) == 0 {
		s, err := scheme(dict, "", "")
		if err != nil {
			return nil, err
		}
		schemes = append(schemes, s)
	}
	log.Debug("iterm2 preset read", "keys", len(dict), "variants", len(schemes))
	p, err := format.NewPalette("", schemes...)
	if err != nil {
		return nil, fmt.Errorf("iterm2: %w", err)
	}
	return p, nil
}

// scheme reads every table key with the mode suffix.
func scheme(dict map[string]map[string]string, suffix, kind string) (format.Scheme, error) {
	s := format.Scheme{Kind: kind}
	for _, sl := range slots {
		comps, ok := dict[sl[0]+suffix]
		if !ok {
			continue
		}
		c, err := component(comps)
		if err != nil {
			return s, fmt.Errorf("iterm2: %s%s: %w", sl[0], suffix, err)
		}
		s.Slots = append(s.Slots, format.Slot{Name: sl[1], Color: c})
	}
	return s, nil
}

// component reads Red/Green/Blue Component reals in sRGB or Display P3; “Calibrated” and an absent space read as sRGB.
func component(comps map[string]string) (color.Color, error) {
	space := color.SRGBSpace
	switch name := comps["Color Space"]; name {
	case "", "sRGB", "Calibrated", "Device":
	case "P3":
		space = color.DisplayP3
	default:
		return color.Color{}, fmt.Errorf("colour space %q is not read yet, only sRGB and P3", name)
	}
	var rgb [3]float64
	for i, k := range []string{"Red Component", "Green Component", "Blue Component"} {
		f, err := strconv.ParseFloat(comps[k], 64)
		if err != nil || f < 0 || f > 1 {
			return color.Color{}, fmt.Errorf("%s is %q, not 0…1", k, comps[k])
		}
		rgb[i] = f
	}
	return color.FromRGB(space, rgb[0], rgb[1], rgb[2]), nil
}

// parsePlist reads the top dictionary of colour dictionaries: key → component name → value text.
func parsePlist(data []byte) (map[string]map[string]string, error) {
	dec := xml.NewDecoder(bytes.NewReader(data))
	out := map[string]map[string]string{}
	var depth int
	var key, inner string
	var text bytes.Buffer
	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			text.Reset()
			if t.Name.Local == "dict" {
				depth++
				if depth == 2 {
					out[key] = map[string]string{}
				}
			}
		case xml.CharData:
			text.Write(t)
		case xml.EndElement:
			v := string(bytes.TrimSpace(text.Bytes()))
			switch {
			case t.Name.Local == "dict":
				depth--
			case t.Name.Local == "key" && depth == 1:
				key = v
			case t.Name.Local == "key" && depth == 2:
				inner = v
			case depth == 2:
				out[key][inner] = v
			}
		}
	}
	if len(out) == 0 {
		return nil, errors.New("no colour dictionaries in the property list")
	}
	return out, nil
}
