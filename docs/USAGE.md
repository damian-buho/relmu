<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

[Español](es/USAGE.md) · [Українська](uk/USAGE.md)

# Usage

## relmu

```console
$ relmu --help
One palette for every app’s theme, every text readable.

Keep your colours in one palette file that says what each colour is for (background, text, accent, error …). build checks every text stays readable on its background; use writes each app’s theme from the palette and switches the app to it. Single colours have their own commands: relmu color, contrast, mix, scale and more.

New here? relmu example lists palettes to try, relmu glossary explains every colour word.

Examples:
  # is every text of an example palette readable?
  relmu build example:dusk
  # theme kitty with it and switch kitty to it
  relmu use example:dusk --for kitty --yes
  # make your own palette from one colour
  relmu generate '#eab308' > mine.yaml
  # is this text readable on this background, and if not, what is?
  relmu contrast '#999' white

Usage:
  relmu <command> [flags]

Colour commands:
  color     Show a colour in every colour model, its gamut and its contrast on black and white
  contrast  Measure WCAG 2 and APCA contrast of a colour on a background
  gradient  Print evenly spaced stops between two colours
  harmony   Build a colour wheel or a harmonic scheme from one colour
  mix       Mix two colours like CSS color-mix()
  name      Name a colour: hue name, wheel step, nearest entry of each named set and of a palette
  scale     Build a 100…900 lightness ramp, or steps reaching contrast ratios on a background
  spectrum  Print the visible spectrum: each wavelength’s colour, frequency and photon energy

Palette commands:
  apply     Build every palette of the host config and write all its targets
  build     Resolve every tag of a palette, hold each to its contrast tier and report
  convert   Convert an app’s theme to another format, colour for colour
  env       Print every tag of a palette variant as shell variables
  example   List the example palettes relmu ships, or print one to start your own from
  fix       Make an app’s theme meet every contrast tier, in its own format
  fmt       Rewrite every colour of a palette as canonical oklch()
  generate  Make a dark and light palette from a seed colour, a set of colours or an image
  inspect   Describe every colour of a palette and sum up each variant
  pack      List and check the packs relmu finds
  recolor   Recolour an image to a palette, or write the mapping as a Hald CLUT
  use       Theme your apps with a palette and switch them to it

Tool commands:
  check-updates  Compare this version with the latest release (one HTTPS request to kiota.ch)
  completion     Print the tab-completion script for bash, zsh or fish
  glossary       Explain the colour and relmu words the help and reports use
  help           Show the help of relmu or of one command, or explain a word
  notices        Print the licences and notices of the code and data relmu ships

Flags:
      --format human|json|yaml|markdown|tsv  output format: human for a terminal, json or yaml for scripts, markdown for documents, tsv for one tab-separated record per line (default human)
  -q, --quiet                                print only the essential result
      --color auto|always|never              when to colour the output (default auto)
  -h, --help                                 show this help
      --no-input                             never prompt; fail instead when an argument is missing
  -v, --verbose                              log each decision and every file read to stderr
  -V, --version                              print the version and exit

Documentation:
  https://github.com/damian-buho/relmu/blob/main/docs/USAGE.md

Report a bug:
  https://github.com/damian-buho/relmu/issues

Run relmu <command> --help for a command’s flags.
```

## Colours relmu reads

relmu converts, mixes, scales and checks the contrast of colours, on the command line and as Go packages. It runs on
Linux (amd64, arm64, riscv64); every help block below is captured from the release it ships with. A word you do not know is in the [glossary](how-to/glossary.md), and
`relmu glossary <word>` prints the same entry.

Every command takes any CSS colour: hex (`#eab308`, `#f00`, `#eab30880`), a CSS name (`gold`, `rebeccapurple`,
`transparent`), `rgb()`, `hsl()`, `hwb()`, `lab()`, `lch()`, `oklch()`, `oklab()`, `device-cmyk()` or `color()` in
`srgb`, `srgb-linear`, `display-p3`, `a98-rgb`, `prophoto-rgb`, `rec2020`, `xyz`, `xyz-d65` or `xyz-d50`, with or
without `/ alpha`. Every other notation `relmu color` prints reads back too (`hsv(…)`, `hct(…)`, `ycbcr-709(…)`, …). Quote a colour that holds `#`,
spaces or parentheses so the shell passes it whole: `relmu color 'oklch(70% 0.3 150)'`.

relmu writes a colour as `oklch(L% C H)`, rounded to two decimals for L and H and four for C.

## Commands and common flags

| Command | What it does |
|---|---|
| `relmu color` | shows a colour in every colour model, its gamut and its contrast on black and white |
| `relmu contrast` | measures WCAG 2 and APCA contrast of a colour on a background |
| `relmu gradient` | prints evenly spaced stops between two colours |
| `relmu harmony` | builds a colour wheel or a harmonic scheme from one colour |
| `relmu mix` | mixes two colours like CSS `color-mix()` |
| `relmu name` | names a colour: hue name, wheel step, nearest entry of each named set and of a palette |
| `relmu scale` | builds a 100…900 lightness ramp, or steps reaching contrast ratios on a background |
| `relmu spectrum` | prints the visible spectrum: each wavelength’s colour, frequency and photon energy |
| `relmu build` | resolves every tag of a palette, holds each to its contrast tier and prints a report |
| `relmu use` | writes every variant of a palette as your apps’ themes, lists them in the host config and switches the apps to it |
| `relmu fmt` | rewrites every colour of a palette as canonical `oklch()` |
| `relmu inspect` | describes every colour of a palette and sums up each variant: gamut, the most alike hues, colour vision |
| `relmu convert` | converts an app’s theme to another format, or to a palette, colour for colour |
| `relmu example` | lists the example palettes relmu ships, or prints one to start your own from |
| `relmu pack list` | lists the packs relmu finds and where each comes from |
| `relmu pack check` | loads every target, rule pack and palette of every pack, failing on the first broken one |
| `relmu check-updates` | compares this version with the latest release (one HTTPS request to kiota.ch) |
| `relmu completion` | prints the bash, zsh or fish completion script |
| `relmu notices` | prints the licences and notices of the modules and data relmu ships |
| `relmu glossary` | explains the colour and relmu words the help and reports use |
| `relmu help` | shows the help of relmu or of one command, like `--help`, or a glossary entry |

Flags every command takes:

- `--format human|json|yaml|markdown|tsv`: `human` (the default) is for a terminal: aligned columns, bold headings,
  colour swatches. `json` is indented JSON for scripts (with `--verbose` the log lines are JSON too), `yaml` the same
  data as YAML. `markdown` is a document form for `build`, `inspect`, `contrast` and `name`; other commands refuse it.
  `tsv` is one record per line, every value in its own tab-separated field, no colour or swatch: for `grep`, `cut` and
  screen readers. `RELMU_FORMAT` and `defaults: {format: …}` set it too.
- `--color auto|always|never`: colour on stdout and stderr, each checked on its own. `auto` (the default) colours a
  stream only when it is a terminal, and never when `NO_COLOR`, `RELMU_NO_COLOR` or `TERM=dumb` is set; `FORCE_COLOR`
  turns it on (`FORCE_COLOR=2` for 256 colours, `3` for truecolour). Labels use the terminal’s own 16 colours; swatches
  are truecolour and fall back to the nearest of 256 or 16 colours on a terminal that shows no more.
- `-q`, `--quiet`: only the essential result, one value per line, or nothing when the exit code says it all.
- `-v`, `--verbose`: log each decision and every file read to stderr. Cannot be combined with `--quiet`.
- `--no-input`: never prompt. Without it, a command run on a terminal with an argument missing asks for it.
- `-h`, `--help`; `-V`, `--version`.

A command run with no arguments prints its short help and exits 2; `relmu` alone prints its own and exits 0. Every help
screen links its section of this page.

Messages follow `LANGUAGE`, `LC_ALL`, `LC_MESSAGES` or `LANG`: English, Spanish and Ukrainian ship in the binary.

`build`, `convert` and `check-updates` show a spinner on stderr while they work; with stderr not a terminal, `build`
and `convert` print one line naming the file instead, and `--quiet` silences both.

Tables wrap to `COLUMNS`, else to the terminal’s width; piped output never wraps. relmu writes every file through a
temporary `.<name>.*` file beside it and renames it into place, so a reader never sees half a file; `TMPDIR` is not
used, since a rename across file systems is not atomic.

### Defaults

Any flag left off the command line takes its value, in this order, from:

1. the variable `RELMU_<FLAG>`, upper case with `-` as `_`: `RELMU_COLOR=never`, `RELMU_TIER=text`, `RELMU_NO_INPUT=1`;
   `--verbose` also turns on when `DEBUG` lists the word `relmu` (`DEBUG=relmu` or `DEBUG=express,relmu`);
2. `defaults:` in `.relmu/config.yaml` of the project (the nearest directory up holding `.relmu/`);
3. `defaults:` in `$XDG_CONFIG_HOME/relmu/config.yaml`;
4. `defaults:` in `relmu/config.yaml` under each of `$XDG_CONFIG_DIRS` (default `/etc/xdg`).

```yaml
# ~/.config/relmu/config.yaml
version: 1
defaults:
  color: never
  tier: text
  rules: ~/src/my-rules
```

A key that names no flag of any command is an error naming the file (exit 6), so a typo never passes silently.

### `relmu completion`

```console
$ relmu completion bash > ~/.local/share/bash-completion/completions/relmu
$ relmu completion zsh > "${fpath[1]}/_relmu"
$ relmu completion fish > ~/.config/fish/completions/relmu.fish
```

bash needs the `bash-completion` package; zsh needs `compinit` in `~/.zshrc`. Open a new shell afterwards.

### `relmu check-updates`

```text
relmu check-updates [--timeout <duration>]
```

Asks kiota.ch for the latest release, one HTTPS request, and compares it with the installed version; it never runs on
its own. `--timeout` bounds each attempt (default `10s`); a failed attempt is retried twice with backoff, then the
command exits 5. The request honours `HTTPS_PROXY` and `NO_PROXY`. Progress and the request count go to stderr.
Versions compare by semver, so a development build past the latest tag reads as newer, never as out of date.

```console
$ relmu check-updates
Asking https://kiota.ch/api/v1/repos/damian-buho/relmu/releases/latest for the latest release…
1 request(s) in 703ms.
relmu v0.3.0 is the latest release.
```

### `relmu notices`

```text
relmu notices
```

Prints the licence and NOTICE files of every Go module linked into the binary, then the attribution of embedded data
(the CIE 1931 colour-matching functions, CC BY-SA 4.0). The text is generated at build time by `go generate
./app/internal/notices`; a test fails when the linked modules change and it was not rerun.

### `relmu glossary`

Prints every entry of the [glossary](how-to/glossary.md), or the ones named. A term is found by its name or another spelling,
in any case: `relmu glossary lc` prints APCA, `relmu glossary cvd` colour-vision deficiency. `relmu help <term>` does
the same when no command has that name. Each command’s `--help` lists the words it uses under “Words used here”,
with the first sentence of each entry. An unknown term exits 2 and names the entries that mention it.

```console
$ relmu glossary tone
tone
  Two palette colours, normal and bright, whose lightness and chroma every generated hue copies. Missing hues then match the palette’s character: a soft accent gives soft reds and greens.
```

## Colour commands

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

## Palettes

A palette is a YAML file of colours and the tags they serve, per variant. `relmu build` resolves every tag the
vocabulary knows, moves the lightness of any tag below its contrast tier until it passes, and reports what it did.

```yaml
version: 1
name: Ember
colors:
  ink: "#1b1b1f"
  paper: "#f7f3ea"
  ember: oklch(68% 0.16 45)
  ash: "#8a8178"
variants:
  dark:
    kind: dark
    tone: {normal: ember, bright: paper}
    colors:
      bg: {value: ink}
      bg-line: {value: "mix(ink, ash, 8)"}
      fg: {value: paper}
      accent: {value: ember, serves: [orange]}
      comment: {value: ash}
pairs:
  - {fg: fg, bg: bg-selection, tier: text}
```

- `colors`: any CSS colour. `relmu fmt` rewrites them as `oklch()`.
- `variants`: each declares `kind: dark` or `light`, a `tone` and its colours in order. A value is a colour name, a
  CSS colour, `mix(a, b, percent-of-b[, srgb|oklab|oklch])` (`oklab` by default) or one of `hue(a, b)`,
  `lightness(a, b)`, `chroma(a, b)` (also `saturation`), `alpha(a, b)` and `darken(a, points)`: a’s colour with b’s
  hue, lightness, chroma or alpha, or its lightness lowered by points (0–100, never below 0). For `hue`, b is a hue name (`red`, a `bright-` twin, a wheel tag `h030`) or a colour; a hue name
  wins over a colour of the same name, and a grey b leaves a’s hue. `hue(warm-amber, red)` is the red version of
  warm-amber; expressions nest, so `lightness(hue(warm-amber, red), bg)` sets both. A colour serves its own name and
  every tag in `serves`; the first colour to claim a tag owns it. A `serves` name is a tag of the vocabulary, another
  colour the variant declares, or a framework variable written `css--<property>`: the CSS custom property
  `--<property>`, so a Pico scheme’s `css--pico-primary` is `--pico-primary`. Any other name is an error.
- `tone`: the hue names nothing serves (red, orange, yellow, green, teal, cyan, blue, indigo, purple, magenta, pink,
  and each `bright-` twin) are generated at the lightness and chroma of `normal` and `bright`. Older palettes call it `soul`; relmu
  reads that key as `tone` with a warning until a later release.
- A tag nothing serves falls back along the vocabulary: `info` asks `blue`, then `cyan`, then `accent`. Wheel tags
  `h000`, `h015` … `h345` answer with the declared colour on that step, else a generated one.
- `pairs`: hard pairs; the foreground must reach the tier on that background.
- `tiers`, `floors`, `surfaces`: override a tag’s tier, a tier’s floors, or the backgrounds every tiered tag must pass
  on (default `bg` and `bg-line`). A variant may override `tiers` and `floors` for itself alone.

Schemas: `schema/palette-v1.json`, `schema/rule-pack-v1.json`, `schema/config-v1.json`.

### `relmu example`

relmu ships seven example palettes, each passing every gate in a dark and a light variant:

| Example | Shows |
|---|---|
| `dusk` | the tutorial: cool night blue, every key of the palette format explained in a comment on its line |
| `paper` | brown ink on cream, a rust accent; its light variant comes first, so it is the default |
| `meadow` | surfaces mixed from two colours with `mix()` |
| `beacon` | high contrast: `floors` raised so every text tag reaches WCAG 7:1 |
| `pico` | Pico CSS’s variables served as tags (`css--pico-primary` and friends) |
| `bootstrap` | Bootstrap’s CSS variables served as tags |
| `tailwind` | Tailwind CSS’s theme variables served as tags |

`relmu example` lists them, `relmu example <name>` prints one (`relmu example dusk > my-palette.yaml` to start your
own), and every command that takes a palette file takes `example:<name>` too: `relmu build example:beacon`,
`relmu inspect example:meadow`, `relmu recolor --palette example:dusk wallpaper.png`.

### `relmu build`

```text
relmu build <palette.yaml|-> [-n|--dry-run] [-f|--force] [-a|--all] [--vocabulary FILE] [--rules DIR] [--format FORMAT] [--quiet]
```

```console
$ relmu build ember.yaml
Ember
Checked 80 colours in each of 2 themes (dark, light) for readability.
All readable. 1 note, listed below.
Adjusted 75 colours so text stays readable.

Notes
  note  dark  bright-indigo and bright-purple   look almost the same; relmu parted them as far as it could without changing your colours
              bright-blue and bright-indigo
…
Every colour, before and after: relmu build ember.yaml --all
Wrote nothing: no app uses this palette yet. Theme Konsole with it:
  relmu use ember.yaml --for konsole
Also found: zed, dircolors.
$ relmu build ember.yaml --all
Ember

Base colours
  ink    #1b1b1f
  paper  #f7f3ea
  ember  #e67339
  ash    #8a8178

dark theme
needs: body text 7:1, Lc 75 · text 4.5:1, Lc 60 · faint text 3:1, Lc 45 · just legible 3:1, Lc 30 · …
…
Text
                            colour  on #1b1b1f   APCA  needs         comes from
  accent         #e67339 → #ff9c6e      8.36:1  Lc 61  text ✓        your "ember"
  accent-strong            #ff9c6e      8.36:1  Lc 61  text ✓        same as "accent"
…
Colours relmu adjusted so text stays readable
  accent          #e67339 → #ff9c6e  made lighter, to read as text
  comment         #8a8178 → #948b82  made lighter, to read as background detail
…
```

By default `build` says in sentences what it checked and adjusted, then lists only what needs attention: problems
(a tag or a text on its background below its tier, status colours that look alike; exit 4, nothing written), then
notes (soft checks: they pass, the exit code stays 0). On a terminal every colour shows as a swatch, every tag in its
own colour on the background, and every text on a background as a sample. `--all` (or `--verbose`) prints the full
report, through `$PAGER` (default `less -FIRX`) when stdin and stdout are terminals: the palette’s base colours, then
each variant’s colours grouped as backgrounds, text, status, code and terminal colours, with their contrast, the tier
each must reach (its floors once per variant, a ✓ or ✗ per tag) and where they come from (an adjusted colour shows
before → after); a background shows the text contrast on it. Then one section per question: can you read text on
these backgrounds, which colours relmu adjusted, which look almost the same, and whether people with colour blindness
can tell the status colours apart. `--quiet` prints nothing: the exit code says whether anything stays below its tier.
`--format json` or `yaml` gives every value, each tag’s source as an object (`kind`: declared, served-by, fallback,
generated or mix); `markdown` the report for documents; `tsv` one record per line.

Tiers (WCAG ratio / APCA |Lc|): `body` 7/75, `text` 4.5/60, `dim` 3/45, `legible` 3/30; syntax roles use `critical`
7/75, `structural` 5.5/65, `semantic` 4.5/60, `contextual` 3.5/50 and `ambient` 3/38, so comments are held lower than
keywords. The tiers, the surfaces, the distinctness check and the colour-vision check are CEL rule packs: a pack of
the same name in `$XDG_CONFIG_HOME/relmu/rules/` replaces the embedded one.

Distinctness: two generated hue names must stay one just-noticeable difference apart (OKLab ΔE 0.02 and CIEDE2000 1).
A pair below gets the least extra chroma that parts it, lightness and hue kept, and the report lists the move as an
adjustment (`bright-teal: … for distinct from bright-cyan (chroma 0.055 → 0.058)`). Colours you declare never move. A hue
gate opts in with `solve: chroma`; drop it in your own `distinctness` pack to keep the tone’s chroma everywhere.

Colour vision: the status tags of each vocabulary `status` group (`error`, `warning`, `success`; `diff-added`,
`diff-removed`) must stay apart as people with protanopia, deuteranopia and tritanopia see them, simulated after
[Machado, Oliveira and Fernandes 2009](https://www.inf.ufrgs.br/~oliveira/pubs_files/CVD_Simulation/CVD_Simulation.html)
at severity 1. Both distances must reach one just-noticeable difference: OKLab ΔE 0.02 and CIEDE2000 1. Near black
the second is the stricter. A pair below fails the build like a tag below its tier; other hue pairs are checked
best effort. The report shows the status colours under each simulation, and the `preview` target
shows every variant once more as each type sees it. In your own rule packs, `cvd(colour, 'deutan')` (or `'protan'`,
`'tritan'`, with an optional severity 0…1) gives the simulated colour.

### `relmu use`

```text
relmu use <palette> [--for APP,…] [--variant NAME] [-y|--yes] [-n|--dry-run] [-f|--force] [--vocabulary FILE] [--rules DIR] [--targets DIR] [--quiet]
```

```console
$ relmu use ember.yaml --for kitty,zed,helix --yes
added ember and its apps to ~/.config/relmu/config.yaml
ember-kitty: wrote ~/.config/kitty/themes/ember-dark.conf
ember-kitty: wrote ~/.config/kitty/themes/ember-light.conf
ember-zed: wrote ~/.config/zed/themes/ember.json
ember-helix: wrote ~/.config/helix/themes/ember-dark.toml
ember-helix: wrote ~/.config/helix/themes/ember-light.toml
kitty: switched: added include ~/.config/kitty/themes/ember-dark.conf to ~/.config/kitty/kitty.conf
zed: switched: "theme": {"dark":"Ember Dark","light":"Ember Light","mode":"system"} in ~/.config/zed/settings.json
  to switch Helix: set theme = "ember-dark" in Helix’s config.toml
```

`use` puts a palette to work in one step: it writes every variant as each app’s theme files where the app reads them,
adds the palette and one target per app (`<palette>-<app>`, `variant: all`) to the host config, creating it, and
switches the apps to the first variant (`--variant` picks another). An `example:` or `pack:` palette is first copied
to `$XDG_CONFIG_HOME/relmu/palettes/<name>.yaml` without its licence header, for you to edit; a later `use` keeps your
copy. Your own file is listed where it is. After you edit the palette, `relmu build` rewrites every app’s files.

Switching edits the app’s own config, so `use` asks once on a terminal; `--yes` switches without asking, and off a
terminal without it `use` prints each step instead. `--dry-run` prints every file it would write and every switch,
and changes nothing. relmu switches Konsole (the default profile’s `ColorScheme`, through `kwriteconfig6`), Zed and
OpenCode (`theme` in their settings, comments kept), dircolors (an `eval "$(dircolors …)"` line in `~/.zshrc` or
`~/.bashrc`) and kitty and Ghostty (an `include` or `theme` line), each line under a `# relmu use: <app>` marker
it replaces next time. Ghostty, foot, Zed and OpenCode follow the system’s light or dark setting, so they get the dark
and the light variant together. For any other app `use` prints the one step to take.

Without `--for`, `use` offers the apps it finds on a terminal (a binary on `PATH` or the app’s config directory) and
off one names them in a usage error. The apps: `alacritty`, `dircolors`, `foot`, `ghostty`, `gimp`, `helix`,
`inkscape`, `jetbrains`, `kitty`, `konsole`, `neovim`, `opencode`, `sublime`, `vim`, `vscode`, `warp`, `wezterm` and
`zed`.

### `relmu inspect`

```text
relmu inspect <palette.yaml> [--format FORMAT]
```

```console
$ relmu inspect ember.yaml
Ember colours
  ink    #1b1b1f  fits sRGB  looks like zinc-900 (tailwind)
  paper  #f7f3ea  fits sRGB  looks like Cheviot (meodai)
  ember  #e67339  fits sRGB  looks like Camel Red (meodai)
  ash    #8a8178  fits sRGB  looks like Purri Sticks (meodai)
Variants
  dark   Every colour fits sRGB. bright-indigo and bright-purple are the most alike (ΔE 0.0069). Status colours stay apart in
         every kind of colour blindness.
  light  Every colour fits sRGB. bright-purple and bright-magenta are the most alike (ΔE 0.0200). Status colours stay apart in
         every kind of colour blindness.
```

Each declared colour gets its smallest gamut and nearest name; `--format json` gives each its full passport, as `relmu color`
prints it. Each variant then shows the widest gamut any of its resolved tags needs, its two closest generated hues
(OKLab ΔE, 0.02 is just noticeable) and whether its status colours stay apart under colour-vision simulation.

### `relmu fmt`

```text
relmu fmt <palette.yaml|->... [--dry-run]
```

```console
$ relmu fmt --dry-run ember.yaml
ember.yaml: would rewrite (3 colours)
$ relmu fmt - < ember.yaml
…
colors:
  ash: "oklch(60.85% 0.0173 67.49)"
  ember: "oklch(68% 0.16 45)"
  ink: "oklch(22.38% 0.0077 285.76)"
  paper: "oklch(96.48% 0.0127 86.83)"
…
```

`fmt` keeps comments, sorts palette colours by name and never reorders variant colours. A second run changes nothing.

### `relmu convert`

```text
relmu convert <theme-file|-> (--to <format|relmu> | --templates DIR) [--from FORMAT] [--option KEY=VALUE]… [--output DIR] [-f|--force] [--format FORMAT] [--quiet]
```

```console
$ relmu convert ember-dark.colorscheme --to relmu --quiet
version: 1
name: Ember
colors:
  bg: '#1b1b1f'
  bg-intense: '#1b1b1f'
  bg-faint: '#1b1b1f'
  fg: '#f7f3ea'
…
$ relmu convert ember-dark.colorscheme --to opencode > ember.json
7 colours stay below their tier in this theme, on tags the file does not write.
$ relmu convert example:dusk --to kitty
kitty writes 2 files (dusk-dark.conf, dusk-light.conf); name a directory with --output.
```

`convert` keeps every colour as the file declares it: nothing is adjusted. The input format comes from the file suffix
(`.colorscheme` is `konsole`) or `--from`, which reading stdin needs. One output file goes to stdout (also with
`--output -` or `--output none`), several need `--output DIR`: without it `convert` stops with a usage error (exit 2) naming the files, before it
writes anything. stderr says only what was written and how many colours stay below their tier (nothing with
`--quiet`), which never changes the exit code; only an exporter that refuses a colour, as `dircolors` does below `text`, exits 4. `--option KEY=VALUE`
configures the `--to` format, as `options` does a host-config target; a format taking none refuses any. `--vocabulary FILE`
also reaches the importers that map roles or hues (`vscode`, Tinted8 `syntax`, untagged swatches).

`--templates DIR` renders a [Tinted Theming](https://github.com/tinted-theming/home) template repository instead of
`--to` (builder 0.11.2: `templates/config.yaml` and its `.mustache` files), such as `tinted-terminal` or `tinted-vim`.
Every base16 and base24 template renders once per variant, each file at the path its `filename` (or the legacy `output`
and `extension`) names under `--output`; Tinted8 templates are skipped. A base16 scheme fills the base24 bright slots
from its own colours, and `base10`/`base11` (the darker backgrounds) fall back to `bg`.

| Format | Reads | Suffix |
|---|---|---|
| `alacritty` | Alacritty TOML colours; `0x` hex read, `CellForeground`-style keywords left to fallback | `.toml` |
| `aco` | Adobe Color Swatch, versions 1 and 2; RGB, HSB and Lab swatches (CMYK needs a profile, not read) | `.aco` |
| `base16` | base16, base24 and Tinted8 schemes (YAML) | `.yaml`, `.yml` |
| `css` | custom properties: `[data-theme]` blocks (one variant each, by name), else `:root` and its `prefers-color-scheme` twin; `var()` followed | `.css` |
| `dtcg` | one Design Tokens (2025.10) file: every `color` token, aliases followed, named by its path less shared groups | `.tokens.json`, `.tokens` |
| `foot` | foot `[colors-dark]`, `[colors-light]` and the older `[colors]` (dark) | `.ini` |
| `ghostty` | Ghostty themes; they have no suffix, so name the format with `--from ghostty` | none |
| `gpl` | GIMP and Inkscape palettes | `.gpl` |
| `iterm2` | iTerm2 presets, one mode or a `(Dark)` and a `(Light)` one; sRGB and Display P3 | `.itermcolors` |
| `jetbrains` | editor schemes; what a scheme leaves out comes from the bundled Default or Darcula | `.icls` |
| `kitty` | kitty themes, named by their `## name:` line | `.conf` |
| `konsole` | Konsole colour schemes | `.colorscheme` |
| `opencode` | OpenCode themes, V1 (`defs`/`theme`) and V2 (`base` with hue ramps) | `.json` |
| `pywal` | pywal’s `colors.json` | `.json` |
| `terminal-sexy` | terminal.sexy JSON exports | `.json` |
| `vscode` | VS Code colour themes: workbench colours, `tokenColors`, `semanticTokenColors`; `include` followed inside the theme’s directory | `-color-theme.json`, `.json` |
| `warp` | Warp themes; `details` gives the kind | `.yaml`, `.yml` |
| `wezterm` | WezTerm colour scheme files, named by `[metadata]` | `.toml` |
| `windows-terminal` | every scheme of a JSON fragment or `settings.json` (comments allowed), or one scheme object; schemes of one kind are variants named by their title | `.json` |

The formats sharing a suffix (`.json`, `.toml`, `.yaml`) are told apart by their keys. Each slot serves the tags its use implies (a background `bg`,
ANSI colour 1 `red`, a `keyword` token `keyword`), so an imported theme builds and exports without hand edits. A theme
that names nothing is named after its file.

A `css` export writes a framework variable tag as its own property, unprefixed: `css--pico-primary` becomes
`--pico-primary`, while other tags keep the palette prefix (`--deus-bg`).

A swatch file (`aco`, `gpl`) whose swatches are named `bg` and `fg` reads by tag name, as relmu writes it. Any other
is a plain set of colours: it is tagged as `relmu generate --from-colors` tags one (lightness and hue; each swatch name
becomes its colour’s name, slugged, unless it equals a tag), so `relmu convert colours.gpl --to relmu` makes a palette of it.

### `relmu fix`

```text
relmu fix <theme-file|-> [--from FORMAT] [--to FORMAT] [--option KEY=VALUE]… [--output DIR] [-f|--force] [--format FORMAT] [--quiet]
```

Makes a stock scheme accessible: imports it as `convert` does, moves every colour below its tier to the nearest
lightness that passes (chroma and hue stay), lists each move the written file holds on stderr and writes the scheme
back in its own format, or in `--to`. The written file is read back and judged on the tags it holds, so a fallback
the format never writes neither fails it nor counts as a move. Nothing is written and the exit code is 4 when a tag
or pair cannot reach its tier, such as text on a mid-grey background, or a held tag still misses its tier in the
written file. A format relmu only reads (`iterm2`, `pywal`, `terminal-sexy`) needs `--to`.

```console
$ relmu fix ember-dark.colorscheme > ember-fixed.colorscheme
dark: red: L 32.8% → 78.0% for text
Colours moved to meet their tier: 1.
```

### `relmu generate`

```text
relmu generate [COLOUR | LIST | FILE] [--from-color COLOUR | --from-colors LIST|- | --from-image FILE|-] [--style STYLE] [--chroma PRESET] [--name NAME] [--output DIR] [-f|--force]
```

Makes a palette from a seed: Material’s dynamic colour scheme (through `github.com/Nadim147c/material/v3`) gives a dark
and a light variant whose surfaces, text, accent, border and error come from the scheme; its primary colours become
the tones every missing hue is generated from. Warning and success are picked by relmu: the lightness nearest the tone
and a hue from green to teal that meet their tier and keep the status colours apart under the `vision` gates, so error
serves `diff-removed` and success `diff-added`. An image seeds from the colour Material’s scorer picks among its Wu
clusters (PNG, JPEG, GIF, WebP or TIFF, read on a 128×128 grid). `--style` is a Material scheme variant: `tonal-spot` (default),
`vibrant`, `expressive`, `neutral`, `fidelity`, `content`, `monochrome`, `rainbow` or `fruit-salad`. `--chroma`
scales the tones’ chroma, so every generated hue’s, keeping the scheme’s surfaces and accent: `industrial` ×0.15,
`subtle` ×0.4, `muted` ×0.7, `normal` ×1 (default), `vibrant` ×1.4; the solver moves only lightness, so every tier
still holds. An image seed also names where it sits, the 3×3 cell of its pixels’ mean position (`top-left`, `top`, …,
`center`, …, `bottom-right`), on stderr and in the palette’s description; an image with no colourful pixel seeds
Material’s fallback `#4285f4`, which sits nowhere. The argument is sorted for you: an existing file or an image suffix
is an image, two or more colours a list, anything else one colour; the `--from-…` flags say which outright. Without
`--name` the palette is named after the image file, else after the nearest xkcd colour name (`#eab308` is Golden Rod).
On a terminal `generate` shows each variant’s colours, every tag name in its own colour on the background, and says how
to save it; piped, with `--format yaml` or into `--output` (as `<name>.yaml`) it writes the palette. Nothing is written
and the exit code is 4 if it fails a gate.

`--from-colors` keeps a set of colours exactly instead of running Material. The list is CSS colours split by commas,
spaces or newlines (`rgb(1, 2, 3)` stays whole); `-` reads it from stdin. The darkest colour is `bg` and the lightest
`fg` in the dark variant, swapped in the light one. A neutral (OKLCH chroma under the vocabulary’s `achromatic`) within
0.15 lightness of `bg` serves `bg-line`, then `bg-selection`; the other neutrals serve `fg-muted`, then `comment`,
nearest `fg` first. Each chromatic colour serves its nearest hue name (the most chromatic of a hue wins), and the most
chromatic colour of all serves `accent` and is the tone every missing hue is generated from; its bright twin sits 0.1
lightness towards `fg`. Warning and success are searched as above unless the set serves both `yellow` and `green`.
Colours are named by hue and lightness (`orange-68`, `grey-22`), so no name shadows a tag. `--style` and `--chroma` do not apply.

```console
$ relmu generate --from-colors '#1b1b1f #f7f3ea #8a8178 oklch(68% 0.16 45)' --name Ember
version: 1
name: Ember
colors:
  grey-22: '#1b1b1f'
  grey-96: '#f7f3ea'
  grey-61: '#8a8178'
  orange-68: oklch(68% 0.16 45)
  tone-bright-dark: oklch(78% 0.1371 45)
  tone-bright-light: oklch(58% 0.16 45)
variants:
  dark:
    kind: dark
    tone:
      normal: orange-68
      bright: tone-bright-dark
    colors:
      bg: {value: grey-22}
      fg: {value: grey-96}
      fg-muted: {value: grey-61}
      orange: {value: orange-68, serves: [accent]}
…
```

```console
$ relmu generate '#eab308'
Golden Rod
  dark    fg  fg-muted  accent  error  warning  success  red  orange  yellow  green  cyan  blue  purple
  light   fg  fg-muted  accent  error  warning  success  red  orange  yellow  green  cyan  blue  purple

Save it: run the same command with > mine.yaml, then relmu use mine.yaml.
$ relmu generate '#eab308' --style vibrant --name Amber > amber.yaml
$ cat amber.yaml
version: 1
name: Amber
colors:
  seed: '#eab308'
  tone-bright-dark: '#ffe9bd'
  tone-bright-light: '#7b5c00'
  tone-dark: '#ebb300'
  tone-light: '#785b00'
variants:
  dark:
…
```

### `relmu recolor`

```text
relmu recolor -p|--palette FILE (IMAGE|- | --hald LEVEL) [--variant NAME] [--method gaussian|nearest] [--sigma D] [--keep-lightness] [--output DIR] [-f|--force]
```

Recolours an image to a palette: every distinct colour the variant resolves (default: the first variant) is a target.
`gaussian` (default) gives each pixel the OKLab mean of the targets weighted by exp(−(ΔE/σ)²), `--sigma` 0.08 by
default (smaller snaps harder); `nearest` takes the closest target. `--keep-lightness` keeps each pixel’s OKLab
lightness, so a photo keeps its shading. `--hald LEVEL` (2…16) writes the same mapping as a Hald CLUT PNG of
LEVEL³×LEVEL³ pixels (red fastest, then green, then blue), which GIMP, darktable, ImageMagick (`-hald-clut`) and
ffmpeg (`haldclut`) apply; a level 8 CLUT applied by ImageMagick matches `recolor` within its interpolation. Images
are PNG, JPEG, GIF, WebP or TIFF; the PNG goes to stdout, or into `--output` as `<image>-<palette>-<variant>.png` or
`<palette>-<variant>-hald<LEVEL>.png`.

```console
$ relmu recolor --palette ember.yaml --hald 8 --output luts/
wrote luts/ember-dark-hald8.png
```

## Host config

`$XDG_CONFIG_HOME/relmu/config.yaml` names palettes by path and the targets rendered from them; a missing file means
none. A target asking for `dark` takes the variant the palette entry marks as `dark`, else the first dark variant; a
target without `variant` renders the dark and the light variant into one file (OpenCode holds both), and `variant: all` renders every variant.

`relmu build` on a listed palette writes each of its targets after the report passes: the whole `output` file, or only
the lines between `markers` inside it. A target rendering several files (JetBrains without `variant`, one `.icls` per
variant) treats `output` as a directory and writes each file at its own name inside; `markers` need one file. Nothing is written while a tag or pair stays below its tier; `--dry-run` names
the files that would change.

`relmu apply` does the same for every palette the host config lists with targets, all at once: nothing is written
when any palette fails, when two targets write the same file (two different `markers` regions of one file are fine),
or when a file relmu did not write would be replaced. It then runs the `hooks` of each target whose file changed, in
config order, each with a `--hook-timeout` (30 s); a hook sees every tag of the target’s variant as
`RELMU_<TAG>_HEX` and `RELMU_<TAG>_R`, `_G`, `_B`, plus `RELMU_PALETTE`, `RELMU_VARIANT`, `RELMU_TARGET` and
`RELMU_OUTPUT`. A failing hook exits 8 after the other hooks ran; `--no-hooks` skips them. `relmu env <palette>`
prints the same variables for a shell (`--shell sh|fish`, `--format json`).

relmu replaces a whole `output` file only when it wrote that file itself, or when the file already holds the new
content: it records a SHA-256 of every file it writes in `$XDG_STATE_HOME/relmu/written.json`. Any other existing
file, such as a theme you edited by hand or one another tool made, is left alone: on a terminal relmu lists them and
asks once, `yes` replaces them all; otherwise it exits 7 and `-f`/`--force` replaces them. A file edited while relmu
runs is never replaced. `convert --output` follows the same rule; `markers` targets only rewrite their own region. Formats: `konsole`, `jetbrains` (`.icls`), `opencode`, `dircolors` (reverse video for
coloured backgrounds, refused below `text`), `preview` (HTML), `term-svg` (a terminal window as SVG), `wallpaper` (an SVG wallpaper), `base16` and `base24` (Tinted Theming scheme YAML),
`css`, `dtcg`, the terminals `alacritty`, `foot`, `ghostty`, `kitty`, `warp`, `wezterm` and `windows-terminal`,
and the editors `neovim`, `vim`, `helix`, `zed`, `sublime` and `vscode`, the swatches `gpl` and `aco`, and the desktop formats `kde`, `gtk3`, `gtk4`, `qt`, `hyprland` and `waybar`.

Terminals write the background, foreground, cursor, selection and the 16 ANSI colours; cursor text, selected text and
the dim colours of Alacritty and foot only when the palette serves `cursor-text`, `selected-text` or `faint-<ANSI tag>`.
`alacritty`, `wezterm` (`<slug>-<variant>.toml`), `kitty` (`.conf`) and `warp` (`.yaml`) write one file per variant;
`ghostty` too, named `<Name> <Variant>` as `theme = light:…,dark:…` takes it. `foot` writes `<slug>.ini` with
`[colors-dark]` and `[colors-light]` for `include=`; `windows-terminal` writes `<slug>.json`, a fragment holding every
variant under `schemes`.

Editors map every syntax role onto their own groups: `neovim` writes `<slug>-<variant>.lua` for `colors/` (the
classic groups, every Tree-sitter capture and `@lsp.type.*` group of the vocabulary, and the 16 terminal colours),
`vim` writes `<slug>-<variant>.vim` (GUI hex plus the nearest xterm-256 index for `cterm`), `helix` writes
`<slug>-<variant>.toml` for `themes/`, `zed` writes `<slug>.json`, one theme family holding every variant, `sublime`
writes `<slug>-<variant>.sublime-color-scheme`, and `vscode` writes `<slug>-<variant>-color-theme.json` with
`tokenColors` and `semanticTokenColors` (Cursor, Windsurf and VSCodium read the same file). Keywords are bold,
comments and constants italic.

Swatches write `<slug>-<variant>.gpl` (GIMP and Inkscape) and `<slug>-<variant>.aco` (Adobe), one swatch per tag
named after it, sRGB at 8 bits (ACO scales them to 16, ×257); `build` maps an out-of-gamut colour into sRGB first
and reports it, `convert` clamps each channel.

Desktop formats write one file per variant: `kde` writes `<slug>-<variant>.colors` for
`~/.local/share/color-schemes/` (every `Colors:` group, `[WM]`; text on `fg`, inactive text `fg-muted`, links `link`,
negative, neutral and positive `error`, `warning`, `success`, selections `bg-selection`); `gtk3` writes the libadwaita
and adw-gtk3 named colours (`@define-color window_bg_color …`) for `~/.config/gtk-3.0/gtk.css`; `gtk4` writes the same
names plus libadwaita’s CSS variables (`--window-bg-color`) for `~/.config/gtk-4.0/gtk.css`; `qt` writes a qt5ct and
qt6ct colour scheme (the 21 QPalette roles, active, inactive and disabled) for `~/.config/qt6ct/colors/`; `hyprland`
writes variables (`$bg`, `$accent`, `$bg_panel`, every hue) to `source` from `hyprland.conf`; `waybar` writes
`@define-color` for every tag (`@bg-panel`) to `@import` from `style.css`. They are declared targets built into relmu
(`relmu convert --to kde`), so a user target named like one is refused.

`term-svg` writes `<slug>-<variant>.svg`: a terminal window replaying recorded `ls`, `git status`, `git diff`,
`git log --graph` and the 16-colour grid in the palette’s colours, with SGR dim from `faint-<ANSI tag>` when served.
The option `scenes` picks some of `ls`, `git-status`, `git-diff`, `git-log` and `colors`
(`--option scenes=git-diff,git-log`). [docs/images/deus-dark.svg](images/deus-dark.svg) is one.

`wallpaper` writes `<slug>-<variant>-wallpaper.svg`, the same picture for the same palette. Style `ridges` (default)
layers six hills of the palette’s hues under an `accent` sun on a `bg` sky; `bands` shows every hue, normal above and
bright below. Options `style`, `width` and `height` (pixels, 1…16384, default 3840×2160):
`relmu convert ember-dark.colorscheme --to wallpaper --option style=bands --option width=2560 --option height=1440`,
or `options:` on a host-config target.

`css` writes `<slug>.css` with every tag as `--<prefix>-<tag>`: the first variant on `:root`, the first of the other
kind under `@media (prefers-color-scheme: …)`, every variant under `[data-theme="<variant>"]` (a page toggle beats the
OS), each block with its `color-scheme`, values in `oklch()` and an sRGB hex fallback inside
`@supports not (color: oklch(0% 0 0))`. Option `prefix` (default: the palette slug; empty for `--<tag>`). `dtcg`
writes `<slug>-<variant>.tokens.json` per variant (`colorSpace: oklch` with a `hex` fallback) and, for several
variants, `<slug>.resolver.json` whose `theme` modifier switches them.

Every target shows a gamut: `css` and `dtcg` Display P3, every other format sRGB. `build` resolves the palette once per
gamut its targets show, and maps a colour outside it into it (CSS Color 4 gamut mapping) before the contrast gate, so
the gate judges the colour the app shows; the report lists each move with its OKLab ΔE under “Mapped into”. The
report starts with the sRGB theme; each wider gamut a target shows follows as its own report (`wider` in `--format json`), and
a tag below its tier there fails the build too.

```yaml
version: 1
palettes:
  ember: {path: ~/palettes/ember.yaml, dark: dark}
targets:
  - {name: konsole, palette: ember, variant: dark, format: konsole, output: ~/.local/share/konsole/Ember.colorscheme}
  - {name: opencode, palette: ember, format: opencode, output: ~/.config/opencode/themes/ember.json}
  - {name: ls, palette: ember, variant: dark, format: dircolors, output: ~/.dircolors}
  - {name: kitty, palette: ember, variant: dark, format: kitty, output: ~/.config/kitty/current-theme.conf, hooks: [[pkill, -USR1, -x, kitty]]}
  - {name: web, palette: ember, format: css, output: ~/src/site/ember.css, options: {prefix: ui}}
rings:
  daynight: [ember/dark, ember/light]
```

## Declared targets

An app relmu has no format for needs no Go code: a target file in `$XDG_CONFIG_HOME/relmu/targets/` (or `--targets
DIR` on `build` and `convert`) names the files it renders, and its `name` then works as a format in host-config targets
and in `convert --to`. Each artifact’s `template` sits beside the target file; a `.mustache` suffix selects Mustache,
any other Go `text/template`. The `file` name is a template too, so one artifact can write a file per variant; `kind:
dark` or `light` limits it to those variants. `extends` inherits another target’s artifacts, and an artifact with the
same `file` replaces the inherited one. `gamut` (`srgb` by default, inherited through `extends`) names the widest gamut
the app shows, one of `srgb`, `display-p3`, `dci-p3`, `a98-rgb`, `rec2020`, `prophoto-rgb` and `acescg`. The schema
is `schema/target-v1.json`.

```yaml
# ~/.config/relmu/targets/fuzzel.yaml
version: 1
name: fuzzel
artifacts:
  - {file: fuzzel.ini, template: fuzzel.ini.tmpl}
```

```text
[colors]
background={{.colors.bg.hex_no_hash}}ff
text={{tag "fg" | hex_no_hash}}ff
selection={{tag "accent" | darken 0.2 | hex_no_hash}}ff
```

With `{name: fuzzel, palette: ember, variant: dark, format: fuzzel, output: ~/.config/fuzzel/ember.ini}` in the host
config, `relmu build ember.yaml` writes:

```text
[colors]
background=1b1b1fff
text=f7f3eaff
selection=bb5e30ff
```

Templates see `name`, `slug`, `description`, `author`, `variant`, `variant_slug`, `kind` and `colors`, every tag
the variant resolves with its parameterless filters: the vocabulary’s, and each framework variable or extra tag its
colours serve (`{{colors.bg.hex}}` in Mustache). Go templates also get `tag`, which picks any tag through its fallback
chain, and every colour filter: `hex`, `hex_no_hash`, `hex_upper`, `rgb`, `rgba
ALPHA`, `rgb_csv` (`26,22,15`), `rgb_float`, `oklch`, `ansi256`, `alpha P`, `lighten P`, `darken P`; `title` upper-cases each word of a string. A template never reads another file, and a variable that does not resolve fails the render in either engine. The name
`relmu` is reserved for `convert --to relmu`.

## Packs

```text
relmu pack list
relmu pack check
```

A pack bundles targets, their templates, rule packs, named sets and palettes in one directory, so they are shared and
versioned together. relmu finds every directory holding a `pack.yaml` in `$XDG_CONFIG_HOME/relmu/packs/`,
`$XDG_DATA_HOME/relmu/packs/` and `.relmu/packs/` of the project, the nearest of the current directory and its parents
holding `.relmu/`; a pack name found in two places is an error naming both. Content sits in fixed subdirectories:

- `targets/` (declared targets and their templates) and `rules/` (rule packs) join `build` and `convert` beside
  `--targets` and `--rules`. Targets of every directory form one set, so `extends` reaches a target of your own or of
  another pack; a target or rule pack name declared twice is an error naming both files.
- `palettes/<name>.yaml` builds as `relmu build pack:<pack>/<name>`, and `pack:<pack>/<name>` works as a host-config
  palette `path`.
- `names/<id>.tsv` adds a named set to `relmu name` (format under `relmu name`).

`RELMU_NO_PACKS=1` turns packs off. The schema is `schema/pack-v1.json`.

```yaml
# ~/.local/share/relmu/packs/kitty-extras/pack.yaml
version: 1
name: kitty-extras
licence: MIT
homepage: https://example.org/kitty-extras
```

### `relmu pack list`

Lists each pack with its licence, contents and directory; `--quiet` prints only the names, `--format json` all of it.
With no pack it names the directories it searched.

```console
$ relmu pack list
kitty-extras (MIT)  targets 1, rules 0, names 0, palettes 1
  /home/me/.local/share/relmu/packs/kitty-extras
```

### `relmu pack check`

Loads every target, rule pack and palette of every pack, exits 6 on the first broken one, then lists the packs like
`relmu pack list`. Run it after editing a pack, before `relmu build` uses it.

## Exit codes

| Code | Meaning | Fix |
|---|---|---|
| 0 | success | — |
| 1 | unexpected error, a bug in relmu | open the pre-filled issue link it prints; after a crash, attach the file it names under `$XDG_STATE_HOME/relmu/` |
| 2 | wrong usage: an argument or flag missing, unknown or out of range | run the command with `--help` |
| 3 | a colour could not be read | the message names the position; write the colour as hex, a CSS name or a CSS function |
| 4 | the pair is below `--tier`, no lightness reaches a `--ratio`, `build` left a tag or pair below its tier, or a `convert` exporter refused a colour | pick another colour, or a lower tier or ratio; read the report’s `NO` rows |
| 5 | `check-updates` could not reach kiota.ch after 3 attempts | check the network, raise `--timeout` |
| 6 | a file is missing, unreadable or broken: palette, vocabulary, rule pack, pack, declared target or config | the message names the file and the fix |
| 7 | `build`, `apply` or `convert --output` would replace a file relmu did not write | move the file aside, or run the command again with `--force` |
| 8 | an `apply` hook failed or ran past `--hook-timeout` | run the hook by hand; the files were written, so fix it and run `relmu apply` again, or raise `--hook-timeout` |
| 130 | stopped by Ctrl-C | run the command again; a second Ctrl-C quits at once and may leave a `.<name>.*` temporary file beside a target |

From 0.3.0, a missing or broken file exits 6 instead of 2, `build` prints a summary instead of the full report and
nothing with `--quiet`, `completion` offers bash and zsh only, and `relmu packs` and `relmu packs --check` become
`relmu pack list` and `relmu pack check`.

relmu collects no telemetry: it sends nothing anywhere except the one request `check-updates` makes when you run it.

## relmu apply

```console
$ relmu apply --help
Build every palette of the host config and write all its targets.

apply builds each palette the host config ($XDG_CONFIG_HOME/relmu/config.yaml) lists with targets, renders every target, then writes them all. Nothing is written when any palette has text below its tier, when two targets would write the same file or the same marker region, or when a file relmu did not write would be replaced without --force.

After writing, apply runs the hooks of each target whose file changed, in config order. A hook sees every tag of the target’s variant as RELMU_<TAG>_HEX and RELMU_<TAG>_R, _G and _B (0–255), plus RELMU_PALETTE, RELMU_VARIANT, RELMU_TARGET and RELMU_OUTPUT. Exits 8 when a hook fails or runs past --hook-timeout; the other hooks still run.

Words used here:
  tag          A role a colour plays: bg (background), fg (text), accent, error, comment, red … Apps ask for tags, never for fixed colours, so one palette themes every app.
  variant      One complete theme inside a palette, named freely: dark, light, high-contrast … Its kind says whether it is dark or light.
  tier         The least contrast a tag must keep on every background it sits on, as a WCAG ratio and an APCA score.
  host config  $XDG_CONFIG_HOME/relmu/config.yaml: which palette goes to which app file on this machine.
  target       An app file relmu writes from a palette, such as a Konsole colour scheme or a VS Code theme.
  hook         A command the host config runs after relmu apply changed a target’s file, such as one that tells the app to reload its theme.
  rule pack    A file of rules (in CEL, a small expression language) holding the tiers, floors and gates.
  vocabulary   Every tag relmu knows, with its fallbacks, tier and the names editors use for it.
relmu glossary <word> says more.

Examples:
  # theme every app the host config lists
  relmu apply
  # say which files would change and which hooks would run, write nothing
  relmu apply --dry-run
  # replace app files relmu did not write, without asking
  relmu apply --force
  # write the files but run no hook
  relmu apply --no-hooks
  # give slow hooks a minute each
  relmu apply --hook-timeout 1m
  # with your own rule packs, targets and vocabulary
  relmu apply --rules rules/ --targets targets/ --vocabulary vocabulary.yaml

Usage:
  relmu apply [flags]

Flags:
  -n, --dry-run                render the targets and say which files would change and which hooks would run, without writing
  -f, --force                  replace target files relmu did not write, without asking
  -h, --help                   show this help
      --hook-timeout duration  stop a hook still running after this duration (default 30s)
      --no-hooks               write the targets but run none of their hooks
      --rules directory        rule pack directory (default $XDG_CONFIG_HOME/relmu/rules)
      --targets directory      declared target directory (default $XDG_CONFIG_HOME/relmu/targets)
      --vocabulary file        vocabulary file instead of the embedded one

Global flags:
  …

Documentation:
  https://github.com/damian-buho/relmu/blob/main/docs/USAGE.md#relmu-apply

Report a bug:
  https://github.com/damian-buho/relmu/issues
```

## relmu build

```console
$ relmu build --help
Resolve every tag of a palette, hold each to its contrast tier and report.

For each variant, build works out the colour of every tag (bg, fg, accent, red …): the colour that serves it, else its fallback, else one generated from the tone. It then checks that every text tag stays readable on each background it sits on, adjusting lightness where it falls short.

Prints a summary with every tag and text on background below its tier, the full report with --all, or --format json, yaml or markdown. Exits 4 when a tiered tag or a palette’s text on background stays below its tier. Rule packs in the rules directory replace the embedded ones of the same name. Use - to read the palette from stdin, example:<name> for an example palette.

When the host config ($XDG_CONFIG_HOME/relmu/config.yaml) lists the palette file, build then writes every target of it, a whole file or the region between its markers; nothing is written while anything stays below its tier.

Words used here:
  tag                 A role a colour plays: bg (background), fg (text), accent, error, comment, red … Apps ask for tags, never for fixed colours, so one palette themes every app.
  variant             One complete theme inside a palette, named freely: dark, light, high-contrast … Its kind says whether it is dark or light.
  serves              In a palette, the tags a colour fills beyond the one it is listed under: accent: {value: amber, serves: [yellow]} makes amber the yellow too.
  fallback            Where a tag no colour serves borrows its colour: info falls back to blue, then cyan, then accent.
  tone                Two palette colours, normal and bright, whose lightness and chroma every generated hue copies.
  tier                The least contrast a tag must keep on every background it sits on, as a WCAG ratio and an APCA score.
  adjustment          A change build makes to a colour so text stays readable: lighter or darker until it reaches its tier, or a little more colourful so two hues stay apart.
  text on background  A text tag and the background it sits on, which must reach a tier together, such as fg on bg-selection: selected text stays readable.
  rule pack           A file of rules (in CEL, a small expression language) holding the tiers, floors and gates.
  host config         $XDG_CONFIG_HOME/relmu/config.yaml: which palette goes to which app file on this machine.
  target              An app file relmu writes from a palette, such as a Konsole colour scheme or a VS Code theme.
  vocabulary          Every tag relmu knows, with its fallbacks, tier and the names editors use for it.
relmu glossary <word> says more.

Examples:
  # is every text of this palette readable?
  relmu build ember.yaml
  # try an example palette, no file needed
  relmu build example:beacon
  # one variant only, dark or light
  relmu build ember.yaml --variant dark
  # the full report: every tag, text on background and adjustment
  relmu build ember.yaml --all
  # say which app files would change, write nothing
  relmu build ember.yaml --dry-run
  # replace app files relmu did not write, without asking
  relmu build ember.yaml --force
  # the report as JSON, for scripts
  relmu build ember.yaml --format json
  # read the palette from a pipe
  relmu build - < ember.yaml
  # with your own rule packs, targets and vocabulary
  relmu build ember.yaml --rules rules/ --targets targets/ --vocabulary vocabulary.yaml

Usage:
  relmu build <palette.yaml> [flags]

Flags:
  -a, --all                print the full report: every tag, text on background, look-alike colour and adjustment
  -n, --dry-run            render the targets and say which files would change, without writing
      --variant variant    the variant to build: a name, dark or light (default every variant)
  -f, --force              replace target files relmu did not write, without asking
  -h, --help               show this help
      --rules directory    rule pack directory (default $XDG_CONFIG_HOME/relmu/rules)
      --targets directory  declared target directory (default $XDG_CONFIG_HOME/relmu/targets)
      --vocabulary file    vocabulary file instead of the embedded one

Global flags:
  …

Documentation:
  https://github.com/damian-buho/relmu/blob/main/docs/USAGE.md#relmu-build

Report a bug:
  https://github.com/damian-buho/relmu/issues
```

## relmu check-updates

```console
$ relmu check-updates --help
Compare this version with the latest release (one HTTPS request to kiota.ch).

Examples:
  # is a newer relmu out?
  relmu check-updates
  # only the answer, waiting up to 30 seconds on a slow line
  relmu check-updates --quiet --timeout 30s

Usage:
  relmu check-updates [flags]

Flags:
      --timeout duration  duration each request may take, such as 10s (default 10s)
  -h, --help              show this help

Global flags:
  …

Documentation:
  https://github.com/damian-buho/relmu/blob/main/docs/USAGE.md#relmu-check-updates

Report a bug:
  https://github.com/damian-buho/relmu/issues
```

## relmu color

```console
$ relmu color --help
Show a colour in every colour model, its gamut and its contrast on black and white.

A colour is any CSS colour: a hex code (#eab308), rgb(), hsl(), oklch(), color(display-p3 …) or a name (gold). Below the notations come the gamuts that hold it, its nearest names, and how readable it is as text on black and on white.

Every notation printed reads back as input. Models: hex, rgb, srgb, srgb-linear, display-p3, dci-p3, a98-rgb, prophoto-rgb, rec2020, acescg, hsl, hsv, hsi, hwb, hcg, cmy, cmyk, ryb, xyz-d65, xyz-d50, xyy, lab, lch, lab-d65, lch-d65, luv, lchuv, hsluv, hpluv, hunter-lab, oklab, oklch, okhsl, okhsv, okhwb, cam16-ucs, dlab, dlch, hct, jzazbz, jzczhz, ictcp, xyb, yiq, yuv, ycbcr-601, ycbcr-709, ycbcr-2020, ycocg, ansi256, ansi16.

Words used here:
  colour model  A way to write a colour as numbers: hex, rgb(), hsl(), oklch() and many more.
  gamut         The range of colours a screen or file format can show.
  OKLCH         A colour space where equal number steps look like equal steps: L lightness, C chroma, H hue.
  sRGB          The standard colour space of screens and the web.
relmu glossary <word> says more.

Examples:
  # a hex code in every notation
  relmu color '#eab308'
  # a CSS name, only its OKLCH notation
  relmu color gold --to oklch
  # a wide-gamut red in Material’s HCT
  relmu color 'color(display-p3 1 0 0)' --to hct
  # everything as JSON, for scripts
  relmu color 'oklch(70% 0.3 150)' --format json
  # one notation per line, tab-separated
  relmu color teal --format tsv

Usage:
  relmu color <colour> [flags]

Aliases:
  colour

Flags:
      --to model  print only this colour model, e.g. hct or display-p3
  -h, --help      show this help

Global flags:
  …

Documentation:
  https://github.com/damian-buho/relmu/blob/main/docs/USAGE.md#relmu-color

Report a bug:
  https://github.com/damian-buho/relmu/issues
```

## relmu contrast

```console
$ relmu contrast --help
Measure WCAG 2 and APCA contrast of a colour on a background.

Both say how readable text in the first colour is on the second: WCAG 2 as a ratio from 1:1 to 21:1, APCA as an Lc score. contrast then says what the pair suits and, for every use it is too faint for, the closest colour of the same hue that would do with the numbers it reaches, the closest background instead, and the closest readable pair.

Tiers are the floors of the rule packs, strictest first (WCAG ratio / APCA Lc): body 7/75, text 4.5/60, dim 3/45, legible 3/30, and the syntax-role tiers critical, structural, semantic, contextual and ambient. With --tier, contrast checks that one tier: a pair below it exits 4 and shows the colours that reach it.

Words used here:
  contrast ratio  WCAG 2’s contrast measure, from 1:1 (same colour) to 21:1 (black on white).
  APCA            Accessible Perceptual Contrast Algorithm, a newer contrast measure tuned to how people read.
  tier            The least contrast a tag must keep on every background it sits on, as a WCAG ratio and an APCA score.
  floor           The two numbers that make a tier: a WCAG ratio and an APCA Lc.
  rule pack       A file of rules (in CEL, a small expression language) holding the tiers, floors and gates.
relmu glossary <word> says more.

Examples:
  # how readable is brown text on cream?
  relmu contrast '#7a5c21' '#fcf9f0'
  # exit 4 unless gold on black suits body text
  relmu contrast gold black --tier body
  # the numbers alone, tab-separated, for scripts
  relmu contrast white '#3b82f6' --format tsv

Usage:
  relmu contrast <foreground> <background> [flags]

Flags:
      --tier tier  exit 4 unless the pair reaches this tier: body, text, dim, legible, critical, structural, semantic, contextual or ambient
  -h, --help       show this help

Global flags:
  …

Documentation:
  https://github.com/damian-buho/relmu/blob/main/docs/USAGE.md#relmu-contrast

Report a bug:
  https://github.com/damian-buho/relmu/issues
```

## relmu convert

```console
$ relmu convert --help
Convert an app’s theme to another format, colour for colour.

A format is one app’s theme file (konsole, kitty, vscode …); the list below marks the ones relmu also reads. --to relmu turns any theme into a palette you can edit, check and build.

Imports the file in the format its suffix names (or --from), keeps every colour as declared and exports it with --to; --to relmu writes a relmu palette. One output file goes to stdout; a format writing several needs --output, else convert stops with a usage error naming them before it writes anything. Colours below their tier are counted on stderr and never change the exit code; an exporter that refuses a colour exits 4. Use - with --from to read stdin.

A relmu palette (a .yaml palette, example:<name>, pack:<pack>/<palette> or --from relmu) is resolved as build does, adjustments included, so the files equal what build writes.

--templates renders a Tinted Theming template repository instead of --to: every base16 and base24 template, each file at its own path under --output.

Formats (← also read by --from), with the apps relmu use themes through them:
  aco ←
  alacritty ←         Alacritty
  base16 ←
  base24
  css ←
  dircolors           dircolors (ls colours)
  dtcg ←
  foot ←              foot
  ghostty ←           Ghostty
  gpl ←               GIMP, Inkscape
  gtk3
  gtk4
  helix               Helix
  hyprland
  jetbrains ←         JetBrains IDEs
  kde
  kitty ←             kitty
  konsole ←           Konsole
  neovim              Neovim
  opencode ←          OpenCode
  preview
  qt
  sublime             Sublime Text
  term-svg
  vim                 Vim
  vscode ←            VS Code
  wallpaper
  warp ←              Warp
  waybar
  wezterm ←           WezTerm
  windows-terminal ←
  zed                 Zed
  iterm2 ←            (read only)
  pywal ←             (read only)
  terminal-sexy ←     (read only)

Words used here:
  tier        The least contrast a tag must keep on every background it sits on, as a WCAG ratio and an APCA score.
  target      An app file relmu writes from a palette, such as a Konsole colour scheme or a VS Code theme.
  base16      A theme standard of 16 numbered colours (base00 … base0F) that hundreds of app templates read; base24 adds eight.
  palette     A relmu YAML file: named colours, and per variant which colour serves which tag.
  rule pack   A file of rules (in CEL, a small expression language) holding the tiers, floors and gates.
  vocabulary  Every tag relmu knows, with its fallbacks, tier and the names editors use for it.
  pack        A directory of add-ons relmu finds by itself: extra app formats (targets), rule packs, named sets and palettes.
  adjustment  A change build makes to a colour so text stays readable: lighter or darker until it reaches its tier, or a little more colourful so two hues stay apart.
relmu glossary <word> says more.

Examples:
  # a Konsole scheme as an OpenCode theme, on stdout
  relmu convert ember-dark.colorscheme --to opencode
  # any theme as a relmu palette to edit and build
  relmu convert ember-dark.colorscheme --to relmu > ember-copy.yaml
  # an example palette as kitty themes, one per variant
  relmu convert example:dusk --to kitty --output out/
  # from a pipe, naming the input format
  relmu convert --from konsole --to jetbrains --output out/ - < ember-dark.colorscheme
  # CSS custom properties with your own prefix
  relmu convert ember-dark.colorscheme --to css --option prefix=ember
  # into a directory, replacing files from an earlier run
  relmu convert ember-dark.colorscheme --to kitty --output out/ --force
  # every base16 template of a Tinted Theming checkout
  relmu convert ember-dark.colorscheme --templates ~/src/tinted-terminal --output out/
  # with your own targets, rule packs and vocabulary
  relmu convert ember-dark.colorscheme --to kitty --targets targets/ --rules rules/ --vocabulary vocabulary.yaml

Usage:
  relmu convert <theme-file> [flags]

Flags:
      --from format          input format (default: the one claiming the file suffix)
  -o, --output directory     directory to write the output files into, or the `file` (a path with a suffix) for a one-file format; - or none is stdout
      --to format            output format, or relmu for a palette
  -f, --force                replace output files relmu did not write, without asking
  -h, --help                 show this help
      --option key=value     format option as key=value, such as prefix=ember for css (repeatable)
      --rules directory      rule pack directory (default $XDG_CONFIG_HOME/relmu/rules)
      --targets directory    declared target directory (default $XDG_CONFIG_HOME/relmu/targets)
      --templates directory  Tinted Theming template directory to render instead of --to (base16 and base24 templates)
      --vocabulary file      vocabulary file instead of the embedded one

Global flags:
  …

Documentation:
  https://github.com/damian-buho/relmu/blob/main/docs/USAGE.md#relmu-convert

Report a bug:
  https://github.com/damian-buho/relmu/issues
```

## relmu env

```console
$ relmu env --help
Print every tag of a palette variant as shell variables.

Each tag becomes RELMU_<TAG>_HEX and RELMU_<TAG>_R, _G and _B (0–255), the tag upper-cased with every other character as _. --shell picks sh (export NAME=value) or fish (set -gx NAME value); --format json or yaml prints them as one object. Like build, env prints nothing and exits 4 when text stays below its tier. Use - to read the palette from stdin, example:<name> for an example palette.

Words used here:
  tag         A role a colour plays: bg (background), fg (text), accent, error, comment, red … Apps ask for tags, never for fixed colours, so one palette themes every app.
  variant     One complete theme inside a palette, named freely: dark, light, high-contrast … Its kind says whether it is dark or light.
  tier        The least contrast a tag must keep on every background it sits on, as a WCAG ratio and an APCA score.
  rule pack   A file of rules (in CEL, a small expression language) holding the tiers, floors and gates.
  vocabulary  Every tag relmu knows, with its fallbacks, tier and the names editors use for it.
relmu glossary <word> says more.

Examples:
  # load the first variant into this shell
  eval "$(relmu env ember.yaml)"
  # the light variant for fish, saved to source later
  relmu env ember.yaml --variant light --shell fish > ember-light.fish
  # every variable as JSON
  relmu env example:beacon --format json
  # with your own rule packs and vocabulary
  relmu env ember.yaml --rules rules/ --vocabulary vocabulary.yaml

Usage:
  relmu env <palette.yaml> [flags]

Flags:
  -h, --help             show this help
      --rules directory  rule pack directory (default $XDG_CONFIG_HOME/relmu/rules)
      --shell shell      the shell syntax: sh or fish (default sh)
      --variant variant  the variant to print: a name, dark or light (default the palette’s first)
      --vocabulary file  vocabulary file instead of the embedded one

Global flags:
  …

Documentation:
  https://github.com/damian-buho/relmu/blob/main/docs/USAGE.md#relmu-env

Report a bug:
  https://github.com/damian-buho/relmu/issues
```

## relmu example

```console
$ relmu example --help
List the example palettes relmu ships, or print one to start your own from.

Every palette command takes example:<name> wherever it takes a palette file, so the examples work with no file at hand. Dusk explains every key of the palette format in a comment; Beacon shows a high-contrast variant with raised floors.

Words used here:
  palette  A relmu YAML file: named colours, and per variant which colour serves which tag.
  variant  One complete theme inside a palette, named freely: dark, light, high-contrast … Its kind says whether it is dark or light.
  floor    The two numbers that make a tier: a WCAG ratio and an APCA Lc.
relmu glossary <word> says more.

Examples:
  # list the examples with their descriptions
  relmu example
  # copy one to edit as your own palette
  relmu example dusk > my-palette.yaml
  # check an example without saving it
  relmu build example:beacon
  # names only, one per line
  relmu example --quiet

Usage:
  relmu example [name] [flags]

Flags:
  …

Global flags:
  …

Documentation:
  https://github.com/damian-buho/relmu/blob/main/docs/USAGE.md#relmu-example

Report a bug:
  https://github.com/damian-buho/relmu/issues
```

## relmu fix

```console
$ relmu fix --help
Make an app’s theme meet every contrast tier, in its own format.

For a theme you did not make, such as one downloaded for your terminal, whose text is hard to read on its background.

Imports the file as convert does, moves each colour below its tier to the nearest lightness that passes (chroma and hue stay), prints every move to stderr and writes the theme back in its own format, or in --to. One output file goes to stdout, several need --output. --format json or yaml prints the report instead: on stderr beside the theme, or on stdout when --output writes the theme to files. Exits 4 and writes nothing when a tag or a text on its background cannot reach its tier. Use - with --from to read stdin.

--dry-run writes nothing and says which colours would move and which tags of the written file would stay below their tier; --check also exits 4 when anything would move, for CI.

Words used here:
  tier                The least contrast a tag must keep on every background it sits on, as a WCAG ratio and an APCA score.
  tag                 A role a colour plays: bg (background), fg (text), accent, error, comment, red … Apps ask for tags, never for fixed colours, so one palette themes every app.
  text on background  A text tag and the background it sits on, which must reach a tier together, such as fg on bg-selection: selected text stays readable.
  lightness           How light a colour looks, from 0 % (black) to 100 % (white).
  chroma              How colourful a colour is: 0 is grey, higher is more vivid.
  hue                 Which colour family a colour is: red, orange, yellow, green … The H of OKLCH, an angle from 0 to 360.
  target              An app file relmu writes from a palette, such as a Konsole colour scheme or a VS Code theme.
  rule pack           A file of rules (in CEL, a small expression language) holding the tiers, floors and gates.
  vocabulary          Every tag relmu knows, with its fallbacks, tier and the names editors use for it.
relmu glossary <word> says more.

Examples:
  # make a Konsole scheme readable, same format
  relmu fix ember-dark.colorscheme > ember-fixed.colorscheme
  # fix it and write a kitty theme
  relmu fix ember-dark.colorscheme --to kitty
  # from a pipe, naming the input format
  relmu fix --from konsole - < ember-dark.colorscheme
  # say which colours would move, write nothing
  relmu fix ember-dark.colorscheme --dry-run
  # fail when the theme needs a fix, for CI
  relmu fix ember-dark.colorscheme --check
  # into a directory, replacing files from an earlier run
  relmu fix ember-dark.colorscheme --to css --option prefix=ember --output out/ --force
  # with your own targets, rule packs and vocabulary
  relmu fix ember-dark.colorscheme --targets targets/ --rules rules/ --vocabulary vocabulary.yaml

Usage:
  relmu fix <theme-file> [flags]

Flags:
      --check              like --dry-run, but exit 4 when any colour would move
  -n, --dry-run            say which colours would move and which tags would stay below their tier, without writing
      --from format        input format (default: the one claiming the file suffix)
  -o, --output directory   directory to write the output files into; - or none is stdout
      --to format          output format (default: the input format)
  -f, --force              replace output files relmu did not write, without asking
  -h, --help               show this help
      --option key=value   format option as key=value, such as prefix=ember for css (repeatable)
      --rules directory    rule pack directory (default $XDG_CONFIG_HOME/relmu/rules)
      --targets directory  declared target directory (default $XDG_CONFIG_HOME/relmu/targets)
      --vocabulary file    vocabulary file instead of the embedded one

Global flags:
  …

Documentation:
  https://github.com/damian-buho/relmu/blob/main/docs/USAGE.md#relmu-fix

Report a bug:
  https://github.com/damian-buho/relmu/issues
```

## relmu fmt

```console
$ relmu fmt --help
Rewrite every colour of a palette as canonical oklch().

Rewrites each file in place and keeps comments. Palette colours are sorted by name; variant colours keep their order, because the first colour to claim a tag owns it. Use - to read stdin and write stdout.

Words used here:
  OKLCH    A colour space where equal number steps look like equal steps: L lightness, C chroma, H hue.
  tag      A role a colour plays: bg (background), fg (text), accent, error, comment, red … Apps ask for tags, never for fixed colours, so one palette themes every app.
  variant  One complete theme inside a palette, named freely: dark, light, high-contrast … Its kind says whether it is dark or light.
relmu glossary <word> says more.

Examples:
  # rewrite every colour as oklch(), in place
  relmu fmt ember.yaml
  # which files would change, writing nothing
  relmu fmt --dry-run palettes/*.yaml
  # from a pipe to stdout
  relmu fmt - < ember.yaml
  # start your own palette from an example, then tidy it
  relmu example paper > paper.yaml && relmu fmt paper.yaml

Usage:
  relmu fmt <palette.yaml>... [flags]

Flags:
  -n, --dry-run  report which files would change, write nothing
  -h, --help     show this help

Global flags:
  …

Documentation:
  https://github.com/damian-buho/relmu/blob/main/docs/USAGE.md#relmu-fmt

Report a bug:
  https://github.com/damian-buho/relmu/issues
```

## relmu generate

```console
$ relmu generate --help
Make a dark and light palette from a seed colour, a set of colours or an image.

Runs Material’s dynamic colour scheme on the seed (an image gives the colour Material’s scorer picks from it) and writes a relmu palette: surfaces, text, accent and error from the scheme, the tones every missing hue is generated from, and warning and success picked so the status colours stay apart under colour-vision simulation. The argument is a colour, a list of colours or an image file; --from-color, --from-colors and --from-image say which outright. On a terminal generate shows the palette’s colours per variant; piped, with --format yaml or into --output (as <name>.yaml) it writes the palette. Exits 4 and writes nothing when a tag or a text on its background stays below its tier. Images are PNG, JPEG, GIF, WebP or TIFF; - reads stdin.

--from-colors keeps every given colour exactly instead: the darkest and lightest are bg and fg (swapped in the light variant), neutrals close to bg serve the surface tags and the others the text tags, each chromatic colour its nearest hue name, and the most chromatic one is the accent and the tone every missing hue is generated from. The list is CSS colours split by commas, spaces or newlines; - reads it from stdin. --style and --chroma do not apply.

Styles: monochrome, neutral, tonal-spot, vibrant, expressive, fidelity, content, rainbow, fruit-salad.
Chroma presets, least chroma first: industrial, subtle, muted, normal, vibrant.

Words used here:
  seed colour               The one colour relmu generate builds a whole palette from.
  Material                  Google’s Material Design 3 colour system, which derives a whole scheme from one seed colour.
  tone                      Two palette colours, normal and bright, whose lightness and chroma every generated hue copies.
  chroma                    How colourful a colour is: 0 is grey, higher is more vivid.
  tag                       A role a colour plays: bg (background), fg (text), accent, error, comment, red … Apps ask for tags, never for fixed colours, so one palette themes every app.
  serves                    In a palette, the tags a colour fills beyond the one it is listed under: accent: {value: amber, serves: [yellow]} makes amber the yellow too.
  hue                       Which colour family a colour is: red, orange, yellow, green … The H of OKLCH, an angle from 0 to 360.
  tier                      The least contrast a tag must keep on every background it sits on, as a WCAG ratio and an APCA score.
  text on background        A text tag and the background it sits on, which must reach a tier together, such as fg on bg-selection: selected text stays readable.
  status colours            Tags that carry opposite meanings, such as error, warning and success, or added and removed lines.
  variant                   One complete theme inside a palette, named freely: dark, light, high-contrast … Its kind says whether it is dark or light.
  colour-vision deficiency  Seeing fewer colour differences than most people.
  rule pack                 A file of rules (in CEL, a small expression language) holding the tiers, floors and gates.
  vocabulary                Every tag relmu knows, with its fallbacks, tier and the names editors use for it.
relmu glossary <word> says more.

Examples:
  # a whole palette from one colour: see it, then save it
  relmu generate '#eab308' > mine.yaml
  # from your wallpaper
  relmu generate wallpaper.png
  # say outright that the argument is a colour
  relmu generate --from-color '#eab308'
  # a livelier scheme with its own name
  relmu generate --from-color '#eab308' --style vibrant --name Amber > amber.yaml
  # from your wallpaper, toned down, into a directory
  relmu generate --from-image wallpaper.png --chroma muted --output palettes/
  # keep exactly the colours you already have
  relmu generate --from-colors '#1b1b1f #f7f3ea #8a8178 oklch(68% 0.16 45)' --name Ember
  # the colour list from a pipe
  printf '#1b1b1f\n#f7f3ea\n#e07a3f\n' | relmu generate --from-colors - --name Ember
  # replace an earlier palette, with your own rule packs and vocabulary
  relmu generate --from-color teal --output palettes/ --force --rules rules/ --vocabulary vocabulary.yaml

Usage:
  relmu generate [<colour> | <colours> | <image>] [flags]

Flags:
      --from-color colour  seed colour, any CSS colour
      --from-colors list   list of CSS colours kept as given; - reads stdin
      --from-image image   seed image (PNG, JPEG, GIF, WebP or TIFF); - reads stdin
  -o, --output directory   directory to write the output files into; - or none is stdout
      --chroma preset      chroma preset every generated hue takes from the tones (default normal)
  -f, --force              replace output files relmu did not write, without asking
  -h, --help               show this help
      --name name          palette name (default: the image file name, else the nearest colour name)
      --rules directory    rule pack directory (default $XDG_CONFIG_HOME/relmu/rules)
      --style style        Material scheme style (default tonal-spot)
      --vocabulary file    vocabulary file instead of the embedded one

Global flags:
  …

Documentation:
  https://github.com/damian-buho/relmu/blob/main/docs/USAGE.md#relmu-generate

Report a bug:
  https://github.com/damian-buho/relmu/issues
```

## relmu glossary

```console
$ relmu glossary --help
Explain the colour and relmu words the help and reports use.

With no term, every entry. A term matches its name or another spelling (lc finds APCA, cvd finds colour-vision deficiency); relmu help <term> does the same.

Examples:
  # every entry
  relmu glossary
  # what tier and tone mean
  relmu glossary tier tone
  # the same through help, by another spelling
  relmu help lc
  # every entry as JSON, for other tools
  relmu glossary --format json

Usage:
  relmu glossary [term]... [flags]

Flags:
  …

Global flags:
  …

Documentation:
  https://github.com/damian-buho/relmu/blob/main/docs/USAGE.md#relmu-glossary

Report a bug:
  https://github.com/damian-buho/relmu/issues
```

## relmu gradient

```console
$ relmu gradient --help
Print evenly spaced stops between two colours.

Both ends are included. --space picks the path: oklch (default) keeps the colourfulness by turning round the hue circle, oklab goes straight and may pass near grey, srgb blends the raw numbers as old CSS gradients did.

Words used here:
  OKLCH  A colour space where equal number steps look like equal steps: L lightness, C chroma, H hue.
  sRGB   The standard colour space of screens and the web.
relmu glossary <word> says more.

Examples:
  # five stops from black to gold
  relmu gradient black gold --steps 5
  # a straight path, no turn round the hue circle
  relmu gradient red cyan --space oklab
  # only the colours, one per line
  relmu gradient '#0c0e12' '#93a3c8' --steps 4 --quiet

Usage:
  relmu gradient <from> <to> [flags]

Flags:
      --steps int    number of stops, 2 or more (default 5)
  -h, --help         show this help
      --space space  interpolation space: srgb, oklab or oklch (default oklch)

Global flags:
  …

Documentation:
  https://github.com/damian-buho/relmu/blob/main/docs/USAGE.md#relmu-gradient

Report a bug:
  https://github.com/damian-buho/relmu/issues
```

## relmu harmony

```console
$ relmu harmony --help
Build a colour wheel or a harmonic scheme from one colour.

OKLCH is the default wheel, with perceptually even hue steps. RYB follows the painter’s wheel, where red’s complement is green. Munsell is offered only when a named set called munsell is installed in your user names or a pack; its entries must be ordered around the hue circle. Omit --scheme to print 24 steps of 15 degrees; choose a scheme to print its colours.

Words used here:
  OKLCH      A colour space where equal number steps look like equal steps: L lightness, C chroma, H hue.
  named set  A list of colour names with their colours (CSS, X11, xkcd, ISCC–NBS, Tailwind …).
  hue wheel  The 360° circle of hues cut into 24 steps of 15°, tagged h000, h015 … h345, for apps that ask for a hue by angle.
  pack       A directory of add-ons relmu finds by itself: extra app formats (targets), rule packs, named sets and palettes.
relmu glossary <word> says more.

Examples:
  # 24 OKLCH hues around gold
  relmu harmony gold
  # a painter’s triadic scheme
  relmu harmony red --wheel ryb --scheme triadic
  # 24 painter hues around red
  relmu harmony red --wheel ryb

Usage:
  relmu harmony <colour> [flags]

Flags:
      --scheme complementary|split-complementary|analogous|triadic|square|rectangle|monochromatic  harmonic scheme; omit to print the 24-step wheel
      --wheel oklch|ryb|munsell                                                                    colour wheel: oklch (default), ryb, or munsell when its named set is installed (default oklch)
  -h, --help                                                                                       show this help

Global flags:
  …

Documentation:
  https://github.com/damian-buho/relmu/blob/main/docs/USAGE.md#relmu-harmony

Report a bug:
  https://github.com/damian-buho/relmu/issues
```

## relmu inspect

```console
$ relmu inspect --help
Describe every colour of a palette and sum up each variant.

Each declared colour gets its passport, the facts relmu color prints (in full with --format json). Each variant then shows the widest gamut its tags need, its two closest hue names and whether its status tags (error, warning, success) stay apart under colour-vision simulation.

Words used here:
  gamut                     The range of colours a screen or file format can show.
  hue                       Which colour family a colour is: red, orange, yellow, green … The H of OKLCH, an angle from 0 to 360.
  tag                       A role a colour plays: bg (background), fg (text), accent, error, comment, red … Apps ask for tags, never for fixed colours, so one palette themes every app.
  variant                   One complete theme inside a palette, named freely: dark, light, high-contrast … Its kind says whether it is dark or light.
  colour-vision deficiency  Seeing fewer colour differences than most people.
  rule pack                 A file of rules (in CEL, a small expression language) holding the tiers, floors and gates.
  vocabulary                Every tag relmu knows, with its fallbacks, tier and the names editors use for it.
relmu glossary <word> says more.

Examples:
  # every colour’s passport and a summary per variant
  relmu inspect ember.yaml
  # an example palette, no file needed
  relmu inspect example:meadow
  # the full passports as JSON
  relmu inspect ember.yaml --format json
  # with your own rule packs and vocabulary
  relmu inspect ember.yaml --rules rules/ --vocabulary vocabulary.yaml

Usage:
  relmu inspect <palette.yaml> [flags]

Flags:
  -h, --help             show this help
      --rules directory  rule pack directory (default $XDG_CONFIG_HOME/relmu/rules)
      --vocabulary file  vocabulary file instead of the embedded one

Global flags:
  …

Documentation:
  https://github.com/damian-buho/relmu/blob/main/docs/USAGE.md#relmu-inspect

Report a bug:
  https://github.com/damian-buho/relmu/issues
```

## relmu mix

```console
$ relmu mix --help
Mix two colours like CSS color-mix().

--amount is the share of the second colour. --space picks the path between them: oklab (default) looks even to the eye, oklch keeps the colourfulness by turning round the hue circle, srgb mixes the raw red, green and blue numbers as old CSS did and dulls the middle.

Words used here:
  mix    Blending two colours: mix(a, b, 20) is 20 % of b in a.
  OKLCH  A colour space where equal number steps look like equal steps: L lightness, C chroma, H hue.
  sRGB   The standard colour space of screens and the web.
relmu glossary <word> says more.

Examples:
  # 60 % white into gold: a pastel gold
  relmu mix gold white --amount 60
  # red and blue the way old CSS mixed them
  relmu mix red blue --space srgb
  # keep the colourfulness through the middle
  relmu mix red blue --space oklch

Usage:
  relmu mix <colour> <colour> [flags]

Flags:
      --amount percent  percent of the second colour, 0 to 100 (default 50)
      --space space     interpolation space: srgb, oklab or oklch (default oklab)
  -h, --help            show this help

Global flags:
  …

Documentation:
  https://github.com/damian-buho/relmu/blob/main/docs/USAGE.md#relmu-mix

Report a bug:
  https://github.com/damian-buho/relmu/issues
```

## relmu name

```console
$ relmu name --help
Name a colour: hue name, wheel step, nearest entry of each named set and of a palette.

Each name says how close it is, from the same to the eye (ΔE00 under 1, CIEDE2000) to far off; --format json gives the numbers. Named sets are the built-in ones (CSS, X11, xkcd, ISCC–NBS, Tailwind …), *.tsv files in $XDG_DATA_HOME/relmu/names and every pack’s names directory. With --palette, the nearest tag of each variant: which role of your palette the colour is closest to.

Words used here:
  hue         Which colour family a colour is: red, orange, yellow, green … The H of OKLCH, an angle from 0 to 360.
  hue wheel   The 360° circle of hues cut into 24 steps of 15°, tagged h000, h015 … h345, for apps that ask for a hue by angle.
  named set   A list of colour names with their colours (CSS, X11, xkcd, ISCC–NBS, Tailwind …).
  ΔE          How different two colours look.
  pack        A directory of add-ons relmu finds by itself: extra app formats (targets), rule packs, named sets and palettes.
  tag         A role a colour plays: bg (background), fg (text), accent, error, comment, red … Apps ask for tags, never for fixed colours, so one palette themes every app.
  variant     One complete theme inside a palette, named freely: dark, light, high-contrast … Its kind says whether it is dark or light.
  vocabulary  Every tag relmu knows, with its fallbacks, tier and the names editors use for it.
relmu glossary <word> says more.

Examples:
  # hue name, wheel step and the nearest name of every set
  relmu name '#eab308'
  # only the xkcd and CSS names
  relmu name gold --set xkcd --set css
  # the nearest tag of a palette, dark variant only
  relmu name '#e0a030' --palette ember.yaml --variant dark
  # against an example palette
  relmu name '#3b82f6' --palette example:dusk
  # with your own vocabulary of tags
  relmu name teal --palette ember.yaml --vocabulary vocabulary.yaml

Usage:
  relmu name <colour> [flags]

Flags:
      --palette file     also the nearest tag of this palette file
      --set set          only this named set; repeat for more
  -h, --help             show this help
      --variant variant  only this palette variant
      --vocabulary file  vocabulary file instead of the embedded one

Global flags:
  …

Documentation:
  https://github.com/damian-buho/relmu/blob/main/docs/USAGE.md#relmu-name

Report a bug:
  https://github.com/damian-buho/relmu/issues
```

## relmu notices

```console
$ relmu notices --help
Print the licences and notices of the code and data relmu ships.

Examples:
  # save every licence and attribution to a file
  relmu notices > notices.txt

Usage:
  relmu notices [flags]

Flags:
  …

Global flags:
  …

Documentation:
  https://github.com/damian-buho/relmu/blob/main/docs/USAGE.md#relmu-notices

Report a bug:
  https://github.com/damian-buho/relmu/issues
```

## relmu pack

```console
$ relmu pack --help
List and check the packs relmu finds.

A pack is a directory of add-ons that relmu finds by itself, like a plugin: app formats, rules, colour names and palettes someone shares.

A pack is a directory with a pack.yaml; its targets and rules subdirectories join build and convert, its names subdirectory adds named sets (*.tsv) to relmu name, and a palette in its palettes subdirectory builds as pack:<pack>/<palette>. Packs are searched in $XDG_CONFIG_HOME/relmu/packs, $XDG_DATA_HOME/relmu/packs and .relmu/packs of the nearest directory up holding .relmu; a name found twice is an error. RELMU_NO_PACKS=1 turns packs off.

Words used here:
  pack       A directory of add-ons relmu finds by itself: extra app formats (targets), rule packs, named sets and palettes.
  target     An app file relmu writes from a palette, such as a Konsole colour scheme or a VS Code theme.
  rule pack  A file of rules (in CEL, a small expression language) holding the tiers, floors and gates.
  named set  A list of colour names with their colours (CSS, X11, xkcd, ISCC–NBS, Tailwind …).
  palette    A relmu YAML file: named colours, and per variant which colour serves which tag.
relmu glossary <word> says more.

Examples:
  # which packs relmu finds, and where
  relmu pack list
  # load everything they hold, failing on the first broken file
  relmu pack check

Usage:
  relmu pack <command> [flags]

Commands:
  check  Load every target, rule pack and palette of every pack, failing on the first broken one
  list   List the packs relmu finds and where each comes from

Flags:
  …

Global flags:
  …

Documentation:
  https://github.com/damian-buho/relmu/blob/main/docs/USAGE.md#relmu-pack

Report a bug:
  https://github.com/damian-buho/relmu/issues

Run relmu pack <command> --help for a command’s flags.
```

## relmu pack check

```console
$ relmu pack check --help
Load every target, rule pack and palette of every pack, failing on the first broken one.

Examples:
  # load every pack’s targets, rule packs, named sets and palettes
  relmu pack check
  # log each file as it is read
  relmu pack check --verbose

Usage:
  relmu pack check [flags]

Flags:
  …

Global flags:
  …

Documentation:
  https://github.com/damian-buho/relmu/blob/main/docs/USAGE.md#relmu-pack-check

Report a bug:
  https://github.com/damian-buho/relmu/issues
```

## relmu pack list

```console
$ relmu pack list --help
List the packs relmu finds and where each comes from.

Examples:
  # every pack with its licence and contents
  relmu pack list
  # the same as JSON, for scripts
  relmu pack list --format json
  # pack names only
  relmu pack list --quiet

Usage:
  relmu pack list [flags]

Flags:
  …

Global flags:
  …

Documentation:
  https://github.com/damian-buho/relmu/blob/main/docs/USAGE.md#relmu-pack-list

Report a bug:
  https://github.com/damian-buho/relmu/issues
```

## relmu recolor

```console
$ relmu recolor --help
Recolour an image to a palette, or write the mapping as a Hald CLUT.

Every colour of the palette variant is a destination. The gaussian method gives each pixel the OKLab mean of the destinations weighted by exp(−(ΔE/sigma)²), a soft blend; nearest snaps it to the closest destination, for hard flat colours. --keep-lightness keeps each pixel’s lightness, so shading survives. --hald writes the same mapping as a Hald CLUT PNG (level n: n² steps per channel) that GIMP, darktable, ImageMagick and ffmpeg apply. Images are PNG, JPEG, GIF, WebP or TIFF; the result is a PNG on stdout, or in --output as <image>-<palette>-<variant>.png.

Words used here:
  palette     A relmu YAML file: named colours, and per variant which colour serves which tag.
  variant     One complete theme inside a palette, named freely: dark, light, high-contrast … Its kind says whether it is dark or light.
  Hald CLUT   An image that encodes a colour mapping.
  OKLCH       A colour space where equal number steps look like equal steps: L lightness, C chroma, H hue.
  ΔE          How different two colours look.
  lightness   How light a colour looks, from 0 % (black) to 100 % (white).
  hue         Which colour family a colour is: red, orange, yellow, green … The H of OKLCH, an angle from 0 to 360.
  chroma      How colourful a colour is: 0 is grey, higher is more vivid.
  rule pack   A file of rules (in CEL, a small expression language) holding the tiers, floors and gates.
  vocabulary  Every tag relmu knows, with its fallbacks, tier and the names editors use for it.
relmu glossary <word> says more.

Examples:
  # recolour a wallpaper to a palette
  relmu recolor --palette ember.yaml wallpaper.png > ember-wallpaper.png
  # flat colours: each pixel snaps to the nearest one of the light variant
  relmu recolor --palette ember.yaml --variant light --method nearest wallpaper.png --output out/
  # keep the shading, change only the colours
  relmu recolor --palette example:dusk --keep-lightness wallpaper.png > dusk-wallpaper.png
  # a softer blend, replacing an earlier result
  relmu recolor -p ember.yaml --sigma 0.15 wallpaper.png --output out/ --force
  # the same mapping as a Hald CLUT for GIMP, darktable or ffmpeg
  relmu recolor --palette ember.yaml --hald 8 --output luts/
  # with your own rule packs and vocabulary
  relmu recolor -p ember.yaml --rules rules/ --vocabulary vocabulary.yaml --hald 4 > lut.png

Usage:
  relmu recolor --palette <palette.yaml> (<image> | --hald <level>) [flags]

Flags:
      --hald level        write a Hald CLUT of this level (2…16) instead of recolouring an image
  -o, --output directory  directory to write the output files into; - or none is stdout
  -p, --palette file      palette file whose colours the image takes
  -f, --force             replace output files relmu did not write, without asking
  -h, --help              show this help
      --keep-lightness    keep each pixel’s lightness and map only its hue and chroma
      --method method     method: gaussian or nearest (default gaussian)
      --rules directory   rule pack directory (default $XDG_CONFIG_HOME/relmu/rules)
      --sigma distance    gaussian width as an OKLab distance (default 0.08)
      --variant variant   palette variant (default: the first)
      --vocabulary file   vocabulary file instead of the embedded one

Global flags:
  …

Documentation:
  https://github.com/damian-buho/relmu/blob/main/docs/USAGE.md#relmu-recolor

Report a bug:
  https://github.com/damian-buho/relmu/issues
```

## relmu scale

```console
$ relmu scale --help
Build a 100…900 lightness ramp, or steps reaching contrast ratios on a background.

The ramp is nine shades of one colour, 100 the lightest and 900 the darkest, as design systems such as Tailwind name them; the hue stays, and chroma shrinks where a screen cannot show the shade. With --on, relmu finds instead the shade that reaches each contrast ratio on that background, for text that must stay readable.

Words used here:
  lightness       How light a colour looks, from 0 % (black) to 100 % (white).
  hue             Which colour family a colour is: red, orange, yellow, green … The H of OKLCH, an angle from 0 to 360.
  chroma          How colourful a colour is: 0 is grey, higher is more vivid.
  contrast ratio  WCAG 2’s contrast measure, from 1:1 (same colour) to 21:1 (black on white).
relmu glossary <word> says more.

Examples:
  # nine shades of orange
  relmu scale orange
  # the blues readable on white at 3, 4.5 and 7 to 1
  relmu scale '#3b82f6' --on white --ratio 3 --ratio 4.5 --ratio 7
  # the default ratios on a dark background
  relmu scale teal --on '#0c0e12'

Usage:
  relmu scale <colour> [flags]

Flags:
      --on background  background colour the steps must contrast with
      --ratio ratio    WCAG ratio a step must reach on --on (repeatable; default 3, 4.5, 7)
  -h, --help           show this help

Global flags:
  …

Documentation:
  https://github.com/damian-buho/relmu/blob/main/docs/USAGE.md#relmu-scale

Report a bug:
  https://github.com/damian-buho/relmu/issues
```

## relmu spectrum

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

## relmu use

```console
$ relmu use --help
Theme your apps with a palette and switch them to it.

use writes every variant of the palette as each app’s theme files, in the place the app reads them, and adds the palette and those targets to the host config, so a later relmu build rewrites them. Every target the host config already lists for the palette is rewritten too, keeping all its apps on the same theme; --for picks the apps added and switched. An example or pack palette is first copied to $XDG_CONFIG_HOME/relmu/palettes/ for you to edit; your own file stays where it is.

Then it switches each app to the first variant, or to --variant; apps that follow the system’s light or dark setting get both. Switching edits the app’s own config, so use asks once on a terminal; --yes switches without asking, --dry-run shows every change and makes none. Without --for, use offers the apps it finds on this machine, in table order (terminals, editors, graphics, shells), marking the ones with no config directory yet.

Words used here:
  palette      A relmu YAML file: named colours, and per variant which colour serves which tag.
  variant      One complete theme inside a palette, named freely: dark, light, high-contrast … Its kind says whether it is dark or light.
  pack         A directory of add-ons relmu finds by itself: extra app formats (targets), rule packs, named sets and palettes.
  host config  $XDG_CONFIG_HOME/relmu/config.yaml: which palette goes to which app file on this machine.
  target       An app file relmu writes from a palette, such as a Konsole colour scheme or a VS Code theme.
  rule pack    A file of rules (in CEL, a small expression language) holding the tiers, floors and gates.
  vocabulary   Every tag relmu knows, with its fallbacks, tier and the names editors use for it.
relmu glossary <word> says more.

Examples:
  # theme kitty and Zed with your palette
  relmu use ember.yaml --for kitty,zed --yes
  # theme every app found here
  relmu use example:dusk --for all --yes
  # start from an example: copied to edit, then used
  relmu use example:dusk --for ghostty --yes
  # switch to the light variant
  relmu use ember.yaml --for kitty --variant light --yes
  # show what would change, change nothing
  relmu use ember.yaml --for kitty,zed --dry-run
  # replace theme files relmu did not write
  relmu use ember.yaml --for kitty --yes --force
  # with your own rule packs, targets and vocabulary
  relmu use ember.yaml --for kitty --yes --rules rules/ --targets targets/ --vocabulary vocabulary.yaml

Usage:
  relmu use <palette> [flags]

Flags:
  -n, --dry-run            say what would be written and switched, change nothing
      --for apps           the apps to add and switch, comma-separated, or all for every app found here (default: ask among the apps found)
  -f, --force              replace theme files relmu did not write, without asking
  -h, --help               show this help
      --rules directory    rule pack directory (default $XDG_CONFIG_HOME/relmu/rules)
      --targets directory  declared target directory (default $XDG_CONFIG_HOME/relmu/targets)
      --variant variant    the variant apps switch to (default: the first)
      --vocabulary file    vocabulary file instead of the embedded one
  -y, --yes                switch the apps without asking

Global flags:
  …

Documentation:
  https://github.com/damian-buho/relmu/blob/main/docs/USAGE.md#relmu-use

Report a bug:
  https://github.com/damian-buho/relmu/issues
```
