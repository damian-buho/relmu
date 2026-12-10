// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package scale_test

import (
	"fmt"

	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/scale"
)

func ExampleRamp() {
	for _, s := range scale.Ramp(color.MustParse("#eab308")) {
		fmt.Println(s.Name, s.Color.Hex())
	}
	// Output:
	// 100 #ffedc5
	// 200 #ffc942
	// 300 #e2ad00
	// 400 #c19300
	// 500 #a17a00
	// 600 #816100
	// 700 #634a00
	// 800 #473400
	// 900 #2c1f00
}

func ExampleToContrast() {
	c, err := scale.ToContrast(color.MustParse("#eab308"), color.MustParse("white"), 4.5)
	if err != nil {
		panic(err)
	}
	fmt.Println(c.Hex())
	// Output:
	// #967100
}
