// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package gamut

import (
	"testing"

	"kiota.ch/damian-buho/relmu/color"
)

func TestSpaces_NarrowestFirst(t *testing.T) {
	var names []string
	for _, s := range Spaces {
		names = append(names, s.Name)
	}
	want := []string{"srgb", "a98-rgb", "display-p3", "dci-p3", "rec2020", "acescg", "prophoto-rgb"}
	if len(names) != len(want) {
		t.Fatalf("Spaces = %v, want %v", names, want)
	}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("Spaces = %v, want %v", names, want)
		}
	}
}

// Each primary sits inside its own space; a channel a hair past Eps on either side leaves it.
func TestIn_PrimariesEdge(t *testing.T) {
	for _, s := range Spaces {
		for i := range 3 {
			ch := func(v, rest float64) color.Color {
				c := [3]float64{rest, rest, rest}
				c[i] = v
				return color.FromRGB(s, c[0], c[1], c[2])
			}
			cases := []struct {
				name string
				c    color.Color
				want bool
			}{
				{"primary", ch(1, 0), true},
				{"over by 0.9 eps", ch(1+0.9*Eps, 0), true},
				{"over by 1.1 eps", ch(1+1.1*Eps, 0), false},
				{"under by 0.9 eps", ch(1, -0.9*Eps), true},
				{"under by 1.1 eps", ch(1, -1.1*Eps), false},
			}
			for _, tc := range cases {
				if got := In(tc.c, s, Eps); got != tc.want {
					t.Errorf("%s channel %d %s: In = %v, want %v", s.Name, i, tc.name, got, tc.want)
				}
			}
		}
	}
}

func TestSmallest(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"#ff0000", "srgb"},
		{"color(display-p3 1 0 0)", "display-p3"},
		{"color(a98-rgb 0 1 0)", "a98-rgb"},
		{"color(rec2020 0 1 0)", "rec2020"},
		{"color(prophoto-rgb 0 1 0)", "prophoto-rgb"},
		{"oklch(50% 1.5 250)", ""},
	}
	for _, tc := range cases {
		c, err := color.Parse(tc.in)
		if err != nil {
			t.Fatal(err)
		}
		got := ""
		if s := Smallest(c); s != nil {
			got = s.Name
		}
		if got != tc.want {
			t.Errorf("Smallest(%s) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestLookup(t *testing.T) {
	if Lookup("rec2020") != color.Rec2020 || Lookup("srgb-linear") != nil || Lookup("") != nil {
		t.Error("Lookup must find Spaces by name only")
	}
}
