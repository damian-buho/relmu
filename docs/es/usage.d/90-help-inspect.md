<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu inspect

```console
$ relmu inspect --help
Describe cada color de una paleta y resume cada variante.

Cada color declarado recibe su pasaporte, los datos que imprime relmu color (completos con --format json). Cada variante muestra luego el gamut más amplio que necesitan sus etiquetas, sus dos nombres de tono más cercanos y si sus etiquetas de estado (error, warning, success) se mantienen separadas bajo simulación de visión del color.

Palabras usadas aquí:
  gamut                     El rango de colores que una pantalla o un formato de archivo puede mostrar.
  hue                       A qué familia de color pertenece un color: red, orange, yellow, green … La H de OKLCH, un ángulo de 0 a 360.
  tag                       Un papel que juega un color: bg (fondo), fg (texto), accent, error, comment, red … Las aplicaciones piden etiquetas, nunca colores fijos, así que una paleta tematiza cada aplicación.
  variant                   Un tema completo dentro de una paleta, con nombre libre: dark, light, high-contrast … Su tipo dice si es oscuro o claro.
  colour-vision deficiency  Ver menos diferencias de color que la mayoría.
  rule pack                 Un archivo de reglas (en CEL, un pequeño lenguaje de expresiones) que contiene los niveles, los mínimos y las condiciones.
  vocabulary                Cada etiqueta que relmu conoce, con sus alternativas, su nivel y los nombres que usan los editores para ella.
relmu glossary <word> dice más.

Ejemplos:
  # el pasaporte de cada color y un resumen por variante
  relmu inspect ember.yaml
  # una paleta de ejemplo, sin necesidad de archivo
  relmu inspect example:meadow
  # los pasaportes completos como JSON
  relmu inspect ember.yaml --format json
  # con tus propios paquetes de reglas y vocabulario
  relmu inspect ember.yaml --rules rules/ --vocabulary vocabulary.yaml

Uso:
  relmu inspect <palette.yaml> [flags]

Opciones:
  -h, --help                muestra esta ayuda
      --rules directorio    directorio de paquetes de reglas (por defecto $XDG_CONFIG_HOME/relmu/rules)
      --vocabulary archivo  archivo de vocabulario en lugar del integrado

Opciones globales:
  …

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md#relmu-inspect

Informar de un error:
  https://github.com/damian-buho/relmu/issues
```
