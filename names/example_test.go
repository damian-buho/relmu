// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package names_test

import (
	"fmt"

	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/names"
)

func ExampleSet_Nearest() {
	css, _ := names.Find(names.Builtin(), "css")
	m := css.Nearest(color.MustParse("#eab308"))
	fmt.Printf("%s ΔE00 %.1f\n", m.Name, m.DeltaE)
	// Output:
	// goldenrod ΔE00 4.4
}
