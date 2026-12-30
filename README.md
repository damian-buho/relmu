<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
pf-cli-managed: yes
-->

[Español](docs/es/README.md) · [Українська](docs/uk/README.md)

# relmu

relmu (Mapudungun for “rainbow”) keeps a colour scheme as one semantic palette and writes it as every app’s theme: terminals, editors, desktops and CSS, each text colour held to WCAG 2 and APCA contrast in dark and light variants. It converts themes between formats, shows a colour in over 40 models, and its colour maths is a set of Go packages.

[![Stand with Ukraine](https://raw.githubusercontent.com/vshymanskyy/StandWithUkraine/main/badges/StandWithUkraine.svg)](https://damian-buho.github.io/support-ukraine/) [![Projectfile inside](https://badges.kiota.ch/static/v1?label=projectfile&message=inside&labelColor=0d0d0d&color=8c6723&style=flat-square)](https://projectfile.org) [![License](https://badges.kiota.ch/static/v1?label=license&message=MIT%20OR%20Apache-2.0&color=1e5913&style=flat-square)](LICENSE) [![PRs welcome](https://badges.kiota.ch/static/v1?label=PRs&message=welcome&color=1e5913&style=flat-square)](CONTRIBUTING.md) [![REUSE compliance](https://api.reuse.software/badge/codeberg.org/damian-buho/relmu)](https://api.reuse.software/info/codeberg.org/damian-buho/relmu)

![Project status](https://badges.kiota.ch/static/v1?label=status&message=maintained&color=1d63ed&style=flat-square) [![Last commit on kiota.ch](https://badges.kiota.ch/gitea/last-commit/damian-buho/relmu?gitea_url=https://kiota.ch&label=last%20commit%20on%20kiota.ch&style=flat-square)](https://kiota.ch/damian-buho/relmu) [![Last commit on Codeberg](https://badges.kiota.ch/gitea/last-commit/damian-buho/relmu?gitea_url=https://codeberg.org&label=last%20commit%20on%20Codeberg&style=flat-square)](https://codeberg.org/damian-buho/relmu) [![Last commit on GitHub](https://badges.kiota.ch/github/last-commit/damian-buho/relmu?label=last%20commit%20on%20GitHub&style=flat-square)](https://github.com/damian-buho/relmu)

[![Publish pipeline on GitHub](https://github.com/damian-buho/relmu/actions/workflows/published.yaml/badge.svg?style=flat-square)](https://github.com/damian-buho/relmu/actions) [![Vulnerability audit on GitHub](https://github.com/damian-buho/relmu/actions/workflows/audited.yaml/badge.svg?style=flat-square)](https://github.com/damian-buho/relmu/actions) [![Dependency freshness on GitHub](https://github.com/damian-buho/relmu/actions/workflows/check-outdated.yaml/badge.svg?style=flat-square)](https://github.com/damian-buho/relmu/actions) [![Analysis sweep on GitHub](https://github.com/damian-buho/relmu/actions/workflows/analyzed.yaml/badge.svg?style=flat-square)](https://github.com/damian-buho/relmu/actions)

[![Publish pipeline on kiota.ch](https://kiota.ch/damian-buho/relmu/badges/workflows/published.yaml/badge.svg?style=flat-square)](https://kiota.ch/damian-buho/relmu/actions) [![Vulnerability audit on kiota.ch](https://kiota.ch/damian-buho/relmu/badges/workflows/audited.yaml/badge.svg?style=flat-square)](https://kiota.ch/damian-buho/relmu/actions) [![Dependency freshness on kiota.ch](https://kiota.ch/damian-buho/relmu/badges/workflows/check-outdated.yaml/badge.svg?style=flat-square)](https://kiota.ch/damian-buho/relmu/actions) [![Analysis sweep on kiota.ch](https://kiota.ch/damian-buho/relmu/badges/workflows/analyzed.yaml/badge.svg?style=flat-square)](https://kiota.ch/damian-buho/relmu/actions)

## What this provides

- **Executable** `relmu` — command `relmu`

## Installation

### Go toolchain

Install with the Go toolchain:

```sh
go install kiota.ch/damian-buho/relmu/app/cmd/relmu@latest
```

Then run `relmu --help`.

### Prebuilt binary

Download the prebuilt binary for your platform from GitHub Releases:

```sh
mkdir -p ~/.local/bin
curl --fail --location --output ~/.local/bin/relmu https://github.com/damian-buho/relmu/releases/latest/download/relmu-$(uname -s | tr A-Z a-z)-$(uname -m)
chmod +x ~/.local/bin/relmu
~/.local/bin/relmu --help
```

Published for: `linux/amd64`, `linux/arm64`, `linux/riscv64`

To uninstall, delete that one file: `rm ~/.local/bin/relmu`.

## Usage

### relmu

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

Examples and every command’s help are in [Usage](docs/USAGE.md).

## Building

Clone the repository and run `make` — every build step, target and entry point is in [Building](docs/BUILD.md).

## Documentation

- [Glossary](docs/how-to/glossary.md)
- [Go packages](docs/how-to/go-packages.md)

## Policies

- [How to contribute](CONTRIBUTING.md)
- [Security policy](SECURITY.md)
- [Getting support](SUPPORT.md)
- [Code of Conduct](CODE_OF_CONDUCT.md)
- [AI and LLM Policy](AI_POLICY.md)

## Links

- [Projectfile Specification](https://projectfile.org)

## License

This project is licensed under MIT OR Apache-2.0 — see the [LICENSE](LICENSE) file for details.
