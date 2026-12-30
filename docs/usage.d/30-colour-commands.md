<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# Colour commands

### `relmu color`

```text
relmu color <colour> [--to <model>] [--format FORMAT]
```

```console
$ relmu color 'oklch(70% 0.3 150)'
oklch(70% 0.3 150)
  RGB          hex           #00c248
               rgb           rgb(0 194 72)
               srgb          color(srgb -0.4526 0.7968 -0.0839)
               srgb-linear   color(srgb-linear -0.1728 0.5984 -0.0077)
               display-p3    color(display-p3 -0.2087 0.7814 0.2008)
               dci-p3        dci-p3(-0.3654 0.8053 0.268)
               a98-rgb       color(a98-rgb 0.2488 0.7918 0.1578)
               prophoto-rgb  color(prophoto-rgb 0.286 0.6845 0.2111)
               rec2020       color(rec2020 0.3638 0.7725 0.2694)
               acescg        acescg(0.0969 0.5361 0.0553)
  Cylindrical  hsl           hsl(142.17 100% 38.03%)
               hsv           hsv(142.17 100% 76.06%)
               hsi           hsi(142.17 100% 34.72%)
               hwb           hwb(142.17 0% 23.94%)
               hcg           hcg(142.17 76.06% 0%)
  Subtractive  cmy           cmy(1 0.2394 0.719)
               cmyk          device-cmyk(1 0 0.6305 0.2394)
               ryb           ryb(0.2394 0.7948 1)
  CIE          xyz-d65       color(xyz-d65 0.141339 0.390682 0.060666)
               xyz-d50       color(xyz-d50 0.154034 0.390097 0.050189)
               xyy           xyy(0.2385 0.6592 0.3907)
               lab           lab(68.76% -94.04 67.48)
               lch           lch(68.76% 115.75 144.34)
               lab-d65       lab-d65(68.8 -100.62 69.83)
               lch-d65       lch-d65(68.8 122.48 145.24)
               luv           luv(68.8 -95.17 89.71)
               lchuv         lchuv(68.8 130.79 136.69)
               hsluv         hsluv(136.69 153.7 68.8)
               hpluv         hpluv(136.69 241.22 68.8)
               hunter-lab    hunter-lab(62.5 -66.72 35.93)
  Perceptual   oklab         oklab(70% -0.2598 0.15)
               oklch         oklch(70% 0.3 150)
               okhsl         okhsl(147.07 100% 66.19%)
               okhsv         okhsv(147.07 100% 77.94%)
               cam16-ucs     cam16-ucs(68.15 -39.08 23.49)
               hct           hct(148.93 111.48 68.8)
               jzazbz        jzazbz(0.133095 -0.132395 0.103356)
               jzczhz        jzczhz(0.133095 0.167961 142.02)
               ictcp         ictcp(0.477464 -0.291426 -0.082502)
  Video        yiq           yiq(0.4784 -0.299 -0.3101)
               yuv           yuv(0.4785 -0.0972 -0.4198)
               ycbcr-601     ycbcr-601(120.8 103.03 51.54)
               ycbcr-709     ycbcr-709(139.58 93.81 47.73)
               ycbcr-2020    ycbcr-2020(155.13 84.43 86.75)
               ycocg         ycocg(0.4506 -0.1405 0.3101)
  Terminal     ansi256       70
               ansi16        2

  gamut           outside sRGB; CSS gamut mapping gives oklch(70.91% 0.2103 147.07) (#00c248), ΔE 0.0910
  smallest gamut  a98-rgb
  leaves          srgb ΔE 0.0910, display-p3 ΔE 0.0184, dci-p3 ΔE 0.0411
  light           dominant 537.9 nm (557.34 THz, 2.305 eV), purity 0.76; brighter or purer than any real surface (Pointer)
  on black        WCAG 2 8.81:1, APCA Lc 56
  on white        WCAG 2 2.38:1, APCA Lc 46
  colour vision   protan #c4af39, deutan #b3a352, tritan #00bda8
  hue name        green, h150
  nearest name    vivid yellowish green (iscc-nbs), similar
```

On a terminal a swatch of the colour heads the output. Models grouped by family: RGB spaces (CSS `color()` spaces plus
DCI-P3 with its own white and gamma 2.6, and ACEScg), cylindrical (HSL, HSV, HSI, HWB, HCG), subtractive (CMY, naive
CMYK as CSS `device-cmyk()`, Sugita–Takahashi RYB), CIE (XYZ, xyY, CIELAB and LCh under D50 and D65, CIELUV, LCh(uv),
HSLuv, HPLuv, Hunter Lab), perceptual (OKLab, OKLCH, Okhsl, Okhsv, CAM16-UCS under CIE’s sRGB viewing condition,
Material’s HCT, Jzazbz, JzCzhz, ICtCp with white at 203 cd/m²), video (YIQ, PAL YUV, 8-bit studio-range YCbCr after
BT.601, BT.709 and BT.2020, YCoCg) and the nearest xterm colour. `--to <model>` prints that one notation.

Models defined on sRGB (hex, `rgb`, the cylindrical and subtractive ones, Okhsl, Okhsv, YIQ, YUV, BT.601 and BT.709
YCbCr, YCoCg, the ANSI indexes) show a colour outside sRGB as the mapped colour on the `gamut` line, the CSS Color 4
gamut mapping, which keeps hue and lightness closer than clamping each channel; `--format json` marks those notations
`mapped`. The wide-gamut, CIE and perceptual models keep the colour itself. Contrast is measured on the mapped colour.
Okhsl and Okhsv saturation can pass 100 % for colours inside sRGB (pure blue reads `okhsl(264.05 102.34% 36.66%)`):
the OKLab hue line leaves sRGB before the primary, and relmu keeps the raw value as Ottosson’s reference and culori
do, so it reads back to the same colour. Munsell and Pantone are left out of the built-in models: relmu bundles no
proprietary colour system. A user-owned Munsell named set can instead supply the optional harmony wheel below.

Below the models comes the colour’s passport. `smallest gamut` is the narrowest of sRGB, Display P3, DCI-P3, A98,
Rec.2020, ProPhoto and ACEScg holding it, and `leaves` lists every one it does not fit with the distance CSS gamut
mapping moves it there. The spaces do not nest, so a colour can fit A98 and leave Display P3. `light` gives the
dominant wavelength with its frequency and photon energy. A purple, which no single wavelength makes, gets its
complementary wavelength instead. The line also says when the colour lies outside the spectral locus (no real light
makes it) or beyond Pointer’s gamut of real surface colours. Colours that read as white light (|Duv| ≤ 0.006, ANSI C78.377) add their correlated colour temperature
and Duv. `colour vision` shows the colour as protan, deutan and tritan see it, and the names come from `relmu name`.
`--format json` prints all of it, every named set included, as described by `schema/passport-v1.json`.

### `relmu harmony`

```text
relmu harmony <colour> [--wheel oklch|ryb|munsell] [--scheme SCHEME] [--format FORMAT]
```

```console
$ relmu harmony red --wheel ryb --scheme complementary
  base        oklch(62.8% 0.2577 29.23)   #ff0000
  complement  oklch(86.64% 0.2948 142.5)  #00ff00
```

OKLCH is the default wheel, with perceptually even hue steps. RYB follows the painter’s wheel, where red’s complement
is green, using Sugita and Takahashi’s [`Computational RYB Color Model and its Applications`](https://doi.org/10.11371/tievciieej.5.2_110)
(2017). Munsell is offered only when a user-owned named set called `munsell` is installed in `$XDG_DATA_HOME/relmu/names/`
or a pack’s `names/` directory, with at least two entries in hue order; relmu never bundles this proprietary data.

Omit `--scheme` to print 24 steps of 15 degrees around the input colour. The schemes are `complementary` (180°),
`split-complementary` (150° and 210°), `analogous` (±30°), `triadic` (120° and 240°), `square` (90° steps), `rectangle`
(60°, 180° and 240°), and `monochromatic` (the 100…900 lightness ramp). `--format json`, `yaml` and `tsv` give the same
colours as machine-readable rows.

### `relmu contrast`

```text
relmu contrast <foreground> <background> [--tier TIER] [--format FORMAT]
```

```console
$ relmu contrast '#777' '#888'
#777 on #888
  WCAG 2 1.26:1, APCA Lc 0
  Too faint for any use, even just legible.

Closest colours that are readable enough
  no colour of this hue  unreachable                for body text, code that must stand out, code structure, code meaning and text
  #fefefe                WCAG 2 3.51:1, APCA Lc 68  for code context
  #ededed                WCAG 2 3.03:1, APCA Lc 57  for faint text
  #212121                WCAG 2 4.54:1, APCA Lc 38  for background detail
  #3d3d3d                WCAG 2 3.06:1, APCA Lc 30  for just legible
  closest readable pair: #4b4b4b on #e6e6e6, WCAG 2 7.00:1, APCA Lc 75, for body text.
$ relmu contrast '#777' '#888' --tier legible
#777 on #888
  WCAG 2 1.26:1, APCA Lc 0
  Too faint for just legible (needs 3:1 and Lc 30).

Closest colours that are readable enough
  #3d3d3d  WCAG 2 3.06:1, APCA Lc 30  for just legible
  or #d4d4d4 as the background, WCAG 2 3.02:1, APCA Lc 46, for just legible.
  closest readable pair: #404040 on #8a8a8a, WCAG 2 3.01:1, APCA Lc 30, for just legible.
```

`contrast` shows the two colours as you typed them, with a swatch each and a sample of the text on the background on
a colour terminal, both measures, and one verdict: what the pair suits, and what it is too faint for. For each use it
is too faint for, it gives the foreground at the nearest lightness that would do, hue and chroma kept, with the WCAG
ratio and APCA Lc that colour reaches, one row per colour (`nearest` in `--format json`, `null` when no lightness
reaches it). The strictest failing tier also gets the nearest background instead (`nearestBackground`) and the pair
that reaches it with the least total move of both colours (`closestPair`), each with its measures. With `--tier` it
checks that tier alone: a pass, or exit 4 with the colours that reach it.

A pair reaches a tier when both its WCAG ratio and its absolute APCA Lc reach the floor. Tiers are the `floors` rows
of the loaded rule packs (embedded `tiers`, then user and pack rules, which add or override rows), strictest first:

| Tier | WCAG 2 | APCA Lc |
|---|---|---|
| `body`, `critical` | 7 | 75 |
| `structural` | 5.5 | 65 |
| `semantic`, `text` | 4.5 | 60 |
| `contextual` | 3.5 | 50 |
| `dim` | 3 | 45 |
| `ambient` | 3 | 38 |
| `legible` | 3 | 30 |

APCA Lc is signed: positive for dark text on a light background, negative for light text on a dark one. Without
`--tier` the command always exits 0.

### `relmu mix`

```text
relmu mix <colour> <colour> [--amount 0…100] [--space srgb|oklab|oklch]
```

```console
$ relmu mix gold white --amount 60
  mix  oklch(95.47% 0.0729 95.33)  #fff0b9
```

`--amount` is the second colour’s share (default 50). `--space` defaults to `oklab`; `oklch` takes the shorter way
round the hue circle, and a grey takes the other colour’s hue, as CSS does.

### `relmu name`

```text
relmu name <colour> [--set ID]… [--palette FILE [--variant NAME]] [--format FORMAT]
```

```console
$ relmu name '#eab308' --set xkcd --set css --set meodai
#eab308  hue yellow, wheel step h090

Nearest names, closest first
  Trumpet Gold  the same to the eye  meodai: meodai/color-names (color-name-list)
  golden rod    close                xkcd: xkcd colour survey
  goldenrod     close                css: CSS Color 4 named colours
```

Names come closest first, each with a swatch on a colour terminal and its distance in words, from CIEDE2000: the same
to the eye (under 1, about one just-noticeable difference), almost the same (under 2), close (under 5), similar
(under 10) or far off; `--format json` gives the numbers. Without `--set`, every named set answers. With
`--palette`, each variant also gives the tag nearest the colour, tags sharing that colour joined.

Built-in sets: `css`, `x11` (X11 `rgb.txt`), `xkcd` (the xkcd colour survey, CC0), `meodai`
([meodai/color-names](https://github.com/meodai/color-names), MIT), `tailwind`, `radix`, `open-color`, `material` and
`iscc-nbs` (the 267 ISCC–NBS centroids of Kelly 1958, as CIE Lab D50).
Each set’s source and licence ride along in `--format json`. Add your own as `<id>.tsv` in `$XDG_DATA_HOME/relmu/names/` or
a pack’s `names/`: one `name<TAB>colour` per line, any CSS colour (`lab()` for a print set measured under D50), and
optional `# title:` and `# source:` header lines plus an SPDX licence tag as the built-in sets carry. A set id found twice is an error.
Licensed libraries (Pantone, RAL, HKS, NCS) are never bundled; a set you own stays on your machine.

### `relmu scale`

```text
relmu scale <colour> [--on <background> [--ratio R]…]
```

```console
$ relmu scale '#3b82f6' --on white --ratio 3 --ratio 4.5 --ratio 7
  3:1    oklch(62.31% 0.188 259.81)  #3b82f6
  4.5:1  oklch(57.4% 0.188 259.81)   #2b72e5
  7:1    oklch(47.2% 0.188 259.81)   #0352c2
```

Without `--on`, it prints steps 100…900: hue and chroma kept, OKLCH lightness from 95% down to 25% in even steps,
chroma lowered where a step would leave sRGB. With `--on`, each step is the lightness nearest the colour’s own that
reaches the ratio (default 3, 4.5 and 7). A ratio no shade reaches prints the steps it did reach, then names the
ratios it could not, and exits 4.

### `relmu gradient`

```text
relmu gradient <from> <to> [--steps N] [--space srgb|oklab|oklch]
```

```console
$ relmu gradient black gold --steps 3
  1  oklch(0% 0 95.33)           #000000
  2  oklch(44.34% 0.0911 95.33)  #635200
  3  oklch(88.68% 0.1822 95.33)  #ffd700
```

`--steps` defaults to 5, `--space` to `oklch`.

### `relmu spectrum`

```text
relmu spectrum [--from NM] [--to NM] [--step NM]
```

```console
$ relmu spectrum --step 50
  380 nm  oklch(54.5% 0.2939 298.17)   #8d00ff  788.93 THz  3.263 eV
  430 nm  oklch(53% 0.2928 293.98)     #8000ff  697.19 THz  2.883 eV
  480 nm  oklch(83.5% 0.145 211.12)    #00e1fe  624.57 THz  2.583 eV
  530 nm  oklch(87.75% 0.2223 153.66)  #05ff8e  565.65 THz  2.339 eV
  580 nm  oklch(84.25% 0.1723 84.56)   #ffc003  516.88 THz  2.138 eV
  630 nm  oklch(63% 0.2549 24.19)      #ff0030  475.86 THz  1.968 eV
  680 nm  oklch(63.25% 0.254 20.56)    #ff0141  440.87 THz  1.823 eV
  730 nm  oklch(63.25% 0.2541 20.4)    #ff0042  410.67 THz  1.698 eV
```

Wavelengths run from 380 to 750 nm, every 10 nm by default. No screen shows pure spectral light, so each colour is
the most saturated sRGB colour at the light’s OKLab hue. Frequency and photon energy use the exact SI constants.
