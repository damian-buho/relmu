<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu mix

```console
$ relmu mix --help
Mezcla dos colores como color-mix() de CSS.

--amount es la proporción del segundo color. --space elige el camino entre ellos: oklab (por defecto) se ve uniforme al ojo, oklch conserva la coloración girando por el círculo de tonos, srgb mezcla los números crudos de rojo, verde y azul como hacía el CSS antiguo y apaga el medio.

Palabras usadas aquí:
  mix    Mezclar dos colores: mix(a, b, 20) es 20 % de b en a.
  OKLCH  Un espacio de color donde pasos numéricos iguales parecen pasos iguales: L luminosidad, C croma, H tono.
  sRGB   El espacio de color estándar de las pantallas y la web.
relmu glossary <word> dice más.

Ejemplos:
  # 60 % de blanco en oro: un oro pastel
  relmu mix gold white --amount 60
  # rojo y azul como los mezclaba el CSS antiguo
  relmu mix red blue --space srgb
  # conserva la coloración por el medio
  relmu mix red blue --space oklch

Uso:
  relmu mix <colour> <colour> [flags]

Opciones:
      --amount porcentaje  porcentaje del segundo color, de 0 a 100 (por defecto 50)
      --space espacio      espacio de interpolación: srgb, oklab u oklch (por defecto oklab)
  -h, --help               muestra esta ayuda

Opciones globales:
  …

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md#relmu-mix

Informar de un error:
  https://github.com/damian-buho/relmu/issues
```
