<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu gradient

```console
$ relmu gradient --help
Imprime puntos equidistantes entre dos colores.

Ambos extremos se incluyen. --space elige el camino: oklch (por defecto) conserva la coloración girando por el círculo de tonos, oklab va recto y puede pasar cerca del gris, srgb mezcla los números crudos como hacían los degradados CSS antiguos.

Palabras usadas aquí:
  OKLCH  Un espacio de color donde pasos numéricos iguales parecen pasos iguales: L luminosidad, C croma, H tono.
  sRGB   El espacio de color estándar de las pantallas y la web.
relmu glossary <word> dice más.

Ejemplos:
  # cinco puntos de negro a oro
  relmu gradient black gold --steps 5
  # un camino recto, sin giro por el círculo de tonos
  relmu gradient red cyan --space oklab
  # solo los colores, uno por línea
  relmu gradient '#0c0e12' '#93a3c8' --steps 4 --quiet

Uso:
  relmu gradient <from> <to> [flags]

Opciones:
      --steps int      número de puntos, 2 o más (por defecto 5)
  -h, --help           muestra esta ayuda
      --space espacio  espacio de interpolación: srgb, oklab u oklch (por defecto oklch)

Opciones globales:
  …

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md#relmu-gradient

Informar de un error:
  https://github.com/damian-buho/relmu/issues
```
