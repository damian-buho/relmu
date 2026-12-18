<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# Palettes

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
