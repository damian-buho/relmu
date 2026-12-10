// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package spectral

// Exact SI 2019 defining constants.
const (
	// SpeedOfLight in m/s.
	SpeedOfLight = 299792458.0
	// Planck in J·s.
	Planck = 6.62607015e-34
	// ElementaryCharge in C, so one eV is this many joules.
	ElementaryCharge = 1.602176634e-19
)

// Frequency is the frequency in Hz of light of wavelength nm in vacuum.
func Frequency(nm float64) float64 { return SpeedOfLight / (nm * 1e-9) }

// WavelengthAt is the vacuum wavelength in nm of light of frequency hz.
func WavelengthAt(hz float64) float64 { return SpeedOfLight / hz * 1e9 }

// PhotonEnergy is the energy in eV of one photon of wavelength nm.
func PhotonEnergy(nm float64) float64 { return Planck * Frequency(nm) / ElementaryCharge }

// WavelengthOfEnergy is the wavelength in nm of a photon of ev electronvolts.
func WavelengthOfEnergy(ev float64) float64 { return WavelengthAt(ev * ElementaryCharge / Planck) }
