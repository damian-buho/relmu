<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# Comandos de color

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
Munsell y Pantone quedan fuera de los modelos integrados: relmu no incluye ningún sistema de color propietario. Un
conjunto de nombres Munsell de tu propiedad puede proporcionar en su lugar la rueda de armonía opcional de abajo.

### `relmu harmony`

```text
relmu harmony <colour> [--wheel oklch|ryb|munsell] [--scheme SCHEME] [--format FORMAT]
```

```console
$ relmu harmony red --wheel ryb --scheme complementary
  base        oklch(62.8% 0.2577 29.23)   #ff0000
  complement  oklch(86.64% 0.2948 142.5)  #00ff00
```

OKLCH es la rueda por defecto, con pasos de tono perceptualmente pares. RYB sigue la rueda del pintor, donde el
complemento del rojo es el verde, usando el [`Computational RYB Color Model and its Applications`](https://doi.org/10.11371/tievciieej.5.2_110)
de Sugita y Takahashi (2017). Munsell se ofrece solo cuando un conjunto de nombres llamado `munsell`, de tu propiedad,
está instalado en `$XDG_DATA_HOME/relmu/names/` o en el directorio `names/` de un paquete, con al menos dos entradas en
orden de tono; relmu nunca incluye estos datos propietarios.

Omite `--scheme` para imprimir 24 pasos de 15 grados alrededor del color de entrada. Los esquemas son `complementary`
(180°), `split-complementary` (150° y 210°), `analogous` (±30°), `triadic` (120° y 240°), `square` (pasos de 90°),
`rectangle` (60°, 180° y 240°), y `monochromatic` (la rampa de luminosidad 100…900). `--format json`, `yaml` y `tsv`
dan los mismos colores como filas legibles por máquina.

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
