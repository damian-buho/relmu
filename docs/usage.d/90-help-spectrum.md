<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu spectrum

```console
$ relmu spectrum --help
Print the visible spectrum: each wavelength’s colour, frequency and photon energy.

A screen cannot show pure spectral light; each colour is the most saturated sRGB colour of the light’s hue.

Words used here:
  sRGB  The standard colour space of screens and the web.
relmu glossary <word> says more.

Examples:
  # every 50 nm across the visible range
  relmu spectrum --step 50
  # only the greens, every 5 nm
  relmu spectrum --from 495 --to 570 --step 5
  # every 10 nm as JSON
  relmu spectrum --format json

Usage:
  relmu spectrum [flags]

Flags:
      --step nm  distance between wavelengths in nm (default 10)
      --from nm  first wavelength in nm (default 380)
  -h, --help     show this help
      --to nm    last wavelength in nm (default 750)

Global flags:
  …

Documentation:
  https://github.com/damian-buho/relmu/blob/main/docs/USAGE.md#relmu-spectrum

Report a bug:
  https://github.com/damian-buho/relmu/issues
```
