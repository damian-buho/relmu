// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package gamut_test

import (
	"fmt"

	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/gamut"
)

func ExampleMapCSS() {
	p3 := color.MustParse("color(display-p3 1 0 0)")
	fmt.Println(gamut.InSRGB(p3, 0), gamut.MapCSS(p3).Hex())
	// Output:
	// false #ff0b0c
}
