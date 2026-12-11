<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu fmt

```console
$ relmu fmt --help
Reescribe cada color de una paleta como oklch() canónico.

Reescribe cada archivo en su sitio y conserva los comentarios. Los colores de la paleta se ordenan por nombre; los colores de variante conservan su orden, porque el primer color que reclama una etiqueta se queda con ella. Usa - para leer stdin y escribir en stdout.

Words used here:
  OKLCH    A colour space where equal number steps look like equal steps: L lightness, C chroma, H hue.
  tag      A role a colour plays: bg (background), fg (text), accent, error, comment, red … Apps ask for tags, never for fixed colours, so one palette themes every app.
  variant  One complete theme inside a palette, named freely: dark, light, high-contrast … Its kind says whether it is dark or light.
relmu glossary <word> says more.

Ejemplos:
  # rewrite every colour as oklch(), in place
  relmu fmt ember.yaml
  # which files would change, writing nothing
  relmu fmt --dry-run palettes/*.yaml
  # from a pipe to stdout
  relmu fmt - < ember.yaml
  # start your own palette from an example, then tidy it
  relmu example paper > paper.yaml && relmu fmt paper.yaml

Uso:
  relmu fmt <palette.yaml>... [flags]

Opciones:
  -n, --dry-run  informa de qué archivos cambiarían, sin escribir nada
  -h, --help     muestra esta ayuda

Opciones globales:
  …

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md#relmu-fmt

Informar de un error:
  https://github.com/damian-buho/relmu/issues
```
