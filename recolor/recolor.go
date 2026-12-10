// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package recolor maps images onto a palette and renders the mapping as a Hald CLUT.
package recolor

import (
	"errors"
	"fmt"
	"image"
	stdcolor "image/color"
	"math"

	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/gamut"
)

// Methods a Mapper takes.
const (
	Gaussian = "gaussian"
	Nearest  = "nearest"
)

// DefaultSigma is the OKLab distance at which a palette colour’s Gaussian weight falls to 1/e.
const DefaultSigma = 0.08

// Mapper sends any colour to the palette: a Gaussian-weighted OKLab mean of its colours, or the nearest one.
type Mapper struct {
	Method string
	// Sigma is the Gaussian width in OKLab distance; zero means DefaultSigma.
	Sigma float64
	// KeepLightness keeps each input colour’s OKLab lightness and maps only its a and b.
	KeepLightness bool
	labs          [][3]float64
}

// New prepares a mapper over the palette colours; it needs at least one colour and a known method.
func New(colors []color.Color, method string, sigma float64, keepLightness bool) (*Mapper, error) {
	if len(colors) == 0 {
		return nil, errors.New("the palette has no colours")
	}
	if method != Gaussian && method != Nearest {
		return nil, fmt.Errorf("method %q is not %s or %s", method, Gaussian, Nearest)
	}
	if sigma < 0 || math.IsNaN(sigma) {
		return nil, fmt.Errorf("sigma %v is not a positive OKLab distance", sigma)
	}
	if sigma == 0 {
		sigma = DefaultSigma
	}
	m := &Mapper{Method: method, Sigma: sigma, KeepLightness: keepLightness}
	for _, c := range colors {
		l, a, b := c.OKLab()
		m.labs = append(m.labs, [3]float64{l, a, b})
	}
	return m, nil
}

// Map is the palette colour for c, clipped into sRGB.
func (m *Mapper) Map(c color.Color) color.Color {
	l, a, b := c.OKLab()
	var out [3]float64
	if m.Method == Nearest {
		best := math.Inf(1)
		for _, p := range m.labs {
			if d := dist2(p, l, a, b); d < best {
				best, out = d, p
			}
		}
	} else {
		var sum float64
		near, nearD := m.labs[0], math.Inf(1)
		for _, p := range m.labs {
			d := dist2(p, l, a, b)
			if d < nearD {
				near, nearD = p, d
			}
			w := math.Exp(-d / (m.Sigma * m.Sigma))
			sum += w
			for i := range out {
				out[i] += w * p[i]
			}
		}
		if sum == 0 {
			out = near
		} else {
			for i := range out {
				out[i] /= sum
			}
		}
	}
	if m.KeepLightness {
		out[0] = l
	}
	return gamut.ClipChroma(color.FromOKLab(out[0], out[1], out[2]))
}

func dist2(p [3]float64, l, a, b float64) float64 {
	return (p[0]-l)*(p[0]-l) + (p[1]-a)*(p[1]-a) + (p[2]-b)*(p[2]-b)
}

// Image recolours every pixel of img, keeping its alpha; each distinct opaque colour is mapped once.
func (m *Mapper) Image(img image.Image) *image.NRGBA {
	b := img.Bounds()
	out := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	cache := map[[3]uint8][3]uint8{}
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			px := stdcolor.NRGBAModel.Convert(img.At(x, y)).(stdcolor.NRGBA)
			key := [3]uint8{px.R, px.G, px.B}
			rgb, ok := cache[key]
			if !ok {
				r, g, bb := m.Map(rgb255(px.R, px.G, px.B)).RGB255()
				rgb = [3]uint8{r, g, bb}
				cache[key] = rgb
			}
			out.SetNRGBA(x-b.Min.X, y-b.Min.Y, stdcolor.NRGBA{R: rgb[0], G: rgb[1], B: rgb[2], A: px.A})
		}
	}
	return out
}

// Hald levels a CLUT takes: level n holds n² steps per channel in an n³×n³ image.
const (
	MinLevel = 2
	MaxLevel = 16
)

// CheckLevel refuses a Hald level outside MinLevel…MaxLevel.
func CheckLevel(level int) error {
	if level < MinLevel || level > MaxLevel {
		return fmt.Errorf("Hald level %d is outside %d…%d", level, MinLevel, MaxLevel)
	}
	return nil
}

// Hald renders the mapping as a Hald CLUT of the level: red fastest, then green, then blue.
func (m *Mapper) Hald(level int) (*image.NRGBA, error) {
	if err := CheckLevel(level); err != nil {
		return nil, err
	}
	steps, side := level*level, level*level*level
	img := image.NewNRGBA(image.Rect(0, 0, side, side))
	ch := func(i int) uint8 { return uint8(math.Round(float64(i) * 255 / float64(steps-1))) }
	i := 0
	for b := range steps {
		for g := range steps {
			for r := range steps {
				rr, gg, bb := m.Map(rgb255(ch(r), ch(g), ch(b))).RGB255()
				img.SetNRGBA(i%side, i/side, stdcolor.NRGBA{R: rr, G: gg, B: bb, A: 0xff})
				i++
			}
		}
	}
	return img, nil
}

func rgb255(r, g, b uint8) color.Color {
	return color.FromSRGB(float64(r)/255, float64(g)/255, float64(b)/255)
}
