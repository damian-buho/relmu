// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package swatch

import (
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"unicode/utf16"

	"kiota.ch/damian-buho/relmu/color"
)

// aco is Adobe Color Swatch: a version 1 section, then a version 2 one repeating it with names; big-endian.
var aco = syntax{name: "aco", ext: ".aco", write: writeACO, read: readACO}

// Colour spaces an ACO swatch may declare.
const (
	acoRGB = 0
	acoHSB = 1
	acoLab = 7
)

// writeACO writes every swatch as RGB at 8 bits scaled to 16 (×257), so a read-back is exact; ACO holds no title.
func writeACO(_ string, es []entry) ([]byte, error) {
	n := len(es)
	if n < 0 || n > math.MaxUint16 {
		return nil, fmt.Errorf("%d swatches, ACO holds at most %d", n, math.MaxUint16)
	}
	var b bytes.Buffer
	put := func(v ...any) {
		for _, x := range v {
			_ = binary.Write(&b, binary.BigEndian, x)
		}
	}
	for _, version := range []uint16{1, 2} {
		put(version, uint16(n))
		for _, e := range es {
			r, g, bl := e.c.RGB255()
			put(uint16(acoRGB), uint16(r)*257, uint16(g)*257, uint16(bl)*257, uint16(0))
			if version == 2 {
				name := utf16.Encode([]rune(e.name))
				size := len(name) + 1
				if size < 1 || size > math.MaxUint16 {
					return nil, fmt.Errorf("swatch name %.20q… is too long", e.name)
				}
				put(uint32(size), name, uint16(0))
			}
		}
	}
	return b.Bytes(), nil
}

func readACO(data []byte) (string, []entry, error) {
	r := bytes.NewReader(data)
	get := func(v any) error { return binary.Read(r, binary.BigEndian, v) }
	var es []entry
	for section := 0; r.Len() > 0; section++ {
		var version, count uint16
		if err := errors.Join(get(&version), get(&count)); err != nil {
			return "", nil, fmt.Errorf("section %d header: %w", section+1, err)
		}
		if version != 1 && version != 2 {
			return "", nil, fmt.Errorf("section %d: version %d is not 1 or 2", section+1, version)
		}
		var read []entry
		for i := range int(count) {
			var space uint16
			var w [4]uint16
			if err := errors.Join(get(&space), get(&w)); err != nil {
				return "", nil, fmt.Errorf("swatch %d: %w", i+1, err)
			}
			c, err := acoColor(space, w)
			if err != nil {
				return "", nil, fmt.Errorf("swatch %d: %w", i+1, err)
			}
			e := entry{c: c}
			if version == 2 {
				var n uint32
				if err := get(&n); err != nil || int64(n)*2 > int64(r.Len()) {
					return "", nil, fmt.Errorf("swatch %d: name length unreadable", i+1)
				}
				name := make([]uint16, n)
				if err := get(name); err != nil {
					return "", nil, fmt.Errorf("swatch %d: %w", i+1, err)
				}
				if n > 0 && name[n-1] == 0 {
					name = name[:n-1]
				}
				e.name = string(utf16.Decode(name))
			}
			read = append(read, e)
		}
		es = read
	}
	if len(es) == 0 {
		return "", nil, errors.New("no colours")
	}
	return "", es, nil
}

// acoColor reads one swatch’s four words in its colour space; CMYK and the others need a profile or a licensed book.
func acoColor(space uint16, w [4]uint16) (color.Color, error) {
	switch space {
	case acoRGB:
		return color.FromSRGB(float64(w[0])/65535, float64(w[1])/65535, float64(w[2])/65535), nil
	case acoHSB:
		return color.FromHSV(float64(w[0])/65535*360, float64(w[1])/65535, float64(w[2])/65535), nil
	case acoLab:
		return color.FromLab(float64(w[0])/100, signed(w[1])/100, signed(w[2])/100), nil
	}
	return color.Color{}, fmt.Errorf("colour space %d is not read (RGB, HSB and Lab are)", space)
}

// signed reads a word as two’s complement, as ACO stores Lab’s a and b.
func signed(w uint16) float64 { return float64(w) - 65536*float64(w>>15) }
