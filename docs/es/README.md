<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
pf-cli-managed: yes
-->

<!-- textlint-disable terminology,common-misspellings -->

[English](../../README.md) · [Українська](../uk/README.md)

# relmu

relmu (“arcoíris” en mapudungun) es un conjunto de herramientas de color escrito en Go. Sus paquetes analizan y formatean colores de CSS, convierten entre OKLCH, OKLab y sRGB, mezclan como color-mix() de CSS, llevan los colores a sRGB con el mapeo de gama de CSS Color 4, miden el contraste WCAG 2 y APCA frente a niveles con nombre y construyen rampas de luminosidad, rampas por contraste objetivo y degradados. La orden relmu ofrece la misma matemática en la línea de órdenes.

[![Stand with Ukraine](https://raw.githubusercontent.com/vshymanskyy/StandWithUkraine/main/badges/StandWithUkraine.svg)](https://damian-buho.github.io/support-ukraine/) [![Projectfile inside](https://badges.kiota.ch/static/v1?label=projectfile&message=inside&labelColor=0d0d0d&color=8c6723&style=flat-square)](https://projectfile.org) [![License](https://badges.kiota.ch/static/v1?label=license&message=MIT%20OR%20Apache-2.0&color=1e5913&style=flat-square)](../../LICENSE) [![PRs welcome](https://badges.kiota.ch/static/v1?label=PRs&message=welcome&color=1e5913&style=flat-square)](CONTRIBUTING.md) [![REUSE compliance](https://api.reuse.software/badge/codeberg.org/damian-buho/relmu)](https://api.reuse.software/info/codeberg.org/damian-buho/relmu)

![Project status](https://badges.kiota.ch/static/v1?label=status&message=experimental&color=1d63ed&style=flat-square) [![Last commit on kiota.ch](https://badges.kiota.ch/gitea/last-commit/damian-buho/relmu?gitea_url=https://kiota.ch&label=last%20commit%20on%20kiota.ch&style=flat-square)](https://kiota.ch/damian-buho/relmu) [![Last commit on Codeberg](https://badges.kiota.ch/gitea/last-commit/damian-buho/relmu?gitea_url=https://codeberg.org&label=last%20commit%20on%20Codeberg&style=flat-square)](https://codeberg.org/damian-buho/relmu) [![Last commit on GitHub](https://badges.kiota.ch/github/last-commit/damian-buho/relmu?label=last%20commit%20on%20GitHub&style=flat-square)](https://github.com/damian-buho/relmu)

[![Publish pipeline on GitHub](https://github.com/damian-buho/relmu/actions/workflows/published.yaml/badge.svg?style=flat-square)](https://github.com/damian-buho/relmu/actions) [![Vulnerability audit on GitHub](https://github.com/damian-buho/relmu/actions/workflows/audited.yaml/badge.svg?style=flat-square)](https://github.com/damian-buho/relmu/actions) [![Dependency freshness on GitHub](https://github.com/damian-buho/relmu/actions/workflows/check-outdated.yaml/badge.svg?style=flat-square)](https://github.com/damian-buho/relmu/actions) [![Analysis sweep on GitHub](https://github.com/damian-buho/relmu/actions/workflows/analyzed.yaml/badge.svg?style=flat-square)](https://github.com/damian-buho/relmu/actions)

[![Publish pipeline on kiota.ch](https://kiota.ch/damian-buho/relmu/badges/workflows/published.yaml/badge.svg?style=flat-square)](https://kiota.ch/damian-buho/relmu/actions) [![Vulnerability audit on kiota.ch](https://kiota.ch/damian-buho/relmu/badges/workflows/audited.yaml/badge.svg?style=flat-square)](https://kiota.ch/damian-buho/relmu/actions) [![Dependency freshness on kiota.ch](https://kiota.ch/damian-buho/relmu/badges/workflows/check-outdated.yaml/badge.svg?style=flat-square)](https://kiota.ch/damian-buho/relmu/actions) [![Analysis sweep on kiota.ch](https://kiota.ch/damian-buho/relmu/badges/workflows/analyzed.yaml/badge.svg?style=flat-square)](https://kiota.ch/damian-buho/relmu/actions)

## Qué entrega este proyecto

- **Ejecutable** `relmu` — comando `relmu`

## Instalación

### Herramientas de Go

Instala con las herramientas de Go:

```sh
go install kiota.ch/damian-buho/relmu/cmd/relmu@latest
```

Después, ejecuta `relmu --help`.

### Binario precompilado

Descarga el binario precompilado para tu plataforma desde las versiones de GitHub:

```sh
mkdir -p ~/.local/bin
curl --fail --location --output ~/.local/bin/relmu https://github.com/damian-buho/relmu/releases/latest/download/relmu-$(uname -s | tr A-Z a-z)-$(uname -m)
chmod +x ~/.local/bin/relmu
~/.local/bin/relmu --help
```

Publicado para: `linux/amd64`, `linux/arm64`, `linux/riscv64`

Para desinstalarlo, borra ese único archivo: `rm ~/.local/bin/relmu`.

## Compilación

Clona el repositorio y ejecuta `make`: cada paso de compilación, destino y punto de entrada está en [Compilación](BUILD.md).

## Documentación

- [Use relmu](../how-to/cli.md)

## Políticas

- [Cómo contribuir](CONTRIBUTING.md)
- [Política de seguridad](SECURITY.md)
- [Cómo obtener ayuda](SUPPORT.md)
- [Código de conducta](CODE_OF_CONDUCT.md)
- [Política sobre IA y LLM](AI_POLICY.md)

## Enlaces

- [Especificación de Projectfile](https://projectfile.org)

## Licencia

Este proyecto se publica bajo la licencia MIT OR Apache-2.0 — consulta el archivo [LICENSE](../../LICENSE) para más detalles.

<!-- textlint-enable -->
