<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu contrast

```console
$ relmu contrast --help
Mide el contraste WCAG 2 y APCA de un color sobre un fondo.

Ambas dicen cuán legible es el texto del primer color sobre el segundo: WCAG 2 como ratio de 1:1 a 21:1, APCA como puntuación Lc. contrast dice entonces para qué sirve el par y, para cada uso para el que es demasiado tenue, el color más cercano del mismo tono que serviría con los números que alcanza, el fondo más cercano en su lugar y el par legible más cercano.

Los niveles son los mínimos de los paquetes de reglas, del más estricto al más laxo (ratio WCAG / Lc APCA): body 7/75, text 4.5/60, dim 3/45, legible 3/30, y los niveles de rol sintáctico critical, structural, semantic, contextual y ambient. Con --tier, contrast comprueba ese único nivel: un par por debajo sale con 4 y muestra los colores que lo alcanzan.

Palabras usadas aquí:
  contrast ratio  La medida de contraste de WCAG 2, de 1:1 (mismo color) a 21:1 (negro sobre blanco).
  APCA            Accessible Perceptual Contrast Algorithm, una medida de contraste más nueva ajustada a cómo leen las personas.
  tier            El contraste mínimo que una etiqueta debe mantener en cada fondo en el que se apoya, como ratio WCAG y puntuación APCA.
  floor           Los dos números que forman un nivel: un ratio WCAG y un Lc de APCA.
  rule pack       Un archivo de reglas (en CEL, un pequeño lenguaje de expresiones) que contiene los niveles, los mínimos y las condiciones.
relmu glossary <word> dice más.

Ejemplos:
  # ¿qué tan legible es texto marrón sobre crema?
  relmu contrast '#7a5c21' '#fcf9f0'
  # sale con 4 salvo que gold sobre black sirva para texto de cuerpo
  relmu contrast gold black --tier body
  # solo los números, separados por tabulaciones, para scripts
  relmu contrast white '#3b82f6' --format tsv

Uso:
  relmu contrast <foreground> <background> [flags]

Opciones:
      --tier tier  sale con 4 a menos que el par alcance este tier: body, text, dim, legible, critical, structural, semantic, contextual o ambient
  -h, --help       muestra esta ayuda

Opciones globales:
  …

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md#relmu-contrast

Informar de un error:
  https://github.com/damian-buho/relmu/issues
```
