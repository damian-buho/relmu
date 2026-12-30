<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

<!-- textlint-disable terminology,common-misspellings -->

[English](../USAGE.md) · [Українська](../uk/USAGE.md)

# Uso

## relmu

```console
$ relmu --help
Una paleta para el tema de cada aplicación, cada texto legible.

Guarda tus colores en un archivo de paleta que diga para qué sirve cada color (fondo, texto, acento, error …). build comprueba que cada texto siga siendo legible sobre su fondo; use escribe el tema de cada aplicación desde la paleta y cambia la aplicación a él. Los colores sueltos tienen sus propios comandos: relmu color, contrast, mix, scale y más.

¿Nuevo aquí? relmu example lista paletas para probar, relmu glossary explica cada palabra de color.

Ejemplos:
  # ¿es legible cada texto de una paleta de ejemplo?
  relmu build example:dusk
  # tematiza kitty con ella y cambia kitty a ella
  relmu use example:dusk --for kitty --yes
  # crea tu propia paleta desde un color
  relmu generate '#eab308' > mine.yaml
  # ¿es legible este texto sobre este fondo y, si no, qué lo es?
  relmu contrast '#999' white

Uso:
  relmu <comando> [opciones]

Comandos de color:
  color     Muestra un color en todos los modelos de color, su gamut y su contraste sobre negro y blanco
  contrast  Mide el contraste WCAG 2 y APCA de un color sobre un fondo
  gradient  Imprime puntos equidistantes entre dos colores
  harmony   Crea una rueda de color o un esquema armónico a partir de un color
  mix       Mezcla dos colores como color-mix() de CSS
  name      Nombra un color: nombre del tono, paso de la rueda, entrada más cercana de cada conjunto con nombre y de una paleta
  scale     Crea una rampa de luminosidad 100…900, o pasos que alcancen ratios de contraste sobre un fondo
  spectrum  Imprime el espectro visible: el color, la frecuencia y la energía del fotón de cada longitud de onda

Comandos de paleta:
  apply     Construye cada paleta de la configuración del host y escribe todos sus destinos
  build     Resuelve cada etiqueta de una paleta, exige a cada una su nivel de contraste e informa
  convert   Convierte el tema de una aplicación a otro formato, color por color
  env       Imprime cada etiqueta de una variante de paleta como variables de shell
  example   Lista las paletas de ejemplo que incluye relmu, o imprime una para empezar la tuya
  fix       Hace que el tema de una aplicación cumpla cada nivel de contraste, en su propio formato
  fmt       Reescribe cada color de una paleta como oklch() canónico
  generate  Crea una paleta oscura y clara a partir de un color semilla, un conjunto de colores o una imagen
  inspect   Describe cada color de una paleta y resume cada variante
  pack      Lista y comprueba los paquetes que relmu encuentra
  recolor   Recolorea una imagen con una paleta, o escribe la transformación como Hald CLUT
  use       Tematiza tus aplicaciones con una paleta y cámbialas a ella

Comandos de la herramienta:
  check-updates  Compara esta versión con la última versión publicada (una solicitud HTTPS a kiota.ch)
  completion     Imprime el script de autocompletado para bash, zsh o fish
  glossary       Explica las palabras de color y de relmu que usan la ayuda y los informes
  help           Muestra la ayuda de relmu o de un comando, o explica una palabra
  notices        Imprime las licencias y avisos del código y los datos que incluye relmu

Opciones:
      --format human|json|yaml|markdown|tsv  formato de salida: human para una terminal, json o yaml para scripts, markdown para documentos, tsv para un registro separado por tabulaciones por línea (por defecto human)
  -q, --quiet                                imprime solo el resultado esencial
      --color auto|always|never              cuándo colorear la salida (por defecto auto)
  -h, --help                                 muestra esta ayuda
      --no-input                             nunca pregunta; falla cuando falta un argumento
  -v, --verbose                              registra cada decisión y cada archivo leído en stderr
  -V, --version                              imprime la versión y sale

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md

Informar de un error:
  https://github.com/damian-buho/relmu/issues

Ejecuta relmu <comando> --help para ver las opciones de un comando.
```

## Colores que lee relmu

relmu convierte, mezcla, escala y comprueba el contraste de colores, en la línea de comandos y como paquetes de Go.

Todos los comandos aceptan cualquier color CSS: hex (`#eab308`, `#f00`, `#eab30880`), un nombre CSS (`gold`,
`rebeccapurple`, `transparent`), `rgb()`, `hsl()`, `oklch()` u `oklab()`, con o sin `/ alpha`. Entrecomilla un color que
contenga `#`, espacios o paréntesis para que el shell lo pase entero: `relmu color 'oklch(70% 0.3 150)'`.

relmu escribe un color como `oklch(L% C H)`, redondeado a dos decimales para L y H y a cuatro para C.

## Comandos y opciones comunes

La salida de los ejemplos de abajo está en inglés; el programa la imprime en el idioma del usuario (`LANG=es`).

| Comando | Qué hace |
|---|---|
| `relmu color` | muestra un color en todas las notaciones, su gamut y su contraste sobre negro y blanco |
| `relmu contrast` | mide el contraste WCAG 2 y APCA de un color sobre un fondo |
| `relmu gradient` | imprime puntos equidistantes entre dos colores |
| `relmu harmony` | crea una rueda de color o un esquema armónico a partir de un color |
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

## Comandos de color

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

## Configuración del equipo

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

## Destinos declarados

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

## Paquetes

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

## relmu apply

```console
$ relmu apply --help
Construye cada paleta de la configuración del host y escribe todos sus destinos.

apply construye cada paleta que la configuración del host ($XDG_CONFIG_HOME/relmu/config.yaml) lista con destinos, renderiza cada destino y luego los escribe todos. No se escribe nada cuando alguna paleta tiene texto por debajo de su nivel, cuando dos destinos escribirían el mismo archivo o la misma región de marcadores, o cuando se reemplazaría sin --force un archivo que relmu no escribió.

Después de escribir, apply ejecuta los hooks de cada destino cuyo archivo cambió, en el orden de la configuración. Un hook ve cada etiqueta de la variante del destino como RELMU_<TAG>_HEX y RELMU_<TAG>_R, _G y _B (0–255), además de RELMU_PALETTE, RELMU_VARIANT, RELMU_TARGET y RELMU_OUTPUT. Sale con 8 cuando un hook falla o supera --hook-timeout; los demás hooks se ejecutan igual.

Palabras usadas aquí:
  tag          Un papel que juega un color: bg (fondo), fg (texto), accent, error, comment, red … Las aplicaciones piden etiquetas, nunca colores fijos, así que una paleta tematiza cada aplicación.
  variant      Un tema completo dentro de una paleta, con nombre libre: dark, light, high-contrast … Su tipo dice si es oscuro o claro.
  tier         El contraste mínimo que una etiqueta debe mantener en cada fondo en el que se apoya, como ratio WCAG y puntuación APCA.
  host config  $XDG_CONFIG_HOME/relmu/config.yaml: qué paleta va a qué archivo de cada aplicación en esta máquina.
  target       Un archivo de aplicación que relmu escribe desde una paleta, como un esquema de colores de Konsole o un tema de VS Code.
  hook         Un comando que la configuración del host ejecuta después de que relmu apply cambie el archivo de un destino, como uno que le dice a la aplicación que recargue su tema.
  rule pack    Un archivo de reglas (en CEL, un pequeño lenguaje de expresiones) que contiene los niveles, los mínimos y las condiciones.
  vocabulary   Cada etiqueta que relmu conoce, con sus alternativas, su nivel y los nombres que usan los editores para ella.
relmu glossary <word> dice más.

Ejemplos:
  # tematiza cada aplicación que lista la configuración del host
  relmu apply
  # di qué archivos cambiarían y qué hooks se ejecutarían, sin escribir nada
  relmu apply --dry-run
  # reemplaza archivos de aplicaciones que relmu no escribió, sin preguntar
  relmu apply --force
  # escribe los archivos pero no ejecutes ningún hook
  relmu apply --no-hooks
  # da un minuto a cada hook lento
  relmu apply --hook-timeout 1m
  # con tus propios paquetes de reglas, destinos y vocabulario
  relmu apply --rules rules/ --targets targets/ --vocabulary vocabulary.yaml

Uso:
  relmu apply [flags]

Opciones:
  -n, --dry-run                renderiza los destinos y dice qué archivos cambiarían y qué hooks se ejecutarían, sin escribir
  -f, --force                  reemplaza los archivos de destino que relmu no escribió, sin preguntar
  -h, --help                   muestra esta ayuda
      --hook-timeout duration  detén un hook que siga ejecutándose tras esta duration (por defecto 30s)
      --no-hooks               escribe los destinos pero no ejecutes ninguno de sus hooks
      --rules directorio       directorio de paquetes de reglas (por defecto $XDG_CONFIG_HOME/relmu/rules)
      --targets directorio     directorio de destinos declarados (por defecto $XDG_CONFIG_HOME/relmu/targets)
      --vocabulary archivo     archivo de vocabulario en lugar del integrado

Opciones globales:
  …

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md#relmu-apply

Informar de un error:
  https://github.com/damian-buho/relmu/issues
```

## relmu build

```console
$ relmu build --help
Resuelve cada etiqueta de una paleta, exige a cada una su nivel de contraste e informa.

Para cada variante, build calcula el color de cada etiqueta (bg, fg, accent, red …): el color que la sirve, si no su alternativa, si no uno generado a partir del tono. Luego comprueba que cada etiqueta de texto siga siendo legible sobre cada fondo en el que se apoya, ajustando la luminosidad donde no alcanza.

Imprime un resumen con cada etiqueta y texto sobre fondo por debajo de su nivel, el informe completo con --all, o --format json, yaml o markdown. Sale con 4 cuando una etiqueta con nivel o un texto de la paleta sobre fondo queda por debajo de su nivel. Los paquetes de reglas del directorio rules reemplazan a los integrados del mismo nombre. Usa - para leer la paleta de stdin, example:<name> para una paleta de ejemplo.

Cuando la configuración del host ($XDG_CONFIG_HOME/relmu/config.yaml) incluye el archivo de paleta, build escribe entonces todos sus destinos, ya sea un archivo completo o la región entre sus marcadores; no se escribe nada mientras algo quede por debajo de su nivel.

Palabras usadas aquí:
  tag                 Un papel que juega un color: bg (fondo), fg (texto), accent, error, comment, red … Las aplicaciones piden etiquetas, nunca colores fijos, así que una paleta tematiza cada aplicación.
  variant             Un tema completo dentro de una paleta, con nombre libre: dark, light, high-contrast … Su tipo dice si es oscuro o claro.
  serves              En una paleta, las etiquetas que un color cubre además de aquella bajo la que se lista: accent: {value: amber, serves: [yellow]} hace que amber sea también el yellow.
  fallback            De dónde toma su color una etiqueta que ningún color sirve: info recurre a blue, luego a cyan, luego a accent.
  tone                Dos colores de la paleta, normal y brillante, cuya luminosidad y croma copia cada tono generado.
  tier                El contraste mínimo que una etiqueta debe mantener en cada fondo en el que se apoya, como ratio WCAG y puntuación APCA.
  adjustment          Un cambio que build hace a un color para que el texto siga siendo legible: más claro u oscuro hasta alcanzar su nivel, o un poco más cromático para que dos tonos se separen.
  text on background  Una etiqueta de texto y el fondo sobre el que se apoya, que deben alcanzar un nivel juntos, como fg sobre bg-selection: el texto seleccionado sigue siendo legible.
  rule pack           Un archivo de reglas (en CEL, un pequeño lenguaje de expresiones) que contiene los niveles, los mínimos y las condiciones.
  host config         $XDG_CONFIG_HOME/relmu/config.yaml: qué paleta va a qué archivo de cada aplicación en esta máquina.
  target              Un archivo de aplicación que relmu escribe desde una paleta, como un esquema de colores de Konsole o un tema de VS Code.
  vocabulary          Cada etiqueta que relmu conoce, con sus alternativas, su nivel y los nombres que usan los editores para ella.
relmu glossary <word> dice más.

Ejemplos:
  # ¿es legible cada texto de esta paleta?
  relmu build ember.yaml
  # prueba una paleta de ejemplo, sin archivo
  relmu build example:beacon
  # una sola variante, oscura o clara
  relmu build ember.yaml --variant dark
  # el informe completo: cada etiqueta, texto sobre fondo y ajuste
  relmu build ember.yaml --all
  # di qué archivos de aplicaciones cambiarían, sin escribir nada
  relmu build ember.yaml --dry-run
  # reemplaza archivos de aplicaciones que relmu no escribió, sin preguntar
  relmu build ember.yaml --force
  # el informe como JSON, para scripts
  relmu build ember.yaml --format json
  # lee la paleta de una tubería
  relmu build - < ember.yaml
  # con tus propios paquetes de reglas, destinos y vocabulario
  relmu build ember.yaml --rules rules/ --targets targets/ --vocabulary vocabulary.yaml

Uso:
  relmu build <palette.yaml> [flags]

Opciones:
  -a, --all                 imprime el informe completo: cada etiqueta, texto sobre fondo, color parecido y ajuste
  -n, --dry-run             renderiza los destinos e indica qué archivos cambiarían, sin escribir
      --variant variant     la variant a construir: un nombre, dark o light (por defecto, todas las variantes)
  -f, --force               reemplaza los archivos de destino que relmu no escribió, sin preguntar
  -h, --help                muestra esta ayuda
      --rules directorio    directorio de paquetes de reglas (por defecto $XDG_CONFIG_HOME/relmu/rules)
      --targets directorio  directorio de destinos declarados (por defecto $XDG_CONFIG_HOME/relmu/targets)
      --vocabulary archivo  archivo de vocabulario en lugar del integrado

Opciones globales:
  …

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md#relmu-build

Informar de un error:
  https://github.com/damian-buho/relmu/issues
```

## relmu check-updates

```console
$ relmu check-updates --help
Compara esta versión con la última versión publicada (una solicitud HTTPS a kiota.ch).

Ejemplos:
  # ¿hay un relmu más nuevo?
  relmu check-updates
  # solo la respuesta, esperando hasta 30 segundos en una línea lenta
  relmu check-updates --quiet --timeout 30s

Uso:
  relmu check-updates [flags]

Opciones:
      --timeout duración  duración que puede tardar cada solicitud, como 10s (por defecto 10s)
  -h, --help              muestra esta ayuda

Opciones globales:
  …

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md#relmu-check-updates

Informar de un error:
  https://github.com/damian-buho/relmu/issues
```

## relmu color

```console
$ relmu color --help
Muestra un color en todos los modelos de color, su gamut y su contraste sobre negro y blanco.

Un color es cualquier color CSS: un código hex (#eab308), rgb(), hsl(), oklch(), color(display-p3 …) o un nombre (gold). Debajo de las notaciones vienen los gamuts que lo contienen, sus nombres más cercanos y su legibilidad como texto sobre negro y sobre blanco.

Toda notación impresa se puede leer de nuevo como entrada. Modelos: hex, rgb, srgb, srgb-linear, display-p3, dci-p3, a98-rgb, prophoto-rgb, rec2020, acescg, hsl, hsv, hsi, hwb, hcg, cmy, cmyk, ryb, xyz-d65, xyz-d50, xyy, lab, lch, lab-d65, lch-d65, luv, lchuv, hsluv, hpluv, hunter-lab, oklab, oklch, okhsl, okhsv, okhwb, cam16-ucs, dlab, dlch, hct, jzazbz, jzczhz, ictcp, xyb, yiq, yuv, ycbcr-601, ycbcr-709, ycbcr-2020, ycocg, ansi256, ansi16.

Palabras usadas aquí:
  colour model  Una forma de escribir un color como números: hex, rgb(), hsl(), oklch() y muchas más.
  gamut         El rango de colores que una pantalla o un formato de archivo puede mostrar.
  OKLCH         Un espacio de color donde pasos numéricos iguales parecen pasos iguales: L luminosidad, C croma, H tono.
  sRGB          El espacio de color estándar de las pantallas y la web.
relmu glossary <word> dice más.

Ejemplos:
  # un código hex en cada notación
  relmu color '#eab308'
  # un nombre CSS, solo su notación OKLCH
  relmu color gold --to oklch
  # un rojo de gamut amplio en HCT de Material
  relmu color 'color(display-p3 1 0 0)' --to hct
  # todo como JSON, para scripts
  relmu color 'oklch(70% 0.3 150)' --format json
  # una notación por línea, separadas por tabulaciones
  relmu color teal --format tsv

Uso:
  relmu color <colour> [flags]

Alias:
  colour

Opciones:
      --to modelo  imprime solo este modelo de color, p. ej. hct o display-p3
  -h, --help       muestra esta ayuda

Opciones globales:
  …

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md#relmu-color

Informar de un error:
  https://github.com/damian-buho/relmu/issues
```

## relmu contrast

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

## relmu convert

```console
$ relmu convert --help
Convierte el tema de una aplicación a otro formato, color por color.

Un formato es el archivo de tema de una aplicación (konsole, kitty, vscode …); la lista de abajo marca los que relmu también lee. --to relmu convierte cualquier tema en una paleta que puedes editar, comprobar y construir.

Importa el archivo en el formato que nombra su sufijo (o --from), conserva cada color tal como se declaró y lo exporta con --to; --to relmu escribe una paleta de relmu. Un archivo de salida va a stdout; un formato que escribe varios necesita --output, si no convert se detiene con un error de uso que los nombra antes de escribir nada. Los colores por debajo de su nivel se cuentan en stderr y nunca cambian el código de salida; un exportador que rechaza un color sale con 4. Usa - con --from para leer stdin.

Una paleta de relmu (una paleta .yaml, example:<name>, pack:<pack>/<palette> o --from relmu) se resuelve como lo hace build, ajustes incluidos, así que los archivos igualan lo que escribe build.

--templates renderiza un repositorio de plantillas de Tinted Theming en lugar de --to: cada plantilla base16 y base24, cada archivo en su propia ruta bajo --output.

Formatos (← también leídos por --from), con las aplicaciones que relmu use tematiza a través de ellos:
  aco ←
  alacritty ←         Alacritty
  base16 ←
  base24
  css ←
  dircolors           dircolors (ls colours)
  dtcg ←
  foot ←              foot
  ghostty ←           Ghostty
  gpl ←               GIMP, Inkscape
  gtk3
  gtk4
  helix               Helix
  hyprland
  jetbrains ←         JetBrains IDEs
  kde
  kitty ←             kitty
  konsole ←           Konsole
  neovim              Neovim
  opencode ←          OpenCode
  preview
  qt
  sublime             Sublime Text
  term-svg
  vim                 Vim
  vscode ←            VS Code
  wallpaper
  warp ←              Warp
  waybar
  wezterm ←           WezTerm
  windows-terminal ←
  zed                 Zed
  iterm2 ←            (solo lectura)
  pywal ←             (solo lectura)
  terminal-sexy ←     (solo lectura)

Palabras usadas aquí:
  tier        El contraste mínimo que una etiqueta debe mantener en cada fondo en el que se apoya, como ratio WCAG y puntuación APCA.
  target      Un archivo de aplicación que relmu escribe desde una paleta, como un esquema de colores de Konsole o un tema de VS Code.
  base16      Un estándar de temas de 16 colores numerados (base00 … base0F) que leen cientos de plantillas de aplicaciones; base24 añade ocho.
  palette     Un archivo YAML de relmu: colores con nombre y, por variante, qué color sirve a qué etiqueta.
  rule pack   Un archivo de reglas (en CEL, un pequeño lenguaje de expresiones) que contiene los niveles, los mínimos y las condiciones.
  vocabulary  Cada etiqueta que relmu conoce, con sus alternativas, su nivel y los nombres que usan los editores para ella.
  pack        Un directorio de complementos que relmu encuentra por sí mismo: formatos extra de aplicaciones (destinos), paquetes de reglas, conjuntos con nombre y paletas.
  adjustment  Un cambio que build hace a un color para que el texto siga siendo legible: más claro u oscuro hasta alcanzar su nivel, o un poco más cromático para que dos tonos se separen.
relmu glossary <word> dice más.

Ejemplos:
  # un esquema de Konsole como tema de OpenCode, en stdout
  relmu convert ember-dark.colorscheme --to opencode
  # cualquier tema como paleta de relmu para editar y construir
  relmu convert ember-dark.colorscheme --to relmu > ember-copy.yaml
  # una paleta de ejemplo como temas de kitty, uno por variante
  relmu convert example:dusk --to kitty --output out/
  # de una tubería, nombrando el formato de entrada
  relmu convert --from konsole --to jetbrains --output out/ - < ember-dark.colorscheme
  # Propiedades personalizadas de CSS con tu propio prefijo
  relmu convert ember-dark.colorscheme --to css --option prefix=ember
  # a un directorio, reemplazando archivos de una ejecución anterior
  relmu convert ember-dark.colorscheme --to kitty --output out/ --force
  # cada plantilla base16 de un checkout de Tinted Theming
  relmu convert ember-dark.colorscheme --templates ~/src/tinted-terminal --output out/
  # con tus propios destinos, paquetes de reglas y vocabulario
  relmu convert ember-dark.colorscheme --to kitty --targets targets/ --rules rules/ --vocabulary vocabulary.yaml

Uso:
  relmu convert <theme-file> [flags]

Opciones:
      --from formato          formato de entrada (por defecto: el que reclama el sufijo del archivo)
  -o, --output directory      directory donde escribir los archivos de salida, o el `file` (una ruta con sufijo) para un formato de un solo archivo; - o nada es stdout
      --to formato            formato de salida, o relmu para una paleta
  -f, --force                 reemplaza los archivos de salida que relmu no escribió, sin preguntar
  -h, --help                  muestra esta ayuda
      --option clave=valor    opción del formato como clave=valor, por ejemplo prefix=ember para css (repetible)
      --rules directorio      directorio de paquetes de reglas (por defecto $XDG_CONFIG_HOME/relmu/rules)
      --targets directorio    directorio de destinos declarados (por defecto $XDG_CONFIG_HOME/relmu/targets)
      --templates directorio  directorio de plantillas de Tinted Theming que se renderiza en lugar de --to (plantillas base16 y base24)
      --vocabulary archivo    archivo de vocabulario en lugar del integrado

Opciones globales:
  …

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md#relmu-convert

Informar de un error:
  https://github.com/damian-buho/relmu/issues
```

## relmu env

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

## relmu example

```console
$ relmu example --help
Lista las paletas de ejemplo que incluye relmu, o imprime una para empezar la tuya.

Cada comando de paleta acepta example:<name> donde acepte un archivo de paleta, así los ejemplos funcionan sin ningún archivo a mano. Dusk explica cada clave del formato de paleta en un comentario; Beacon muestra una variante de alto contraste con mínimos elevados.

Palabras usadas aquí:
  palette  Un archivo YAML de relmu: colores con nombre y, por variante, qué color sirve a qué etiqueta.
  variant  Un tema completo dentro de una paleta, con nombre libre: dark, light, high-contrast … Su tipo dice si es oscuro o claro.
  floor    Los dos números que forman un nivel: un ratio WCAG y un Lc de APCA.
relmu glossary <word> dice más.

Ejemplos:
  # lista los ejemplos con sus descripciones
  relmu example
  # copia una para editarla como tu propia paleta
  relmu example dusk > my-palette.yaml
  # comprobar un ejemplo sin guardarlo
  relmu build example:beacon
  # solo nombres, uno por línea
  relmu example --quiet

Uso:
  relmu example [name] [flags]

Opciones:
  …

Opciones globales:
  …

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md#relmu-example

Informar de un error:
  https://github.com/damian-buho/relmu/issues
```

## relmu fix

```console
$ relmu fix --help
Hace que el tema de una aplicación cumpla cada nivel de contraste, en su propio formato.

Para un tema que no hiciste, como uno descargado para tu terminal, cuyo texto cuesta leer sobre su fondo.

Importa el archivo como convert, mueve cada color por debajo de su nivel a la luminosidad más cercana que pasa (el croma y el tono se conservan), imprime cada movimiento en stderr y escribe el tema de vuelta en su propio formato, o en --to. Un archivo de salida va a stdout; varios necesitan --output. --format json o yaml imprime el informe en su lugar: en stderr junto al tema, o en stdout cuando --output escribe el tema en archivos. Sale con 4 y no escribe nada cuando una etiqueta o un texto sobre su fondo no puede alcanzar su nivel. Usa - con --from para leer stdin.

--dry-run no escribe nada y dice qué colores se moverían y qué etiquetas del archivo escrito seguirían por debajo de su nivel; --check además sale con 4 cuando algo se movería, para CI.

Palabras usadas aquí:
  tier                El contraste mínimo que una etiqueta debe mantener en cada fondo en el que se apoya, como ratio WCAG y puntuación APCA.
  tag                 Un papel que juega un color: bg (fondo), fg (texto), accent, error, comment, red … Las aplicaciones piden etiquetas, nunca colores fijos, así que una paleta tematiza cada aplicación.
  text on background  Una etiqueta de texto y el fondo sobre el que se apoya, que deben alcanzar un nivel juntos, como fg sobre bg-selection: el texto seleccionado sigue siendo legible.
  lightness           Cuán claro se ve un color, de 0 % (negro) a 100 % (blanco).
  chroma              Cuán colorido es un color: 0 es gris, más alto es más vivo.
  hue                 A qué familia de color pertenece un color: red, orange, yellow, green … La H de OKLCH, un ángulo de 0 a 360.
  target              Un archivo de aplicación que relmu escribe desde una paleta, como un esquema de colores de Konsole o un tema de VS Code.
  rule pack           Un archivo de reglas (en CEL, un pequeño lenguaje de expresiones) que contiene los niveles, los mínimos y las condiciones.
  vocabulary          Cada etiqueta que relmu conoce, con sus alternativas, su nivel y los nombres que usan los editores para ella.
relmu glossary <word> dice más.

Ejemplos:
  # hacer legible un esquema de Konsole, mismo formato
  relmu fix ember-dark.colorscheme > ember-fixed.colorscheme
  # corrígelo y escribe un tema de kitty
  relmu fix ember-dark.colorscheme --to kitty
  # de una tubería, nombrando el formato de entrada
  relmu fix --from konsole - < ember-dark.colorscheme
  # decir qué colores se moverían, no escribir nada
  relmu fix ember-dark.colorscheme --dry-run
  # falla cuando el tema necesita un arreglo, para CI
  relmu fix ember-dark.colorscheme --check
  # a un directorio, reemplazando archivos de una ejecución anterior
  relmu fix ember-dark.colorscheme --to css --option prefix=ember --output out/ --force
  # con tus propios destinos, paquetes de reglas y vocabulario
  relmu fix ember-dark.colorscheme --targets targets/ --rules rules/ --vocabulary vocabulary.yaml

Uso:
  relmu fix <theme-file> [flags]

Opciones:
      --check               como --dry-run, pero sale con 4 cuando algún color se movería
  -n, --dry-run             decir qué colores se moverían y qué etiquetas seguirían por debajo de su nivel, sin escribir
      --from formato        formato de entrada (por defecto: el que reclama el sufijo del archivo)
  -o, --output directorio   directorio donde escribir los archivos de salida; - o none es stdout
      --to formato          formato de salida (por defecto: el formato de entrada)
  -f, --force               reemplaza los archivos de salida que relmu no escribió, sin preguntar
  -h, --help                muestra esta ayuda
      --option clave=valor  opción del formato como clave=valor, por ejemplo prefix=ember para css (repetible)
      --rules directorio    directorio de paquetes de reglas (por defecto $XDG_CONFIG_HOME/relmu/rules)
      --targets directorio  directorio de destinos declarados (por defecto $XDG_CONFIG_HOME/relmu/targets)
      --vocabulary archivo  archivo de vocabulario en lugar del integrado

Opciones globales:
  …

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md#relmu-fix

Informar de un error:
  https://github.com/damian-buho/relmu/issues
```

## relmu fmt

```console
$ relmu fmt --help
Reescribe cada color de una paleta como oklch() canónico.

Reescribe cada archivo en su sitio y conserva los comentarios. Los colores de la paleta se ordenan por nombre; los colores de variante conservan su orden, porque el primer color que reclama una etiqueta se queda con ella. Usa - para leer stdin y escribir en stdout.

Palabras usadas aquí:
  OKLCH    Un espacio de color donde pasos numéricos iguales parecen pasos iguales: L luminosidad, C croma, H tono.
  tag      Un papel que juega un color: bg (fondo), fg (texto), accent, error, comment, red … Las aplicaciones piden etiquetas, nunca colores fijos, así que una paleta tematiza cada aplicación.
  variant  Un tema completo dentro de una paleta, con nombre libre: dark, light, high-contrast … Su tipo dice si es oscuro o claro.
relmu glossary <word> dice más.

Ejemplos:
  # reescribe cada color como oklch(), en el lugar
  relmu fmt ember.yaml
  # qué archivos cambiarían, sin escribir nada
  relmu fmt --dry-run palettes/*.yaml
  # de una tubería a stdout
  relmu fmt - < ember.yaml
  # empieza tu propia paleta desde un ejemplo y luego ordénala
  relmu example paper > paper.yaml && relmu fmt paper.yaml

Uso:
  relmu fmt <palette.yaml>... [flags]

Opciones:
  -n, --dry-run  informa de qué archivos cambiarían, sin escribir nada
  -h, --help     muestra esta ayuda

Opciones globales:
  …

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md#relmu-fmt

Informar de un error:
  https://github.com/damian-buho/relmu/issues
```

## relmu generate

```console
$ relmu generate --help
Crea una paleta oscura y clara a partir de un color semilla, un conjunto de colores o una imagen.

Ejecuta el esquema de color dinámico de Material sobre la semilla (una imagen da el color que su puntuador elige de ella) y escribe una paleta de relmu: superficies, texto, acento y error del esquema, los tonos de los que se genera cada tono faltante, y warning y success elegidos para que los colores de estado se mantengan separados bajo simulación de visión del color. El argumento es un color, una lista de colores o un archivo de imagen; --from-color, --from-colors y --from-image lo dicen directamente. En una terminal generate muestra los colores de la paleta por variante; por tubería, con --format yaml o hacia --output (como <name>.yaml) escribe la paleta. Sale con 4 y no escribe nada cuando una etiqueta o un texto sobre su fondo queda por debajo de su nivel. Las imágenes son PNG, JPEG, GIF, WebP o TIFF; - lee stdin.

--from-colors conserva exactamente cada color dado: el más oscuro y el más claro son bg y fg (intercambiados en la variante clara), los neutros cercanos a bg sirven las etiquetas de superficie y los demás las de texto, cada color cromático su nombre de tono más cercano, y el más cromático es el acento y el tono del que se genera cada tono faltante. La lista son colores CSS separados por comas, espacios o saltos de línea; - la lee de stdin. --style y --chroma no se aplican.

Estilos: monochrome, neutral, tonal-spot, vibrant, expressive, fidelity, content, rainbow, fruit-salad.
Ajustes de croma, del menos cromático al más: industrial, subtle, muted, normal, vibrant.

Palabras usadas aquí:
  seed colour               El único color del que relmu generate construye toda una paleta.
  Material                  El sistema de color Material Design 3 de Google, que deriva todo un esquema de un solo color semilla.
  tone                      Dos colores de la paleta, normal y brillante, cuya luminosidad y croma copia cada tono generado.
  chroma                    Cuán colorido es un color: 0 es gris, más alto es más vivo.
  tag                       Un papel que juega un color: bg (fondo), fg (texto), accent, error, comment, red … Las aplicaciones piden etiquetas, nunca colores fijos, así que una paleta tematiza cada aplicación.
  serves                    En una paleta, las etiquetas que un color cubre además de aquella bajo la que se lista: accent: {value: amber, serves: [yellow]} hace que amber sea también el yellow.
  hue                       A qué familia de color pertenece un color: red, orange, yellow, green … La H de OKLCH, un ángulo de 0 a 360.
  tier                      El contraste mínimo que una etiqueta debe mantener en cada fondo en el que se apoya, como ratio WCAG y puntuación APCA.
  text on background        Una etiqueta de texto y el fondo sobre el que se apoya, que deben alcanzar un nivel juntos, como fg sobre bg-selection: el texto seleccionado sigue siendo legible.
  status colours            Etiquetas con significados opuestos, como error, warning y success, o líneas añadidas y eliminadas.
  variant                   Un tema completo dentro de una paleta, con nombre libre: dark, light, high-contrast … Su tipo dice si es oscuro o claro.
  colour-vision deficiency  Ver menos diferencias de color que la mayoría.
  rule pack                 Un archivo de reglas (en CEL, un pequeño lenguaje de expresiones) que contiene los niveles, los mínimos y las condiciones.
  vocabulary                Cada etiqueta que relmu conoce, con sus alternativas, su nivel y los nombres que usan los editores para ella.
relmu glossary <word> dice más.

Ejemplos:
  # una paleta entera desde un color: verla y luego guardarla
  relmu generate '#eab308' > mine.yaml
  # desde tu fondo de pantalla
  relmu generate wallpaper.png
  # di directamente que el argumento es un color
  relmu generate --from-color '#eab308'
  # un esquema más vivo con nombre propio
  relmu generate --from-color '#eab308' --style vibrant --name Amber > amber.yaml
  # desde tu fondo de pantalla, atenuado, a un directorio
  relmu generate --from-image wallpaper.png --chroma muted --output palettes/
  # conserva exactamente los colores que ya tienes
  relmu generate --from-colors '#1b1b1f #f7f3ea #8a8178 oklch(68% 0.16 45)' --name Ember
  # la lista de colores desde una tubería
  printf '#1b1b1f\n#f7f3ea\n#e07a3f\n' | relmu generate --from-colors - --name Ember
  # reemplaza una paleta anterior, con tus propios paquetes de reglas y vocabulario
  relmu generate --from-color teal --output palettes/ --force --rules rules/ --vocabulary vocabulary.yaml

Uso:
  relmu generate [<colour> | <colours> | <image>] [flags]

Opciones:
      --from-color colour   colour semilla, cualquier color CSS
      --from-colors list    list de colores CSS conservados tal cual; - lee stdin
      --from-image image    image semilla (PNG, JPEG, GIF, WebP o TIFF); - lee stdin
  -o, --output directorio   directorio donde escribir los archivos de salida; - o none es stdout
      --chroma preset       preset de croma que cada tono generado copia de los tonos (por defecto normal)
  -f, --force               reemplaza los archivos de salida que relmu no escribió, sin preguntar
  -h, --help                muestra esta ayuda
      --name name           name de la paleta (por defecto: el nombre del archivo de imagen, si no el nombre de color más cercano)
      --rules directorio    directorio de paquetes de reglas (por defecto $XDG_CONFIG_HOME/relmu/rules)
      --style style         esquema de Material style (por defecto tonal-spot)
      --vocabulary archivo  archivo de vocabulario en lugar del integrado

Opciones globales:
  …

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md#relmu-generate

Informar de un error:
  https://github.com/damian-buho/relmu/issues
```

## relmu glossary

```console
$ relmu glossary --help
Explica las palabras de color y de relmu que usan la ayuda y los informes.

Sin término, cada entrada. Un término coincide con su nombre u otra grafía (lc encuentra APCA, cvd encuentra colour-vision deficiency); relmu help <term> hace lo mismo.

Ejemplos:
  # cada entrada
  relmu glossary
  # qué significan nivel y tono
  relmu glossary tier tone
  # lo mismo mediante help, con otra grafía
  relmu help lc
  # cada entrada como JSON, para otras herramientas
  relmu glossary --format json

Uso:
  relmu glossary [term]... [flags]

Opciones:
  …

Opciones globales:
  …

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md#relmu-glossary

Informar de un error:
  https://github.com/damian-buho/relmu/issues
```

## relmu gradient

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

## relmu harmony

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

## relmu inspect

```console
$ relmu inspect --help
Describe cada color de una paleta y resume cada variante.

Cada color declarado recibe su pasaporte, los datos que imprime relmu color (completos con --format json). Cada variante muestra luego el gamut más amplio que necesitan sus etiquetas, sus dos nombres de tono más cercanos y si sus etiquetas de estado (error, warning, success) se mantienen separadas bajo simulación de visión del color.

Palabras usadas aquí:
  gamut                     El rango de colores que una pantalla o un formato de archivo puede mostrar.
  hue                       A qué familia de color pertenece un color: red, orange, yellow, green … La H de OKLCH, un ángulo de 0 a 360.
  tag                       Un papel que juega un color: bg (fondo), fg (texto), accent, error, comment, red … Las aplicaciones piden etiquetas, nunca colores fijos, así que una paleta tematiza cada aplicación.
  variant                   Un tema completo dentro de una paleta, con nombre libre: dark, light, high-contrast … Su tipo dice si es oscuro o claro.
  colour-vision deficiency  Ver menos diferencias de color que la mayoría.
  rule pack                 Un archivo de reglas (en CEL, un pequeño lenguaje de expresiones) que contiene los niveles, los mínimos y las condiciones.
  vocabulary                Cada etiqueta que relmu conoce, con sus alternativas, su nivel y los nombres que usan los editores para ella.
relmu glossary <word> dice más.

Ejemplos:
  # el pasaporte de cada color y un resumen por variante
  relmu inspect ember.yaml
  # una paleta de ejemplo, sin necesidad de archivo
  relmu inspect example:meadow
  # los pasaportes completos como JSON
  relmu inspect ember.yaml --format json
  # con tus propios paquetes de reglas y vocabulario
  relmu inspect ember.yaml --rules rules/ --vocabulary vocabulary.yaml

Uso:
  relmu inspect <palette.yaml> [flags]

Opciones:
  -h, --help                muestra esta ayuda
      --rules directorio    directorio de paquetes de reglas (por defecto $XDG_CONFIG_HOME/relmu/rules)
      --vocabulary archivo  archivo de vocabulario en lugar del integrado

Opciones globales:
  …

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md#relmu-inspect

Informar de un error:
  https://github.com/damian-buho/relmu/issues
```

## relmu mix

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

## relmu name

```console
$ relmu name --help
Nombra un color: nombre del tono, paso de la rueda, entrada más cercana de cada conjunto con nombre y de una paleta.

Cada nombre dice cuán cerca está, desde igual al ojo (ΔE00 por debajo de 1, CIEDE2000) hasta lejano; --format json da los números. Los conjuntos con nombre son los integrados (CSS, X11, xkcd, ISCC–NBS, Tailwind …), archivos *.tsv en $XDG_DATA_HOME/relmu/names y el directorio names de cada paquete. Con --palette, la etiqueta más cercana de cada variante: a qué papel de tu paleta se parece más el color.

Palabras usadas aquí:
  hue         A qué familia de color pertenece un color: red, orange, yellow, green … La H de OKLCH, un ángulo de 0 a 360.
  hue wheel   El círculo de 360° de tonos cortado en 24 pasos de 15°, etiquetados h000, h015 … h345, para aplicaciones que piden un tono por ángulo.
  named set   Una lista de nombres de colores con sus colores (CSS, X11, xkcd, ISCC–NBS, Tailwind …).
  ΔE          Cuán diferentes se ven dos colores.
  pack        Un directorio de complementos que relmu encuentra por sí mismo: formatos extra de aplicaciones (destinos), paquetes de reglas, conjuntos con nombre y paletas.
  tag         Un papel que juega un color: bg (fondo), fg (texto), accent, error, comment, red … Las aplicaciones piden etiquetas, nunca colores fijos, así que una paleta tematiza cada aplicación.
  variant     Un tema completo dentro de una paleta, con nombre libre: dark, light, high-contrast … Su tipo dice si es oscuro o claro.
  vocabulary  Cada etiqueta que relmu conoce, con sus alternativas, su nivel y los nombres que usan los editores para ella.
relmu glossary <word> dice más.

Ejemplos:
  # nombre de tono, paso de rueda y el nombre más cercano de cada conjunto
  relmu name '#eab308'
  # solo los nombres de xkcd y CSS
  relmu name gold --set xkcd --set css
  # la etiqueta más cercana de una paleta, solo la variante oscura
  relmu name '#e0a030' --palette ember.yaml --variant dark
  # contra una paleta de ejemplo
  relmu name '#3b82f6' --palette example:dusk
  # con tu propio vocabulario de etiquetas
  relmu name teal --palette ember.yaml --vocabulary vocabulary.yaml

Uso:
  relmu name <colour> [flags]

Opciones:
      --palette file        también la etiqueta más cercana de esta paleta file
      --set set             solo este conjunto con nombre set; repítelo para más
  -h, --help                muestra esta ayuda
      --variant variant     solo esta variante variant de la paleta
      --vocabulary archivo  archivo de vocabulario en lugar del integrado

Opciones globales:
  …

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md#relmu-name

Informar de un error:
  https://github.com/damian-buho/relmu/issues
```

## relmu notices

```console
$ relmu notices --help
Imprime las licencias y avisos del código y los datos que incluye relmu.

Ejemplos:
  # guarda cada licencia y atribución en un archivo
  relmu notices > notices.txt

Uso:
  relmu notices [flags]

Opciones:
  …

Opciones globales:
  …

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md#relmu-notices

Informar de un error:
  https://github.com/damian-buho/relmu/issues
```

## relmu pack

```console
$ relmu pack --help
Lista y comprueba los paquetes que relmu encuentra.

Un paquete es un directorio de complementos que relmu encuentra por sí mismo, como un plugin: formatos de aplicaciones, reglas, nombres de colores y paletas que alguien comparte.

Un paquete es un directorio con un pack.yaml; sus subdirectorios targets y rules se suman a build y convert, su subdirectorio names añade conjuntos con nombre (*.tsv) a relmu name, y una paleta en su subdirectorio palettes se construye como pack:<pack>/<palette>. Los paquetes se buscan en $XDG_CONFIG_HOME/relmu/packs, $XDG_DATA_HOME/relmu/packs y .relmu/packs del directorio superior más cercano que contenga .relmu; un nombre que aparece dos veces es un error. RELMU_NO_PACKS=1 desactiva los paquetes.

Palabras usadas aquí:
  pack       Un directorio de complementos que relmu encuentra por sí mismo: formatos extra de aplicaciones (destinos), paquetes de reglas, conjuntos con nombre y paletas.
  target     Un archivo de aplicación que relmu escribe desde una paleta, como un esquema de colores de Konsole o un tema de VS Code.
  rule pack  Un archivo de reglas (en CEL, un pequeño lenguaje de expresiones) que contiene los niveles, los mínimos y las condiciones.
  named set  Una lista de nombres de colores con sus colores (CSS, X11, xkcd, ISCC–NBS, Tailwind …).
  palette    Un archivo YAML de relmu: colores con nombre y, por variante, qué color sirve a qué etiqueta.
relmu glossary <word> dice más.

Ejemplos:
  # qué paquetes encuentra relmu y dónde
  relmu pack list
  # carga todo lo que contienen, fallando en el primer archivo roto
  relmu pack check

Uso:
  relmu pack <comando> [opciones]

Comandos:
  check  Carga cada destino, paquete de reglas y paleta de cada paquete, y falla en el primero roto
  list   Lista los paquetes que relmu encuentra y de dónde viene cada uno

Opciones:
  …

Opciones globales:
  …

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md#relmu-pack

Informar de un error:
  https://github.com/damian-buho/relmu/issues

Ejecuta relmu pack <comando> --help para ver las opciones de un comando.
```

## relmu pack check

```console
$ relmu pack check --help
Carga cada destino, paquete de reglas y paleta de cada paquete, y falla en el primero roto.

Ejemplos:
  # carga los destinos, paquetes de reglas, conjuntos con nombre y paletas de cada paquete
  relmu pack check
  # registra cada archivo a medida que se lee
  relmu pack check --verbose

Uso:
  relmu pack check [flags]

Opciones:
  …

Opciones globales:
  …

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md#relmu-pack-check

Informar de un error:
  https://github.com/damian-buho/relmu/issues
```

## relmu pack list

```console
$ relmu pack list --help
Lista los paquetes que relmu encuentra y de dónde viene cada uno.

Ejemplos:
  # cada paquete con su licencia y contenido
  relmu pack list
  # lo mismo como JSON, para scripts
  relmu pack list --format json
  # solo nombres de paquetes
  relmu pack list --quiet

Uso:
  relmu pack list [flags]

Opciones:
  …

Opciones globales:
  …

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md#relmu-pack-list

Informar de un error:
  https://github.com/damian-buho/relmu/issues
```

## relmu recolor

```console
$ relmu recolor --help
Recolorea una imagen con una paleta, o escribe la transformación como Hald CLUT.

Cada color de la variante de la paleta es un destino. El método gaussiano da a cada píxel la media OKLab de los destinos ponderada por exp(−(ΔE/sigma)²), una mezcla suave; nearest lo ajusta al destino más cercano, para colores planos duros. --keep-lightness conserva la luminosidad de cada píxel, así sobrevive el sombreado. --hald escribe la misma transformación como PNG de Hald CLUT (nivel n: n² pasos por canal) que aplican GIMP, darktable, ImageMagick y ffmpeg. Las imágenes son PNG, JPEG, GIF, WebP o TIFF; el resultado es un PNG en stdout, o en --output como <image>-<palette>-<variant>.png.

Palabras usadas aquí:
  palette     Un archivo YAML de relmu: colores con nombre y, por variante, qué color sirve a qué etiqueta.
  variant     Un tema completo dentro de una paleta, con nombre libre: dark, light, high-contrast … Su tipo dice si es oscuro o claro.
  Hald CLUT   Una imagen que codifica una transformación de color.
  OKLCH       Un espacio de color donde pasos numéricos iguales parecen pasos iguales: L luminosidad, C croma, H tono.
  ΔE          Cuán diferentes se ven dos colores.
  lightness   Cuán claro se ve un color, de 0 % (negro) a 100 % (blanco).
  hue         A qué familia de color pertenece un color: red, orange, yellow, green … La H de OKLCH, un ángulo de 0 a 360.
  chroma      Cuán colorido es un color: 0 es gris, más alto es más vivo.
  rule pack   Un archivo de reglas (en CEL, un pequeño lenguaje de expresiones) que contiene los niveles, los mínimos y las condiciones.
  vocabulary  Cada etiqueta que relmu conoce, con sus alternativas, su nivel y los nombres que usan los editores para ella.
relmu glossary <word> dice más.

Ejemplos:
  # recolorea un fondo de pantalla con una paleta
  relmu recolor --palette ember.yaml wallpaper.png > ember-wallpaper.png
  # colores planos: cada píxel se ajusta al más cercano de la variante clara
  relmu recolor --palette ember.yaml --variant light --method nearest wallpaper.png --output out/
  # conserva el sombreado, cambia solo los colores
  relmu recolor --palette example:dusk --keep-lightness wallpaper.png > dusk-wallpaper.png
  # una mezcla más suave, que reemplaza un resultado anterior
  relmu recolor -p ember.yaml --sigma 0.15 wallpaper.png --output out/ --force
  # la misma transformación como Hald CLUT para GIMP, darktable o ffmpeg
  relmu recolor --palette ember.yaml --hald 8 --output luts/
  # con tus propios paquetes de reglas y vocabulario
  relmu recolor -p ember.yaml --rules rules/ --vocabulary vocabulary.yaml --hald 4 > lut.png

Uso:
  relmu recolor --palette <palette.yaml> (<image> | --hald <level>) [flags]

Opciones:
      --hald level          escribe un Hald CLUT de este level (2…16) en vez de recolorear una imagen
  -o, --output directorio   directorio donde escribir los archivos de salida; - o none es stdout
  -p, --palette file        file de paleta cuyos colores toma la imagen
  -f, --force               reemplaza los archivos de salida que relmu no escribió, sin preguntar
  -h, --help                muestra esta ayuda
      --keep-lightness      conserva la luminosidad de cada píxel y transforma solo su tono y croma
      --method method       method: gaussian o nearest (por defecto gaussian)
      --rules directorio    directorio de paquetes de reglas (por defecto $XDG_CONFIG_HOME/relmu/rules)
      --sigma distance      ancho gaussiano como distance en OKLab (por defecto 0.08)
      --variant variant     variant de la paleta (por defecto: la primera)
      --vocabulary archivo  archivo de vocabulario en lugar del integrado

Opciones globales:
  …

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md#relmu-recolor

Informar de un error:
  https://github.com/damian-buho/relmu/issues
```

## relmu scale

```console
$ relmu scale --help
Crea una rampa de luminosidad 100…900, o pasos que alcancen ratios de contraste sobre un fondo.

La rampa son nueve matices de un color, 100 el más claro y 900 el más oscuro, como los nombran sistemas de diseño como Tailwind; el tono se conserva y el croma se reduce donde una pantalla no puede mostrar el matiz. Con --on, relmu encuentra en cambio el matiz que alcanza cada ratio de contraste sobre ese fondo, para texto que debe seguir siendo legible.

Palabras usadas aquí:
  lightness       Cuán claro se ve un color, de 0 % (negro) a 100 % (blanco).
  hue             A qué familia de color pertenece un color: red, orange, yellow, green … La H de OKLCH, un ángulo de 0 a 360.
  chroma          Cuán colorido es un color: 0 es gris, más alto es más vivo.
  contrast ratio  La medida de contraste de WCAG 2, de 1:1 (mismo color) a 21:1 (negro sobre blanco).
relmu glossary <word> dice más.

Ejemplos:
  # nueve matices de naranja
  relmu scale orange
  # los azules legibles sobre blanco a 3, 4.5 y 7 a 1
  relmu scale '#3b82f6' --on white --ratio 3 --ratio 4.5 --ratio 7
  # los ratios por defecto sobre un fondo oscuro
  relmu scale teal --on '#0c0e12'

Uso:
  relmu scale <colour> [flags]

Opciones:
      --on fondo     color de fondo con el que deben contrastar los pasos
      --ratio ratio  ratio WCAG que debe alcanzar un paso sobre --on (repetible; por defecto 3, 4.5, 7)
  -h, --help         muestra esta ayuda

Opciones globales:
  …

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md#relmu-scale

Informar de un error:
  https://github.com/damian-buho/relmu/issues
```

## relmu spectrum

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

## relmu use

```console
$ relmu use --help
Tematiza tus aplicaciones con una paleta y cámbialas a ella.

use escribe cada variante de la paleta como los archivos de tema de cada aplicación, en el lugar donde la aplicación los lee, y añade la paleta y esos destinos a la configuración del host, para que un relmu build posterior los reescriba. Cada destino que la configuración del host ya lista para la paleta también se reescribe, manteniendo todas sus aplicaciones en el mismo tema; --for elige las aplicaciones añadidas y cambiadas. Una paleta de ejemplo o de paquete se copia primero a $XDG_CONFIG_HOME/relmu/palettes/ para que la edites; tu propio archivo se queda donde está.

Luego cambia cada aplicación a la primera variante, o a --variant; las aplicaciones que siguen el ajuste claro u oscuro del sistema reciben ambas. Cambiar edita la propia configuración de la aplicación, así que use pregunta una vez en una terminal; --yes cambia sin preguntar, --dry-run muestra cada cambio y no hace ninguno. Sin --for, use ofrece las aplicaciones que encuentra en esta máquina, en orden de tabla (terminales, editores, gráficos, shells), marcando las que aún no tienen directorio de configuración.

Palabras usadas aquí:
  palette      Un archivo YAML de relmu: colores con nombre y, por variante, qué color sirve a qué etiqueta.
  variant      Un tema completo dentro de una paleta, con nombre libre: dark, light, high-contrast … Su tipo dice si es oscuro o claro.
  pack         Un directorio de complementos que relmu encuentra por sí mismo: formatos extra de aplicaciones (destinos), paquetes de reglas, conjuntos con nombre y paletas.
  host config  $XDG_CONFIG_HOME/relmu/config.yaml: qué paleta va a qué archivo de cada aplicación en esta máquina.
  target       Un archivo de aplicación que relmu escribe desde una paleta, como un esquema de colores de Konsole o un tema de VS Code.
  rule pack    Un archivo de reglas (en CEL, un pequeño lenguaje de expresiones) que contiene los niveles, los mínimos y las condiciones.
  vocabulary   Cada etiqueta que relmu conoce, con sus alternativas, su nivel y los nombres que usan los editores para ella.
relmu glossary <word> dice más.

Ejemplos:
  # tematiza kitty y Zed con tu paleta
  relmu use ember.yaml --for kitty,zed --yes
  # aplicar el tema a cada aplicación encontrada aquí
  relmu use example:dusk --for all --yes
  # empieza desde un ejemplo: copiado para editar y luego usado
  relmu use example:dusk --for ghostty --yes
  # cambia a la variante clara
  relmu use ember.yaml --for kitty --variant light --yes
  # muestra qué cambiaría, sin cambiar nada
  relmu use ember.yaml --for kitty,zed --dry-run
  # reemplaza archivos de tema que relmu no escribió
  relmu use ember.yaml --for kitty --yes --force
  # con tus propios paquetes de reglas, destinos y vocabulario
  relmu use ember.yaml --for kitty --yes --rules rules/ --targets targets/ --vocabulary vocabulary.yaml

Uso:
  relmu use <palette> [flags]

Opciones:
  -n, --dry-run             di qué se escribiría y cambiaría, sin cambiar nada
      --for apps            las apps que añadir y cambiar, separadas por comas, o all para cada aplicación encontrada aquí (por defecto: preguntar entre las encontradas)
  -f, --force               reemplaza archivos de tema que relmu no escribió, sin preguntar
  -h, --help                muestra esta ayuda
      --rules directorio    directorio de paquetes de reglas (por defecto $XDG_CONFIG_HOME/relmu/rules)
      --targets directorio  directorio de destinos declarados (por defecto $XDG_CONFIG_HOME/relmu/targets)
      --variant variant     la variant a la que cambian las aplicaciones (por defecto: la primera)
      --vocabulary archivo  archivo de vocabulario en lugar del integrado
  -y, --yes                 cambia las aplicaciones sin preguntar

Opciones globales:
  …

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md#relmu-use

Informar de un error:
  https://github.com/damian-buho/relmu/issues
```
<!-- textlint-enable -->
