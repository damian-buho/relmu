<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu name

```console
$ relmu name --help
Nombra un color: nombre del tono, paso de la rueda, entrada más cercana de cada conjunto con nombre y de una paleta.

Each name says how close it is, from the same to the eye (ΔE00 under 1, CIEDE2000) to far off; --format json gives the numbers. Named sets are the built-in ones (CSS, X11, xkcd, ISCC–NBS, Tailwind …), *.tsv files in $XDG_DATA_HOME/relmu/names and every pack’s names directory. With --palette, the nearest tag of each variant: which role of your palette the colour is closest to.

Words used here:
  hue         Which colour family a colour is: red, orange, yellow, green … The H of OKLCH, an angle from 0 to 360.
  hue wheel   The 360° circle of hues cut into 24 steps of 15°, tagged h000, h015 … h345, for apps that ask for a hue by angle.
  named set   A list of colour names with their colours (CSS, X11, xkcd, ISCC–NBS, Tailwind …).
  ΔE          How different two colours look.
  pack        A directory of add-ons relmu finds by itself: extra app formats (targets), rule packs, named sets and palettes.
  tag         A role a colour plays: bg (background), fg (text), accent, error, comment, red … Apps ask for tags, never for fixed colours, so one palette themes every app.
  variant     One complete theme inside a palette, named freely: dark, light, high-contrast … Its kind says whether it is dark or light.
  vocabulary  Every tag relmu knows, with its fallbacks, tier and the names editors use for it.
relmu glossary <word> says more.

Ejemplos:
  # hue name, wheel step and the nearest name of every set
  relmu name '#eab308'
  # only the xkcd and CSS names
  relmu name gold --set xkcd --set css
  # the nearest tag of a palette, dark variant only
  relmu name '#e0a030' --palette ember.yaml --variant dark
  # against an example palette
  relmu name '#3b82f6' --palette example:dusk
  # with your own vocabulary of tags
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
