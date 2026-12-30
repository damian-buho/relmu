<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu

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
