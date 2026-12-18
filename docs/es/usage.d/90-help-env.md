<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu env

```console
$ relmu env --help
Imprime cada etiqueta de una variante de paleta como variables de shell.

Cada etiqueta se convierte en RELMU_<TAG>_HEX y RELMU_<TAG>_R, _G y _B (0–255), la etiqueta en mayúsculas y cada carácter no alfanumérico como _. --shell elige sh (export NAME=value) o fish (set -gx NAME value); --format json o yaml los imprime como un solo objeto. Como build, env no imprime nada y sale con 4 cuando el texto queda por debajo de su nivel. Usa - para leer la paleta de stdin, example:<name> para una paleta de ejemplo.

Palabras usadas aquí:
  tag         Un papel que juega un color: bg (fondo), fg (texto), accent, error, comment, red … Las aplicaciones piden etiquetas, nunca colores fijos, así que una paleta tematiza cada aplicación.
  variant     Un tema completo dentro de una paleta, con nombre libre: dark, light, high-contrast … Su tipo dice si es oscuro o claro.
  tier        El contraste mínimo que una etiqueta debe mantener en cada fondo en el que se apoya, como ratio WCAG y puntuación APCA.
  rule pack   Un archivo de reglas (en CEL, un pequeño lenguaje de expresiones) que contiene los niveles, los mínimos y las condiciones.
  vocabulary  Cada etiqueta que relmu conoce, con sus alternativas, su nivel y los nombres que usan los editores para ella.
relmu glossary <word> dice más.

Ejemplos:
  # carga la primera variante en esta shell
  eval "$(relmu env ember.yaml)"
  # la variante clara para fish, guardada para cargarla después
  relmu env ember.yaml --variant light --shell fish > ember-light.fish
  # cada variable como JSON
  relmu env example:beacon --format json
  # con tus propios paquetes de reglas y vocabulario
  relmu env ember.yaml --rules rules/ --vocabulary vocabulary.yaml

Uso:
  relmu env <palette.yaml> [flags]

Opciones:
  -h, --help                muestra esta ayuda
      --rules directorio    directorio de paquetes de reglas (por defecto $XDG_CONFIG_HOME/relmu/rules)
      --shell shell         la sintaxis de shell: sh o fish (por defecto sh)
      --variant variant     la variant a imprimir: un nombre, dark o light (por defecto la primera de la paleta)
      --vocabulary archivo  archivo de vocabulario en lugar del integrado

Opciones globales:
  …

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md#relmu-env

Informar de un error:
  https://github.com/damian-buho/relmu/issues
```
