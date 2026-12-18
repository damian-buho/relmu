<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu spectrum

```console
$ relmu spectrum --help
Imprime el espectro visible: el color, la frecuencia y la energía del fotón de cada longitud de onda.

Una pantalla no puede mostrar luz espectral pura; cada color es el color sRGB más saturado del tono de la luz.

Palabras usadas aquí:
  sRGB  El espacio de color estándar de las pantallas y la web.
relmu glossary <word> dice más.

Ejemplos:
  # cada 50 nm por el rango visible
  relmu spectrum --step 50
  # solo los verdes, cada 5 nm
  relmu spectrum --from 495 --to 570 --step 5
  # cada 10 nm como JSON
  relmu spectrum --format json

Uso:
  relmu spectrum [flags]

Opciones:
      --step nm  distancia entre longitudes de onda en nm (por defecto 10)
      --from nm  primera longitud de onda en nm (por defecto 380)
  -h, --help     muestra esta ayuda
      --to nm    última longitud de onda en nm (por defecto 750)

Opciones globales:
  …

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md#relmu-spectrum

Informar de un error:
  https://github.com/damian-buho/relmu/issues
```
