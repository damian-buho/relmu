<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu harmony

```console
$ relmu harmony --help
Crea una rueda de color o un esquema armónico a partir de un color.

OKLCH es la rueda por defecto, con pasos de tono perceptualmente uniformes. RYB sigue la rueda del pintor, donde el complementario del rojo es el verde. Munsell se ofrece solo cuando un conjunto con nombre llamado munsell está instalado en tus nombres de color o en un paquete; sus entradas deben estar ordenadas alrededor del círculo de tonos. Omite --scheme para imprimir 24 pasos de 15 grados; elige un esquema para imprimir sus colores.

Palabras usadas aquí:
  OKLCH      Un espacio de color donde pasos numéricos iguales parecen pasos iguales: L luminosidad, C croma, H tono.
  named set  Una lista de nombres de colores con sus colores (CSS, X11, xkcd, ISCC–NBS, Tailwind …).
  hue wheel  El círculo de 360° de tonos cortado en 24 pasos de 15°, etiquetados h000, h015 … h345, para aplicaciones que piden un tono por ángulo.
  pack       Un directorio de complementos que relmu encuentra por sí mismo: formatos extra de aplicaciones (destinos), paquetes de reglas, conjuntos con nombre y paletas.
relmu glossary <word> dice más.

Ejemplos:
  # 24 tonos OKLCH alrededor de oro
  relmu harmony gold
  # un esquema triádico de pintor
  relmu harmony red --wheel ryb --scheme triadic
  # 24 tonos de pintor alrededor de rojo
  relmu harmony red --wheel ryb

Uso:
  relmu harmony <colour> [flags]

Opciones:
      --scheme complementary|split-complementary|analogous|triadic|square|rectangle|monochromatic  esquema armónico scheme; omítelo para imprimir la rueda de 24 pasos
      --wheel oklch|ryb|munsell                                                                    rueda de color wheel: oklch (por defecto), ryb o munsell cuando su conjunto con nombre está instalado (por defecto oklch)
  -h, --help                                                                                       muestra esta ayuda

Opciones globales:
  …

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md#relmu-harmony

Informar de un error:
  https://github.com/damian-buho/relmu/issues
```
