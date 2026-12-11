// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package recolor_test

import (
	"fmt"

	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/recolor"
)

func ExampleMapper_Map() {
	palette := []color.Color{color.MustParse("#1e1e2e"), color.MustParse("#cdd6f4"), color.MustParse("#f38ba8")}
	m, err := recolor.New(palette, recolor.Nearest, 0, false)
	if err != nil {
		panic(err)
	}
	fmt.Println(m.Map(color.MustParse("crimson")).Hex(), m.Map(color.MustParse("white")).Hex())
	// Output:
	// #f38ba8 #cdd6f4
}

func ExampleMapper_Hald() {
	m, err := recolor.New([]color.Color{color.MustParse("black"), color.MustParse("gold")}, recolor.Gaussian, 0, false)
	if err != nil {
		panic(err)
	}
	clut, err := m.Hald(4)
	if err != nil {
		panic(err)
	}
	fmt.Println(clut.Bounds().Dx(), clut.Bounds().Dy())
	// Output:
	// 64 64
}
