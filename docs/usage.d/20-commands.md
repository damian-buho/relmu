<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# Commands and common flags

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
