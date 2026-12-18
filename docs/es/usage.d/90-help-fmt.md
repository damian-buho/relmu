<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu fmt

```console
$ relmu fmt --help
Reescribe cada color de una paleta como oklch() canónico.

Reescribe cada archivo en su sitio y conserva los comentarios. Los colores de la paleta se ordenan por nombre; los colores de variante conservan su orden, porque el primer color que reclama una etiqueta se queda con ella. Usa - para leer stdin y escribir en stdout.

Palabras usadas aquí:
  OKLCH    Un espacio de color donde pasos numéricos iguales parecen pasos iguales: L luminosidad, C croma, H tono.
  tag      Un papel que juega un color: bg (fondo), fg (texto), accent, error, comment, red … Las aplicaciones piden etiquetas, nunca colores fijos, así que una paleta tematiza cada aplicación.
  variant  Un tema completo dentro de una paleta, con nombre libre: dark, light, high-contrast … Su tipo dice si es oscuro o claro.
relmu glossary <word> dice más.

Ejemplos:
  # reescribe cada color como oklch(), en el lugar
  relmu fmt ember.yaml
  # qué archivos cambiarían, sin escribir nada
  relmu fmt --dry-run palettes/*.yaml
  # de una tubería a stdout
  relmu fmt - < ember.yaml
  # empieza tu propia paleta desde un ejemplo y luego ordénala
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
