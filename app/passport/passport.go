// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package passport assembles everything relmu knows about one colour: notations, gamuts, physics, perception and names.
package passport

import (
	"strconv"

	"kiota.ch/damian-buho/relmu/app/palette/vocabulary"
	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/contrast"
	"kiota.ch/damian-buho/relmu/gamut"
	"kiota.ch/damian-buho/relmu/names"
	"kiota.ch/damian-buho/relmu/spectral"
)

// Options holds what a passport is measured against; nil Vocabulary leaves hue name and wheel step empty.
type Options struct {
	Sets       []*names.Set
	Vocabulary *vocabulary.Vocabulary
}

// Passport is one colour described.
type Passport struct {
	Color      string     `json:"color"`
	Hex        string     `json:"hex"`
	Notations  []Notation `json:"notations"`
	Gamut      Gamut      `json:"gamut"`
	Physical   Physical   `json:"physical"`
	Perception Perception `json:"perception"`
	Names      Names      `json:"names"`
}

// Notation is the colour in one model.
type Notation struct {
	Model  string `json:"model"`
	Family string `json:"family"`
	Value  string `json:"value"`
	// Mapped says the model, defined on sRGB, shows the colour mapped into sRGB (CSS Color 4).
	Mapped bool `json:"mapped,omitempty"`
}

// Gamut is the narrowest checked space holding the colour and its fit in each.
type Gamut struct {
	Smallest string `json:"smallest,omitempty"`
	Spaces   []Fit  `json:"spaces"`
}

// Fit is the colour against one RGB space: inside, or what CSS gamut mapping makes of it and how far it moves.
type Fit struct {
	Space  string  `json:"space"`
	Inside bool    `json:"inside"`
	Mapped string  `json:"mapped,omitempty"`
	Hex    string  `json:"hex,omitempty"`
	DeltaE float64 `json:"deltaE,omitempty"`
}

// Physical is what the colour is as light: real or not, inside Pointer’s surface gamut, its wavelength and temperature.
type Physical struct {
	Real       bool         `json:"real"`
	Pointer    bool         `json:"pointer"`
	Wavelength *Wavelength  `json:"wavelength,omitempty"`
	CCT        *Temperature `json:"cct,omitempty"`
}

// Wavelength is the dominant wavelength, or the complementary one for purples, with its photon units and purity.
type Wavelength struct {
	NM            float64 `json:"nm"`
	Complementary bool    `json:"complementary"`
	Purity        float64 `json:"purity"`
	THz           float64 `json:"thz"`
	EV            float64 `json:"ev"`
}

// Temperature is the correlated colour temperature and the distance from the Planckian locus.
type Temperature struct {
	Kelvin float64 `json:"kelvin"`
	Duv    float64 `json:"duv"`
}

// Perception is measured on the colour as an sRGB screen shows it (CSS gamut mapped).
type Perception struct {
	Shown     string            `json:"shown"`
	Luminance float64           `json:"luminance"`
	OnBlack   Measure           `json:"onBlack"`
	OnWhite   Measure           `json:"onWhite"`
	Vision    map[string]string `json:"vision"`
}

// Measure is the contrast of the colour on a background.
type Measure struct {
	WCAG float64 `json:"wcag"`
	APCA float64 `json:"apca"`
}

// Names is the colour’s hue name, wheel step and nearest entry in each named set.
type Names struct {
	Hue     string  `json:"hue,omitempty"`
	Wheel   string  `json:"wheel,omitempty"`
	Nearest []Match `json:"nearest"`
}

// Match is the nearest entry of one set.
type Match struct {
	Set      string  `json:"set"`
	Name     string  `json:"name"`
	Hex      string  `json:"hex"`
	DeltaE00 float64 `json:"deltaE00"`
}

// For describes c.
func For(c color.Color, opt Options) Passport {
	shown := gamut.MapCSS(c)
	p := Passport{Color: c.String(), Hex: shown.Hex()}
	for _, m := range color.Models {
		v, mapped := gamut.ForModel(m, c)
		p.Notations = append(p.Notations, Notation{Model: m.Name, Family: string(m.Family), Value: m.String(v), Mapped: mapped})
	}
	if s := gamut.Smallest(c); s != nil {
		p.Gamut.Smallest = s.Name
	}
	for _, s := range gamut.Spaces {
		f := Fit{Space: s.Name, Inside: gamut.In(c, s, gamut.Eps)}
		if !f.Inside {
			m := gamut.MapInto(c, s)
			f.Mapped, f.Hex, f.DeltaE = m.String(), m.Hex(), round(gamut.DeltaEOK(c, m), 4)
		}
		p.Gamut.Spaces = append(p.Gamut.Spaces, f)
	}
	p.Physical = Physical{Real: spectral.IsReal(c), Pointer: spectral.InPointer(c)}
	if d, ok := spectral.Dominant(c); ok {
		nm := round(d.NM, 1)
		p.Physical.Wavelength = &Wavelength{
			NM: nm, Complementary: d.Complementary, Purity: round(d.Purity, 4),
			THz: round(spectral.Frequency(nm)/1e12, 2), EV: round(spectral.PhotonEnergy(nm), 3),
		}
	}
	if k, duv, ok := spectral.WhiteCCT(c); ok {
		p.Physical.CCT = &Temperature{Kelvin: round(k, 0), Duv: round(duv, 4)}
	}
	black, white := color.OKLCH(0, 0, 0), color.OKLCH(1, 0, 0)
	p.Perception = Perception{
		Shown: shown.Hex(), Luminance: round(contrast.Luminance(shown), 4),
		OnBlack: measure(shown, black), OnWhite: measure(shown, white), Vision: map[string]string{},
	}
	for _, d := range contrast.Deficiencies {
		seen, _ := contrast.Simulate(shown, d, 1)
		p.Perception.Vision[d] = seen.Hex()
	}
	if opt.Vocabulary != nil {
		p.Names.Hue, p.Names.Wheel = opt.Vocabulary.HueName(c), opt.Vocabulary.WheelStep(c)
	}
	p.Names.Nearest = []Match{}
	for _, s := range opt.Sets {
		m := s.Nearest(c)
		p.Names.Nearest = append(p.Names.Nearest, Match{Set: s.ID, Name: m.Name, Hex: m.Color.Hex(), DeltaE00: round(m.DeltaE, 2)})
	}
	return p
}

func measure(fg, bg color.Color) Measure {
	return Measure{WCAG: round(contrast.WCAG(fg, bg), 2), APCA: round(contrast.APCA(fg, bg), 1)}
}

func round(x float64, prec int) float64 {
	v, _ := strconv.ParseFloat(strconv.FormatFloat(x, 'f', prec, 64), 64)
	return v
}
