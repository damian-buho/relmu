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
| `relmu build` | resuelve cada etiqueta de una paleta, exige a cada una su nivel de contraste e imprime un informe |
| `relmu fmt` | reescribe cada color de una paleta como `oklch()` canónico |
| `relmu convert` | convierte el tema de una aplicación a otro formato, o a una paleta, color por color |
| `relmu packs` | lista los paquetes que relmu encuentra y de dónde viene cada uno |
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

## Paletas

Una paleta es un archivo YAML con colores y las etiquetas a las que sirven, por variante. `relmu build` resuelve cada
etiqueta que conoce el vocabulario, mueve la luminosidad de toda etiqueta por debajo de su nivel de contraste hasta que
lo alcanza, e informa de lo que hizo.

```yaml
version: 1
name: Ember
colors:
  ink: "#1b1b1f"
  paper: "#f7f3ea"
  ember: oklch(68% 0.16 45)
  ash: "#8a8178"
variants:
  dark:
    kind: dark
    soul: {normal: ember, bright: paper}
    colors:
      bg: {value: ink}
      bg-line: {value: "mix(ink, ash, 8)"}
      fg: {value: paper}
      accent: {value: ember, serves: [orange]}
      comment: {value: ash}
pairs:
  - {fg: fg, bg: bg-selection, tier: text}
```

- `colors`: cualquier color CSS. `relmu fmt` los reescribe como `oklch()`.
- `variants`: cada una declara `kind: dark` o `light`, un `soul` y sus colores en orden. Un valor es el nombre de un
  color, un color CSS o `mix(a, b, percent-of-b[, srgb|oklab|oklch])`, con `oklab` por defecto. Un color sirve a su
  propio nombre y a cada etiqueta de `serves`; el primer color que reclama una etiqueta se queda con ella.
- `soul`: los nombres de tono a los que no sirve ningún color (red, orange, yellow, green, teal, cyan, blue, indigo,
  purple, magenta, pink y cada gemelo `bright-`) se generan con la luminosidad y el croma de `normal` y `bright`.
- Una etiqueta a la que no sirve nada recurre al vocabulario: `info` pregunta por `blue`, luego `cyan`, luego `accent`.
  Las etiquetas de la rueda `h000`, `h015` … `h345` responden con el color declarado en ese paso, y si no hay, con uno
  generado.
- `pairs`: pares estrictos; el primer plano debe alcanzar el nivel sobre ese fondo.
- `tiers`, `floors`, `surfaces`: sustituyen el nivel de una etiqueta, los mínimos de un nivel, o los fondos que debe
  superar toda etiqueta con nivel (por defecto `bg` y `bg-line`). Una variante puede sustituir `tiers` y `floors` solo
  para sí misma.

Esquemas: `schema/palette-v1.json`, `schema/rule-pack-v1.json`, `schema/config-v1.json`.

### `relmu build`

```text
relmu build <palette.yaml|-> [--dry-run] [--vocabulary FILE] [--rules DIR] [--json] [--quiet]
```

```console
$ relmu build ember.yaml
# Ember palette report

## dark

| tag | colour | source | WCAG | APCA Lc | tier | ok |
|---|---|---|---|---|---|---|
| accent | `#ff9c6e` | accent = ember | 8.36 | 61 | text | yes |
| accent-strong | `#ff9c6e` | via accent | 8.36 | 61 | text | yes |
| ansi-black | `#1b1b1f` | via bg-element | 1.00 | 0 |  |  |
…
Lightness nudges:

- accent: L 68.0% → 78.5% for text
- comment: L 60.9% → 64.2% for ambient
…
$ relmu build ember.yaml --quiet
0
```

El informe lista cada etiqueta con su ratio WCAG y su APCA |Lc| sobre `bg`, cada par, los cuatro pares de tonos más
cercanos y cada ajuste de luminosidad. `--json` añade el nombre del tono y el paso de la rueda de cada color, y un
veredicto blando `distinct` por cada par de tonos. `--quiet` imprime el número de fallos.

Niveles (ratio WCAG / APCA |Lc|): `body` 7/75, `text` 4.5/60, `dim` 3/45, `legible` 3/30; los roles de sintaxis usan
`critical` 7/75, `structural` 5.5/65, `semantic` 4.5/60, `contextual` 3.5/50 y `ambient` 3/38, de modo que los
comentarios se mantienen por debajo de las palabras clave. Los niveles, las superficies y la comprobación de
distinción son paquetes de reglas CEL: un paquete con el mismo nombre en `$XDG_CONFIG_HOME/relmu/rules/` sustituye al
incluido.

### `relmu fmt`

```text
relmu fmt <palette.yaml|->... [--dry-run]
```

```console
$ relmu fmt --dry-run ember.yaml
ember.yaml: would rewrite (3 colours)
$ relmu fmt - < ember.yaml
…
colors:
  ash: "oklch(60.85% 0.0173 67.49)"
  ember: "oklch(68% 0.16 45)"
  ink: "oklch(22.38% 0.0077 285.76)"
  paper: "oklch(96.48% 0.0127 86.83)"
…
```

`fmt` conserva los comentarios, ordena por nombre los colores de la paleta y nunca reordena los colores de una variante.
Una segunda ejecución no cambia nada.

### `relmu convert`

```text
relmu convert <theme-file|-> (--to <format|relmu> | --templates DIR) [--from FORMAT] [--option KEY=VALUE]… [--output DIR] [--json] [--quiet]
```

```console
$ relmu convert 'Ember Dark.colorscheme' --to relmu --quiet
version: 1
name: Ember
colors:
  bg: '#1b1b1f'
  bg-intense: '#1b1b1f'
  bg-faint: '#1b1b1f'
  fg: '#f7f3ea'
…
$ relmu convert 'Ember Dark.colorscheme' --to opencode > ember.json
# Ember palette report
…
```

`convert` conserva cada color tal como lo declara el archivo: nada se ajusta. El formato de entrada sale del sufijo del
archivo (`.colorscheme` es `konsole`) o de `--from`, que la lectura de stdin requiere. Un archivo de salida va a stdout;
varios requieren `--output DIR`. El informe de contraste va a stderr (JSON con `--json`, ninguno con `--quiet`) y nunca
cambia el código de salida; solo un exportador que rechaza un color, como hace `dircolors` por debajo de `text`, sale con
4. `--option KEY=VALUE` configura el formato de `--to`, como hace `options` con un destino de la configuración del host;
un formato que no admite ninguna las rechaza.

`--templates DIR` renderiza un repositorio de plantillas de [Tinted Theming](https://github.com/tinted-theming/home) en
lugar de `--to` (builder 0.11.2: `templates/config.yaml` y sus archivos `.mustache`), como `tinted-terminal` o
`tinted-vim`. Cada plantilla base16 y base24 se renderiza una vez por variante, cada archivo en la ruta que indica su
`filename` (o `output` y `extension`, en su forma antigua) bajo `--output`; las plantillas Tinted8 se omiten. Un esquema
base16 rellena los espacios brillantes de base24 con sus propios colores, y `base10`/`base11` (los fondos más oscuros)
recurren a `bg`.

| Formato | Lee | Sufijo |
|---|---|---|
| `alacritty` | colores TOML de Alacritty; se lee el hex `0x`, las palabras clave tipo `CellForeground` se dejan al respaldo | `.toml` |
| `base16` | esquemas base16, base24 y Tinted8 (YAML) | `.yaml`, `.yml` |
| `css` | propiedades personalizadas: bloques `[data-theme]`, o si no `:root` y su gemelo `prefers-color-scheme`; se siguen los `var()` | `.css` |
| `dtcg` | un archivo Design Tokens (2025.10): cada token `color`, con alias resueltos, nombrado por su ruta sin los grupos comunes | `.tokens.json`, `.tokens` |
| `foot` | `[colors-dark]`, `[colors-light]` y el antiguo `[colors]` (oscuro) de foot | `.ini` |
| `ghostty` | temas de Ghostty; no tienen sufijo, así que se nombra el formato con `--from ghostty` | ninguno |
| `iterm2` | preajustes de iTerm2, un modo o uno `(Dark)` y otro `(Light)`; solo sRGB | `.itermcolors` |
| `jetbrains` | esquemas del editor; lo que un esquema omite sale de los esquemas incluidos Default o Darcula | `.icls` |
| `kitty` | temas de kitty, nombrados por su línea `## name:` | `.conf` |
| `konsole` | esquemas de color de Konsole | `.colorscheme` |
| `opencode` | temas de OpenCode, V1 (`defs`/`theme`) y V2 (`base` con rampas de tono) | `.json` |
| `pywal` | el `colors.json` de pywal | `.json` |
| `terminal-sexy` | exportaciones JSON de terminal.sexy | `.json` |
| `vscode` | temas de color de VS Code: colores del workbench, `tokenColors`, `semanticTokenColors` | `-color-theme.json`, `.json` |
| `warp` | temas de Warp; `details` da el tipo | `.yaml`, `.yml` |
| `wezterm` | archivos de esquema de color de WezTerm, nombrados por `[metadata]` | `.toml` |
| `windows-terminal` | cada esquema de un fragmento JSON o de `settings.json` (se admiten comentarios), o un solo objeto de esquema | `.json` |

Los formatos que comparten un sufijo (`.json`, `.toml`, `.yaml`) se distinguen por sus claves. Cada slot sirve las
etiquetas que implica su uso (un fondo `bg`, el color ANSI 1 `red`, un token `keyword`, `keyword`), así que un tema
importado se genera y se exporta sin retoques a mano. Un tema que no nombra nada toma el nombre de su archivo.

### Configuración del equipo

`$XDG_CONFIG_HOME/relmu/config.yaml` nombra las paletas por ruta y los destinos que se generan a partir de ellas; si el
archivo falta, no hay ninguno. Un destino que pide `dark` toma la variante que la entrada de la paleta marca como
`dark`, y si no, la primera variante oscura; un destino sin `variant` genera la variante oscura y la clara en un solo
archivo (OpenCode contiene ambas).

`relmu build` sobre una paleta de la lista escribe cada uno de sus destinos cuando el informe pasa: el archivo `output`
completo, o solo las líneas entre `markers` dentro de él. Un destino que genera varios archivos (JetBrains sin
`variant`, un `.icls` por variante) trata `output` como un directorio y escribe cada archivo con su propio nombre
dentro; `markers` exige un solo archivo. No se escribe nada mientras una etiqueta o un par siga por debajo de su nivel;
`--dry-run` nombra los archivos que cambiarían. Formatos: `konsole`, `jetbrains` (`.icls`), `opencode`, `dircolors` (vídeo inverso para los fondos de color, rechazado por debajo de `text`), `preview` (HTML), `base16` y `base24`
(YAML de esquemas de Tinted Theming), `css`, `dtcg` y los terminales `alacritty`, `foot`, `ghostty`, `kitty`, `warp`,
`wezterm` y `windows-terminal`, y los editores `neovim`, `vim`, `helix`, `zed`, `sublime` y `vscode`.

Los terminales escriben el fondo, el primer plano, el cursor, la selección y los 16 colores ANSI; el texto del cursor, el
texto seleccionado y los colores atenuados de Alacritty y foot solo cuando la paleta sirve `cursor-text`,
`selected-text` o `faint-<ANSI tag>`. `alacritty`, `wezterm` (`<slug>-<variant>.toml`), `kitty` (`.conf`) y `warp`
(`.yaml`) escriben un archivo por variante; `ghostty` también, con el nombre `<Name> <Variant>` como lo toma
`theme = light:…,dark:…`. `foot` escribe `<slug>.ini` con `[colors-dark]` y `[colors-light]` para `include=`;
`windows-terminal` escribe `<slug>.json`, un fragmento con todas las variantes bajo `schemes`.

Los editores asignan cada rol de sintaxis a sus propios grupos: `neovim` escribe `<slug>-<variant>.lua` para `colors/`
(los grupos clásicos, cada captura de Tree-sitter y cada grupo `@lsp.type.*` del vocabulario, y los 16 colores de
terminal), `vim` escribe `<slug>-<variant>.vim` (hex para GUI más el índice xterm-256 más cercano para `cterm`), `helix`
escribe `<slug>-<variant>.toml` para `themes/`, `zed` escribe `<slug>.json`, una familia de temas con todas las
variantes, `sublime` escribe `<slug>-<variant>.sublime-color-scheme` y `vscode` escribe
`<slug>-<variant>-color-theme.json` con `tokenColors` y `semanticTokenColors` (Cursor, Windsurf y VSCodium leen el mismo
archivo). Las palabras clave van en negrita; los comentarios y las constantes, en cursiva.

`css` escribe `<slug>.css` con cada etiqueta como `--<prefix>-<tag>`: la primera variante en `:root`, la primera del otro
tipo bajo `@media (prefers-color-scheme: …)`, cada variante bajo `[data-theme="<variant>"]` (un selector de la página
prevalece sobre el SO), cada bloque con su `color-scheme`, valores en `oklch()` y un respaldo hex sRGB dentro de
`@supports not (color: oklch(0% 0 0))`. Opción `prefix` (por defecto, el slug de la paleta; vacío para `--<tag>`).
`dtcg` escribe `<slug>-<variant>.tokens.json` por variante (`colorSpace: oklch` con un respaldo `hex`) y, con varias
variantes, `<slug>.resolver.json`, cuyo modificador `theme` las alterna.

```yaml
version: 1
palettes:
  ember: {path: ~/palettes/ember.yaml, dark: dark}
targets:
  - {name: konsole, palette: ember, variant: dark, format: konsole, output: ~/.local/share/konsole/Ember.colorscheme}
  - {name: opencode, palette: ember, format: opencode, output: ~/.config/opencode/themes/ember.json}
  - {name: ls, palette: ember, variant: dark, format: dircolors, output: ~/.dircolors}
  - {name: web, palette: ember, format: css, output: ~/src/site/ember.css, options: {prefix: ui}}
rings:
  daynight: [ember/dark, ember/light]
```

### Destinos declarados

Una aplicación para la que relmu no tiene formato no necesita código Go: un archivo de destino en
`$XDG_CONFIG_HOME/relmu/targets/` (o `--targets DIR` en `build` y `convert`) nombra los archivos que genera, y su
`name` sirve entonces como formato en los destinos de la configuración del equipo y en `convert --to`. La `template` de
cada artefacto está junto al archivo de destino; el sufijo `.mustache` selecciona Mustache, cualquier otro, Go
`text/template`. El nombre `file` también es una plantilla, así que un artefacto puede escribir un archivo por
variante; `kind: dark` o `light` lo limita a esas variantes. `extends` hereda los artefactos de otro destino, y un
artefacto con el mismo `file` reemplaza al heredado. El esquema es `schema/target-v1.json`.

```yaml
# ~/.config/relmu/targets/fuzzel.yaml
version: 1
name: fuzzel
artifacts:
  - {file: fuzzel.ini, template: fuzzel.ini.tmpl}
```

```text
[colors]
background={{.colors.bg.hex_no_hash}}ff
text={{tag "fg" | hex_no_hash}}ff
selection={{tag "accent" | darken 0.2 | hex_no_hash}}ff
```

Con `{name: fuzzel, palette: ember, variant: dark, format: fuzzel, output: ~/.config/fuzzel/ember.ini}` en la
configuración del equipo, `relmu build ember.yaml` escribe:

```text
[colors]
background=1b1b1fff
text=f7f3eaff
selection=bb5e30ff
```

Las plantillas ven `name`, `slug`, `description`, `author`, `variant`, `variant_slug`, `kind` y `colors`, con cada
etiqueta del vocabulario y sus filtros sin parámetros (`{{colors.bg.hex}}` en Mustache). Las plantillas de Go reciben
además `tag`, que elige cualquier etiqueta a través de su cadena de respaldo, y todos los filtros de color: `hex`,
`hex_no_hash`, `hex_upper`, `rgb`, `rgba ALPHA`, `rgb_float`, `oklch`, `ansi256`, `alpha P`, `lighten P`, `darken P`.
Una plantilla nunca lee otro archivo, y una variable que no se resuelve hace fallar el renderizado en ambos motores. El
nombre `relmu` está reservado para `convert --to relmu`.

### Paquetes

Un paquete reúne destinos, sus plantillas, paquetes de reglas, conjuntos con nombre y paletas en un directorio, para
compartirlos y versionarlos juntos. relmu encuentra cada directorio que contiene un `pack.yaml` en
`$XDG_CONFIG_HOME/relmu/packs/`, `$XDG_DATA_HOME/relmu/packs/` y `.relmu/packs/` del proyecto, el más cercano entre el
directorio actual y sus superiores que contiene `.relmu/`; un nombre de paquete que aparece en dos lugares es un error
que nombra ambos. El contenido está en subdirectorios fijos:

- `targets/` (destinos declarados y sus plantillas) y `rules/` (paquetes de reglas) se suman a `build` y `convert` junto
  a `--targets` y `--rules`. Los destinos de todos los directorios forman un solo conjunto, así que `extends` alcanza un
  destino propio o de otro paquete; un destino o paquete de reglas declarado dos veces es un error que nombra ambos
  archivos.
- `palettes/<name>.yaml` se construye como `relmu build pack:<pack>/<name>`, y `pack:<pack>/<name>` sirve como `path` de
  paleta en la configuración del host.
- `names/` solo se cuenta, hasta que relmu lea los conjuntos con nombre.

`relmu packs --check` carga cada destino, paquete de reglas y paleta, y sale con 2 en el primero roto.
`RELMU_NO_PACKS=1` desactiva los paquetes. El esquema es `schema/pack-v1.json`.

```yaml
# ~/.local/share/relmu/packs/kitty-extras/pack.yaml
schema: 1
name: kitty-extras
version: 1.0.0
licence: MIT
homepage: https://example.org/kitty-extras
```

```console
$ relmu packs
kitty-extras 1.0.0 (MIT)  targets 1, rules 0, names 0, palettes 1
  /home/me/.local/share/relmu/packs/kitty-extras
```

## Códigos de salida

| Código | Significado | Solución |
|---|---|---|
| 0 | correcto | — |
| 1 | error inesperado | infórmalo junto con el comando que ejecutaste |
| 2 | uso incorrecto | ejecuta el comando con `--help` |
| 3 | no se pudo leer un color | el mensaje indica la posición; escribe el color como hex, un nombre CSS o una función CSS |
| 4 | el par está por debajo de `--tier`, ninguna luminosidad alcanza un `--ratio`, `build` dejó una etiqueta o un par por debajo de su nivel, o un exportador de `convert` rechazó un color | elige otro color, o un nivel o ratio más bajo; lee las filas `NO` del informe |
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
