<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# Paquetes de Go

La matemática del color de relmu es una biblioteca de Go que puedes usar sin la CLI. El módulo
`kiota.ch/damian-buho/relmu` contiene solo los paquetes de abajo; no importan nada salvo la biblioteca estándar de Go,
así que añadirlo no agrega ningún otro módulo a tu `go.sum`. La CLI y su motor de paletas son un módulo aparte,
`kiota.ch/damian-buho/relmu/app`.

```sh
go get kiota.ch/damian-buho/relmu@latest
```

```go
package main

import (
	"fmt"

	"kiota.ch/damian-buho/relmu/color"
	"kiota.ch/damian-buho/relmu/contrast"
	"kiota.ch/damian-buho/relmu/gamut"
	"kiota.ch/damian-buho/relmu/names"
)

func main() {
	amber := color.MustParse("oklch(71.64% 0.1158 80.34)")
	cream := color.MustParse("#fcf9f0")
	fmt.Printf("WCAG %.2f, APCA Lc %.1f\n", contrast.WCAG(amber, cream), contrast.APCA(amber, cream))
	fmt.Println(gamut.MapCSS(color.MustParse("oklch(70% 0.3 150)")).Hex())
	css, _ := names.Find(names.Builtin(), "css")
	fmt.Println(css.Nearest(amber).Name)
}
```

```text
WCAG 2.41, APCA Lc 46.1
#00c248
goldenrod
```

| Paquete | Contiene |
|---|---|
| `color` | `Color` (guardado como OKLCH); todos los modelos de color que imprime `relmu color`, cada uno con su lectura inversa; lectura y formato CSS; `Mix` en srgb, oklab, oklch |
| `gamut` | pertenencia a sRGB, Display P3, A98, Rec.2020, ProPhoto y ACEScg, `Smallest`, `ClipChroma`, mapeo de gamut de CSS Color 4 (`MapCSS`, `MapInto`) |
| `contrast` | ratio WCAG 2, APCA Lc, ΔE de OKLab y CIEDE2000, niveles, simulación de visión del color (Machado 2009) |
| `scale` | rampas 100…900, pasos con contraste objetivo, degradados |
| `harmony` | ruedas OKLCH y RYB de 24 pasos, siete esquemas armónicos y ruedas Munsell opcionales proporcionadas por el usuario |
| `spectral` | funciones de igualación de color CIE 1931 2°, lugar espectral, longitud de onda dominante y pureza, CCT y Duv (Ohno 2013), gamut de Pointer, unidades de fotones |
| `names` | conjuntos de colores con nombre (integrados y tus propios `*.tsv`), nombre más cercano por CIEDE2000 |
| `recolor` | proyecta colores e imágenes sobre una paleta (ponderado gaussiano o el más cercano en OKLab), CLUT Hald |

Cada paquete tiene ejemplos ejecutables en [pkg.go.dev](https://pkg.go.dev/kiota.ch/damian-buho/relmu).

relmu está en 0.x: una versión menor aún puede cambiar estas API, y sus notas de versión explican cómo. Desde la 1.0.0,
un cambio incompatible se publica solo en una versión mayor.

`spectral` incorpora las funciones de igualación de color CIE 1931 2°, © CIE,
[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/)
([DOI 10.25039/CIE.DS.xvudnb9b](https://doi.org/10.25039/CIE.DS.xvudnb9b)), y la tabla de gamut de Pointer de 1980
([doi:10.1002/col.5080050308](https://doi.org/10.1002/col.5080050308)).

APCA está implementado a partir de su fórmula y constantes publicadas (0.0.98G-4g), comprobado con la salida de la
referencia `apca-w3` 0.1.9; no se incluye código de `apca-w3`.
