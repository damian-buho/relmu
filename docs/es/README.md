<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
pf-cli-managed: yes
-->

<!-- textlint-disable terminology,common-misspellings -->

[English](../../README.md) · [Українська](../uk/README.md)

# relmu

relmu (“arcoíris” en mapudungun) guarda un esquema de color como una paleta semántica y lo escribe como tema de cada app: terminales, editores, escritorios y CSS, con cada color de texto conforme a WCAG 2 y APCA en variantes oscura y clara. Convierte temas entre formatos, muestra un color en más de 40 modelos y su matemática está en paquetes Go.

[![Stand with Ukraine](https://raw.githubusercontent.com/vshymanskyy/StandWithUkraine/main/badges/StandWithUkraine.svg)](https://damian-buho.github.io/support-ukraine/) [![Projectfile inside](https://badges.kiota.ch/static/v1?label=projectfile&message=inside&labelColor=0d0d0d&color=8c6723&style=flat-square)](https://projectfile.org) [![License](https://badges.kiota.ch/static/v1?label=license&message=MIT%20OR%20Apache-2.0&color=1e5913&style=flat-square)](../../LICENSE) [![PRs welcome](https://badges.kiota.ch/static/v1?label=PRs&message=welcome&color=1e5913&style=flat-square)](CONTRIBUTING.md) [![REUSE compliance](https://api.reuse.software/badge/codeberg.org/damian-buho/relmu)](https://api.reuse.software/info/codeberg.org/damian-buho/relmu)

![Project status](https://badges.kiota.ch/static/v1?label=status&message=maintained&color=1d63ed&style=flat-square) [![Last commit on kiota.ch](https://badges.kiota.ch/gitea/last-commit/damian-buho/relmu?gitea_url=https://kiota.ch&label=last%20commit%20on%20kiota.ch&style=flat-square)](https://kiota.ch/damian-buho/relmu) [![Last commit on Codeberg](https://badges.kiota.ch/gitea/last-commit/damian-buho/relmu?gitea_url=https://codeberg.org&label=last%20commit%20on%20Codeberg&style=flat-square)](https://codeberg.org/damian-buho/relmu) [![Last commit on GitHub](https://badges.kiota.ch/github/last-commit/damian-buho/relmu?label=last%20commit%20on%20GitHub&style=flat-square)](https://github.com/damian-buho/relmu)

[![Publish pipeline on GitHub](https://github.com/damian-buho/relmu/actions/workflows/published.yaml/badge.svg?style=flat-square)](https://github.com/damian-buho/relmu/actions) [![Vulnerability audit on GitHub](https://github.com/damian-buho/relmu/actions/workflows/audited.yaml/badge.svg?style=flat-square)](https://github.com/damian-buho/relmu/actions) [![Dependency freshness on GitHub](https://github.com/damian-buho/relmu/actions/workflows/check-outdated.yaml/badge.svg?style=flat-square)](https://github.com/damian-buho/relmu/actions) [![Analysis sweep on GitHub](https://github.com/damian-buho/relmu/actions/workflows/analyzed.yaml/badge.svg?style=flat-square)](https://github.com/damian-buho/relmu/actions)

[![Publish pipeline on kiota.ch](https://kiota.ch/damian-buho/relmu/badges/workflows/published.yaml/badge.svg?style=flat-square)](https://kiota.ch/damian-buho/relmu/actions) [![Vulnerability audit on kiota.ch](https://kiota.ch/damian-buho/relmu/badges/workflows/audited.yaml/badge.svg?style=flat-square)](https://kiota.ch/damian-buho/relmu/actions) [![Dependency freshness on kiota.ch](https://kiota.ch/damian-buho/relmu/badges/workflows/check-outdated.yaml/badge.svg?style=flat-square)](https://kiota.ch/damian-buho/relmu/actions) [![Analysis sweep on kiota.ch](https://kiota.ch/damian-buho/relmu/badges/workflows/analyzed.yaml/badge.svg?style=flat-square)](https://kiota.ch/damian-buho/relmu/actions)

## Qué entrega este proyecto

- **Ejecutable** `relmu` — comando `relmu`

## Instalación

### Herramientas de Go

Instala con las herramientas de Go:

```sh
go install kiota.ch/damian-buho/relmu/app/cmd/relmu@latest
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

## Uso

### relmu

```console
$ relmu --help
Una paleta para el tema de cada aplicación, cada texto legible.

Guarda tus colores en un archivo de paleta que diga para qué sirve cada color (fondo, texto, acento, error …). build comprueba que cada texto siga siendo legible sobre su fondo; use escribe el tema de cada aplicación desde la paleta y cambia la aplicación a él. Los colores sueltos tienen sus propios comandos: relmu color, contrast, mix, scale y más.

¿Nuevo aquí? relmu example lista paletas para probar, relmu glossary explica cada palabra de color.

Ejemplos:
  # ¿es legible cada texto de una paleta de ejemplo?
  relmu build example:dusk
  # tematiza kitty con ella y cambia kitty a ella
  relmu use example:dusk --for kitty --yes
  # crea tu propia paleta desde un color
  relmu generate '#eab308' > mine.yaml
  # ¿es legible este texto sobre este fondo y, si no, qué lo es?
  relmu contrast '#999' white

Uso:
  relmu <comando> [opciones]

Comandos de color:
  color     Muestra un color en todos los modelos de color, su gamut y su contraste sobre negro y blanco
  contrast  Mide el contraste WCAG 2 y APCA de un color sobre un fondo
  gradient  Imprime puntos equidistantes entre dos colores
  harmony   Crea una rueda de color o un esquema armónico a partir de un color
  mix       Mezcla dos colores como color-mix() de CSS
  name      Nombra un color: nombre del tono, paso de la rueda, entrada más cercana de cada conjunto con nombre y de una paleta
  scale     Crea una rampa de luminosidad 100…900, o pasos que alcancen ratios de contraste sobre un fondo
  spectrum  Imprime el espectro visible: el color, la frecuencia y la energía del fotón de cada longitud de onda

Comandos de paleta:
  apply     Construye cada paleta de la configuración del host y escribe todos sus destinos
  build     Resuelve cada etiqueta de una paleta, exige a cada una su nivel de contraste e informa
  convert   Convierte el tema de una aplicación a otro formato, color por color
  env       Imprime cada etiqueta de una variante de paleta como variables de shell
  example   Lista las paletas de ejemplo que incluye relmu, o imprime una para empezar la tuya
  fix       Hace que el tema de una aplicación cumpla cada nivel de contraste, en su propio formato
  fmt       Reescribe cada color de una paleta como oklch() canónico
  generate  Crea una paleta oscura y clara a partir de un color semilla, un conjunto de colores o una imagen
  inspect   Describe cada color de una paleta y resume cada variante
  pack      Lista y comprueba los paquetes que relmu encuentra
  recolor   Recolorea una imagen con una paleta, o escribe la transformación como Hald CLUT
  use       Tematiza tus aplicaciones con una paleta y cámbialas a ella

Comandos de la herramienta:
  check-updates  Compara esta versión con la última versión publicada (una solicitud HTTPS a kiota.ch)
  completion     Imprime el script de autocompletado para bash, zsh o fish
  glossary       Explica las palabras de color y de relmu que usan la ayuda y los informes
  help           Muestra la ayuda de relmu o de un comando, o explica una palabra
  notices        Imprime las licencias y avisos del código y los datos que incluye relmu

Opciones:
      --format human|json|yaml|markdown|tsv  formato de salida: human para una terminal, json o yaml para scripts, markdown para documentos, tsv para un registro separado por tabulaciones por línea (por defecto human)
  -q, --quiet                                imprime solo el resultado esencial
      --color auto|always|never              cuándo colorear la salida (por defecto auto)
  -h, --help                                 muestra esta ayuda
      --no-input                             nunca pregunta; falla cuando falta un argumento
  -v, --verbose                              registra cada decisión y cada archivo leído en stderr
  -V, --version                              imprime la versión y sale

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md

Informar de un error:
  https://github.com/damian-buho/relmu/issues

Ejecuta relmu <comando> --help para ver las opciones de un comando.
```

Los ejemplos y la ayuda de cada comando están en [Uso](USAGE.md).

## Compilación

Clona el repositorio y ejecuta `make`: cada paso de compilación, destino y punto de entrada está en [Compilación](BUILD.md).

## Documentación

- [Glossary](../how-to/glossary.md)
- [Go packages](../how-to/go-packages.md)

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
