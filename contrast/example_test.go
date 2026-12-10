// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package contrast_test

import (
	"fmt"

	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/contrast"
)

func ExampleWCAG() {
	fg, bg := color.MustParse("#777777"), color.MustParse("white")
	fmt.Printf("WCAG %.2f, APCA Lc %.1f\n", contrast.WCAG(fg, bg), contrast.APCA(fg, bg))
	// Output:
	// WCAG 4.48, APCA Lc 71.1
}

func ExampleSimulate() {
	s, err := contrast.Simulate(color.MustParse("red"), "deutan", 1)
	if err != nil {
		panic(err)
	}
	fmt.Println(s.Hex())
	// Output:
	// #a39000
}
