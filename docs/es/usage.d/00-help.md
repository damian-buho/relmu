<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu

```console
$ relmu --help
One palette for every app’s theme, every text readable.

Keep your colours in one palette file that says what each colour is for (background, text, accent, error …). build checks every text stays readable on its background; use writes each app’s theme from the palette and switches the app to it. Single colours have their own commands: relmu color, contrast, mix, scale and more.

New here? relmu example lists palettes to try, relmu glossary explains every colour word.

Ejemplos:
  # is every text of an example palette readable?
  relmu build example:dusk
  # theme kitty with it and switch kitty to it
  relmu use example:dusk --for kitty --yes
  # make your own palette from one colour
  relmu generate '#eab308' > mine.yaml
  # is this text readable on this background, and if not, what is?
  relmu contrast '#999' white

Uso:
  relmu <comando> [opciones]

Comandos de color:
  color     Muestra un color en todos los modelos de color, su gamut y su contraste sobre negro y blanco
  contrast  Mide el contraste WCAG 2 y APCA de un color sobre un fondo
  gradient  Imprime puntos equidistantes entre dos colores
  mix       Mezcla dos colores como color-mix() de CSS
  name      Nombra un color: nombre del tono, paso de la rueda, entrada más cercana de cada conjunto con nombre y de una paleta
  scale     Crea una rampa de luminosidad 100…900, o pasos que alcancen ratios de contraste sobre un fondo
  spectrum  Imprime el espectro visible: el color, la frecuencia y la energía del fotón de cada longitud de onda

Comandos de paleta:
  apply     Build every palette of the host config and write all its targets
  build     Resuelve cada etiqueta de una paleta, exige a cada una su nivel de contraste e informa
  convert   Convierte el tema de una aplicación a otro formato, color por color
  env       Print every tag of a palette variant as shell variables
  example   List the example palettes relmu ships, or print one to start your own from
  fix       Hace que el tema de una aplicación cumpla cada nivel de contraste, en su propio formato
  fmt       Reescribe cada color de una paleta como oklch() canónico
  generate  Make a dark and light palette from a seed colour, a set of colours or an image
  inspect   Describe cada color de una paleta y resume cada variante
  pack      Lista y comprueba los paquetes que relmu encuentra
  recolor   Recolour an image to a palette, or write the mapping as a Hald CLUT
  use       Theme your apps with a palette and switch them to it

Comandos de la herramienta:
  check-updates  Compara esta versión con la última versión publicada (una solicitud HTTPS a kiota.ch)
  completion     Print the tab-completion script for bash, zsh or fish
  glossary       Explain the colour and relmu words the help and reports use
  help           Show the help of relmu or of one command, or explain a word
  notices        Print the licences and notices of the code and data relmu ships

Opciones:
      --format human|json|yaml|markdown|tsv  output format: human for a terminal, json or yaml for scripts, markdown for documents, tsv for one tab-separated record per line (por defecto human)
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
