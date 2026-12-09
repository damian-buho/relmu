<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
pf-cli-managed: yes
-->

[Español](docs/es/README.md) · [Українська](docs/uk/README.md)

# relmu

relmu (Mapudungun for “rainbow”) is a colour toolkit written in Go. Its packages parse and format CSS colours, convert between OKLCH, OKLab and sRGB, mix like CSS color-mix(), bring colours into sRGB by the CSS Color 4 gamut mapping, measure WCAG 2 and APCA contrast against named tiers, and build lightness ramps, contrast-targeted ramps and gradients. The relmu command puts the same maths on the command line.

[![Stand with Ukraine](https://raw.githubusercontent.com/vshymanskyy/StandWithUkraine/main/badges/StandWithUkraine.svg)](https://damian-buho.github.io/support-ukraine/) [![Projectfile inside](https://badges.kiota.ch/static/v1?label=projectfile&message=inside&labelColor=0d0d0d&color=8c6723&style=flat-square)](https://projectfile.org) [![License](https://badges.kiota.ch/static/v1?label=license&message=MIT%20OR%20Apache-2.0&color=1e5913&style=flat-square)](LICENSE) [![PRs welcome](https://badges.kiota.ch/static/v1?label=PRs&message=welcome&color=1e5913&style=flat-square)](CONTRIBUTING.md) [![REUSE compliance](https://api.reuse.software/badge/codeberg.org/damian-buho/relmu)](https://api.reuse.software/info/codeberg.org/damian-buho/relmu)

![Project status](https://badges.kiota.ch/static/v1?label=status&message=experimental&color=1d63ed&style=flat-square) [![Last commit on kiota.ch](https://badges.kiota.ch/gitea/last-commit/damian-buho/relmu?gitea_url=https://kiota.ch&label=last%20commit%20on%20kiota.ch&style=flat-square)](https://kiota.ch/damian-buho/relmu) [![Last commit on Codeberg](https://badges.kiota.ch/gitea/last-commit/damian-buho/relmu?gitea_url=https://codeberg.org&label=last%20commit%20on%20Codeberg&style=flat-square)](https://codeberg.org/damian-buho/relmu) [![Last commit on GitHub](https://badges.kiota.ch/github/last-commit/damian-buho/relmu?label=last%20commit%20on%20GitHub&style=flat-square)](https://github.com/damian-buho/relmu)

[![Publish pipeline on GitHub](https://github.com/damian-buho/relmu/actions/workflows/published.yaml/badge.svg?style=flat-square)](https://github.com/damian-buho/relmu/actions) [![Vulnerability audit on GitHub](https://github.com/damian-buho/relmu/actions/workflows/audited.yaml/badge.svg?style=flat-square)](https://github.com/damian-buho/relmu/actions) [![Dependency freshness on GitHub](https://github.com/damian-buho/relmu/actions/workflows/check-outdated.yaml/badge.svg?style=flat-square)](https://github.com/damian-buho/relmu/actions) [![Analysis sweep on GitHub](https://github.com/damian-buho/relmu/actions/workflows/analyzed.yaml/badge.svg?style=flat-square)](https://github.com/damian-buho/relmu/actions)

[![Publish pipeline on kiota.ch](https://kiota.ch/damian-buho/relmu/badges/workflows/published.yaml/badge.svg?style=flat-square)](https://kiota.ch/damian-buho/relmu/actions) [![Vulnerability audit on kiota.ch](https://kiota.ch/damian-buho/relmu/badges/workflows/audited.yaml/badge.svg?style=flat-square)](https://kiota.ch/damian-buho/relmu/actions) [![Dependency freshness on kiota.ch](https://kiota.ch/damian-buho/relmu/badges/workflows/check-outdated.yaml/badge.svg?style=flat-square)](https://kiota.ch/damian-buho/relmu/actions) [![Analysis sweep on kiota.ch](https://kiota.ch/damian-buho/relmu/badges/workflows/analyzed.yaml/badge.svg?style=flat-square)](https://kiota.ch/damian-buho/relmu/actions)

## What this provides

- **Executable** `relmu` — command `relmu`

## Installation

### Go toolchain

Install with the Go toolchain:

```sh
go install kiota.ch/damian-buho/relmu/cmd/relmu@latest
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

## Building

Clone the repository and run `make` — every build step, target and entry point is in [Building](docs/BUILD.md).

## Documentation

- [Use relmu](docs/how-to/cli.md)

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
