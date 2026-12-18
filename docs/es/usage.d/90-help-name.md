<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu name

```console
$ relmu name --help
Nombra un color: nombre del tono, paso de la rueda, entrada más cercana de cada conjunto con nombre y de una paleta.

Cada nombre dice cuán cerca está, desde igual al ojo (ΔE00 por debajo de 1, CIEDE2000) hasta lejano; --format json da los números. Los conjuntos con nombre son los integrados (CSS, X11, xkcd, ISCC–NBS, Tailwind …), archivos *.tsv en $XDG_DATA_HOME/relmu/names y el directorio names de cada paquete. Con --palette, la etiqueta más cercana de cada variante: a qué papel de tu paleta se parece más el color.

Palabras usadas aquí:
  hue         A qué familia de color pertenece un color: red, orange, yellow, green … La H de OKLCH, un ángulo de 0 a 360.
  hue wheel   El círculo de 360° de tonos cortado en 24 pasos de 15°, etiquetados h000, h015 … h345, para aplicaciones que piden un tono por ángulo.
  named set   Una lista de nombres de colores con sus colores (CSS, X11, xkcd, ISCC–NBS, Tailwind …).
  ΔE          Cuán diferentes se ven dos colores.
  pack        Un directorio de complementos que relmu encuentra por sí mismo: formatos extra de aplicaciones (destinos), paquetes de reglas, conjuntos con nombre y paletas.
  tag         Un papel que juega un color: bg (fondo), fg (texto), accent, error, comment, red … Las aplicaciones piden etiquetas, nunca colores fijos, así que una paleta tematiza cada aplicación.
  variant     Un tema completo dentro de una paleta, con nombre libre: dark, light, high-contrast … Su tipo dice si es oscuro o claro.
  vocabulary  Cada etiqueta que relmu conoce, con sus alternativas, su nivel y los nombres que usan los editores para ella.
relmu glossary <word> dice más.

Ejemplos:
  # nombre de tono, paso de rueda y el nombre más cercano de cada conjunto
  relmu name '#eab308'
  # solo los nombres de xkcd y CSS
  relmu name gold --set xkcd --set css
  # la etiqueta más cercana de una paleta, solo la variante oscura
  relmu name '#e0a030' --palette ember.yaml --variant dark
  # contra una paleta de ejemplo
  relmu name '#3b82f6' --palette example:dusk
  # con tu propio vocabulario de etiquetas
  relmu name teal --palette ember.yaml --vocabulary vocabulary.yaml

Uso:
  relmu name <colour> [flags]

Opciones:
      --palette file        también la etiqueta más cercana de esta paleta file
      --set set             solo este conjunto con nombre set; repítelo para más
  -h, --help                muestra esta ayuda
      --variant variant     solo esta variante variant de la paleta
      --vocabulary archivo  archivo de vocabulario en lugar del integrado

Opciones globales:
  …

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md#relmu-name

Informar de un error:
  https://github.com/damian-buho/relmu/issues
```
