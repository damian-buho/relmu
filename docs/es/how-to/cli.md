<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>

SPDX-License-Identifier: MIT OR Apache-2.0
-->

# Usa relmu

relmu convierte, mezcla, escala y comprueba el contraste de colores, en la línea de comandos y como paquetes de Go. Esta
página corresponde a relmu 0.1.0 en Linux (amd64, arm64, riscv64).

## Colores que lee relmu

Todos los comandos aceptan cualquier color CSS: hex (`#eab308`, `#f00`, `#eab30880`), un nombre CSS (`gold`,
`rebeccapurple`, `transparent`), `rgb()`, `hsl()`, `oklch()` u `oklab()`, con o sin `/ alpha`. Entrecomilla un color que
contenga `#`, espacios o paréntesis para que el shell lo pase entero: `relmu color 'oklch(70% 0.3 150)'`.

relmu escribe un color como `oklch(L% C H)`, redondeado a dos decimales para L y H y a cuatro para C.

## Comandos

La salida de los ejemplos de abajo está en inglés; el programa la imprime en el idioma del usuario (`LANG=es`).

| Comando | Qué hace |
|---|---|
| `relmu color` | muestra un color en todas las notaciones, su gamut y su contraste sobre negro y blanco |
| `relmu contrast` | mide el contraste WCAG 2 y APCA de un color sobre un fondo |
| `relmu gradient` | imprime puntos equidistantes entre dos colores |
| `relmu mix` | mezcla dos colores como `color-mix()` de CSS |
| `relmu scale` | crea una rampa de luminosidad 100…900, o pasos que alcancen ratios de contraste sobre un fondo |
| `relmu check-updates` | compara esta versión con la última versión publicada (una solicitud HTTPS a kiota.ch) |
| `relmu completion` | imprime un script de autocompletado para bash, zsh, fish o PowerShell |

Opciones que acepta todo comando:

- `--json`: JSON con sangría en lugar de texto, para scripts. Por defecto: texto.
- `--color auto|always|never`: muestras de color en truecolor junto a los colores. `auto` (el valor por defecto) las
  imprime solo en un terminal, y nunca si `NO_COLOR`, `RELMU_NO_COLOR` o `TERM=dumb` están definidos; `FORCE_COLOR` las
  activa.
- `-q`, `--quiet`: solo el resultado esencial, un valor por línea.
- `-v`, `--verbose`: registra cada decisión en stderr. No se puede combinar con `--quiet`.
- `-h`, `--help`; `-V`, `--version`.

Los mensajes siguen `LANGUAGE`, `LC_ALL`, `LC_MESSAGES` o `LANG`: inglés, español y ucraniano van incluidos en el
binario.

### `relmu color`

```text
relmu color <colour> [--json]
```

```console
$ relmu color 'oklch(70% 0.3 150)'
oklch(70% 0.3 150)
  oklab  oklab(70% -0.2598 0.15)
  hex    #00cb00
  rgb    rgb(0 203 0)
  hsl    hsl(120 100% 39.84%)
  outside sRGB; CSS gamut mapping gives oklch(70.91% 0.2103 147.07) (#00c248), ΔE 0.0910
  on black: WCAG 8.81:1, APCA Lc -55.9
  on white: WCAG 2.38:1, APCA Lc 46.2
```

`hex`, `rgb` y `hsl` de un color fuera de sRGB se recortan canal por canal; el color mapeado de la línea siguiente es el
mapeo de gamut de CSS Color 4, que conserva mejor el tono y la luminosidad. El contraste se mide sobre el color mapeado.

### `relmu contrast`

```text
relmu contrast <foreground> <background> [--tier body|text|dim|legible] [--json]
```

```console
$ relmu contrast '#777' '#888' --tier legible
oklch(56.93% 0 0)  oklch(62.68% 0 0)
  WCAG 2 ratio  1.26:1
  APCA Lc       0.0
  passes        no tier
  FAILS         legible (needs WCAG 3 and Lc 30)
```

Un par alcanza un nivel cuando tanto su ratio WCAG como su APCA Lc en valor absoluto alcanzan el mínimo:

| Nivel | WCAG 2 | APCA Lc |
|---|---|---|
| `body` | 7 | 75 |
| `text` | 4.5 | 60 |
| `dim` | 3 | 45 |
| `legible` | 3 | 30 |

APCA Lc tiene signo: positivo para texto oscuro sobre fondo claro, negativo para texto claro sobre fondo oscuro. Sin
`--tier` el comando siempre sale con 0.

### `relmu mix`

```text
relmu mix <colour> <colour> [--amount 0…100] [--space srgb|oklab|oklch]
```

```console
$ relmu mix gold white --amount 60
mix    oklch(95.47% 0.0729 95.33)   #fff0b9
```

`--amount` es la proporción del segundo color (por defecto 50). `--space` es `oklab` por defecto; `oklch` toma el camino
más corto por el círculo de tonos, y un gris toma el tono del otro color, como hace CSS.

### `relmu scale`

```text
relmu scale <colour> [--on <background> [--ratio R]…]
```

```console
$ relmu scale '#3b82f6' --on white --ratio 3 --ratio 4.5 --ratio 7
3:1    oklch(62.31% 0.188 259.81)   #3b82f6
4.5:1  oklch(57.4% 0.188 259.81)    #2b72e5
7:1    oklch(47.2% 0.188 259.81)    #0352c2
```

Sin `--on`, imprime los pasos 100…900: tono y croma se mantienen, la luminosidad OKLCH baja del 95% al 25% en pasos
iguales, y el croma se reduce donde un paso saldría de sRGB. Con `--on`, cada paso es la luminosidad más cercana a la del
propio color que alcanza el ratio (por defecto 3, 4.5 y 7).

### `relmu gradient`

```text
relmu gradient <from> <to> [--steps N] [--space srgb|oklab|oklch]
```

```console
$ relmu gradient black gold --steps 3
1      oklch(0% 0 95.33)            #000000
2      oklch(44.34% 0.0911 95.33)   #635200
3      oklch(88.68% 0.1822 95.33)   #ffd700
```

`--steps` vale 5 por defecto y `--space`, `oklch`.

## Códigos de salida

| Código | Significado | Solución |
|---|---|---|
| 0 | correcto | — |
| 1 | error inesperado | infórmalo junto con el comando que ejecutaste |
| 2 | uso incorrecto | ejecuta el comando con `--help` |
| 3 | no se pudo leer un color | el mensaje indica la posición; escribe el color como hex, un nombre CSS o una función CSS |
| 4 | el par está por debajo de `--tier`, o ninguna luminosidad alcanza un `--ratio` | elige otro color, o un nivel o ratio más bajo |
| 5 | `check-updates` no pudo acceder a kiota.ch tras 3 intentos | revisa la red, aumenta `--timeout` |

## Paquetes de Go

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
)

func main() {
	amber := color.MustParse("oklch(71.64% 0.1158 80.34)")
	cream := color.MustParse("#fcf9f0")
	fmt.Println(contrast.WCAG(amber, cream), contrast.APCA(amber, cream))
	fmt.Println(gamut.MapCSS(color.MustParse("oklch(70% 0.3 150)")).Hex())
}
```

| Paquete | Contiene |
|---|---|
| `color` | `Color` (OKLCH), OKLab, sRGB, HSL/HSV, hex; lectura y formato CSS; `Mix` en srgb, oklab, oklch |
| `gamut` | pertenencia a sRGB, `ClipChroma`, `MapCSS` (CSS Color 4), un informe de los colores que se movieron |
| `contrast` | ratio WCAG 2, APCA Lc, ΔE de OKLab, niveles |
| `scale` | rampas 100…900, pasos con contraste objetivo, degradados |

Los cuatro importan solo la biblioteca estándar de Go.

APCA está implementado a partir de su fórmula y constantes publicadas (0.0.98G-4g), comprobado con la salida de la
referencia `apca-w3` 0.1.9; no se incluye código de `apca-w3`.
