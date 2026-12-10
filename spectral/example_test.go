// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package spectral_test

import (
	"fmt"

	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/spectral"
)

func ExampleDominant() {
	d, ok := spectral.Dominant(color.MustParse("#eab308"))
	fmt.Printf("%v %.0f nm, purity %.2f\n", ok, d.NM, d.Purity)
	// Output:
	// true 579 nm, purity 0.81
}

func ExamplePhotonEnergy() {
	fmt.Printf("%.2f THz, %.3f eV\n", spectral.Frequency(550)/1e12, spectral.PhotonEnergy(550))
	// Output:
	// 545.08 THz, 2.254 eV
}
