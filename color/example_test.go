// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package color_test

import (
	"fmt"

	"kiota.ch/damian-buho/relmu/color"
)

func ExampleParse() {
	c, err := color.Parse("#eab308")
	if err != nil {
		panic(err)
	}
	fmt.Println(c)
	fmt.Println(c.Hex(), c.HSLString())
	// Output:
	// oklch(79.52% 0.1617 86.05)
	// #eab308 hsl(45.4 93.39% 47.45%)
}

func ExampleMix() {
	m, err := color.Mix(color.MustParse("red"), color.MustParse("blue"), 0.5, color.SpaceOKLab)
	if err != nil {
		panic(err)
	}
	fmt.Println(m.Hex())
	// Output:
	// #8c53a2
}
