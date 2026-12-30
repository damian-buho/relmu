<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# Comandos y opciones comunes

La salida de los ejemplos de abajo está en inglés; el programa la imprime en el idioma del usuario (`LANG=es`).

| Comando | Qué hace |
|---|---|
| `relmu color` | muestra un color en todas las notaciones, su gamut y su contraste sobre negro y blanco |
| `relmu contrast` | mide el contraste WCAG 2 y APCA de un color sobre un fondo |
| `relmu gradient` | imprime puntos equidistantes entre dos colores |
| `relmu harmony` | crea una rueda de color o un esquema armónico a partir de un color |
| `relmu mix` | mezcla dos colores como `color-mix()` de CSS |
| `relmu scale` | crea una rampa de luminosidad 100…900, o pasos que alcancen ratios de contraste sobre un fondo |
| `relmu build` | resuelve cada etiqueta de una paleta, exige a cada una su nivel de contraste e imprime un informe |
| `relmu fmt` | reescribe cada color de una paleta como `oklch()` canónico |
| `relmu convert` | convierte el tema de una aplicación a otro formato, o a una paleta, color por color |
| `relmu packs` | lista los paquetes que relmu encuentra y de dónde viene cada uno |
| `relmu check-updates` | compara esta versión con la última versión publicada (una solicitud HTTPS a kiota.ch) |
| `relmu completion` | imprime un script de autocompletado para bash, zsh, fish o PowerShell |

Opciones que acepta todo comando:

- `--json`: JSON con sangría en lugar de texto, para scripts. Por defecto: texto.
- `--color auto|always|never`: muestras de color en truecolor junto a los colores. `auto` (el valor por defecto) las
  imprime solo en un terminal, y nunca si `NO_COLOR`, `RELMU_NO_COLOR` o `TERM=dumb` están definidos; `FORCE_COLOR` las
  activa.
- `-q`, `--quiet`: solo el resultado esencial, un valor por línea.
- `-v`, `--verbose`: registra cada decisión en stderr. No se puede combinar con `--quiet`.
- `-h`, `--help`; `-V`, `--version`.

Los mensajes siguen `LANGUAGE`, `LC_ALL`, `LC_MESSAGES` o `LANG`: inglés, español y ucraniano van incluidos en el
binario.
