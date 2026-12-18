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
One palette for every app’s theme, every text readable.

Keep your colours in one palette file that says what each colour is for (background, text, accent, error …). build checks every text stays readable on its background; use writes each app’s theme from the palette and switches the app to it. Single colours have their own commands: relmu color, contrast, mix, scale and more.

New here? relmu example lists palettes to try, relmu glossary explains every colour word.

Ejemplos:
  # is every text of an example palette readable?
  relmu build example:dusk
  # theme kitty with it and switch kitty to it
  relmu use example:dusk --for kitty --yes
  # make your own palette from one colour
  relmu generate '#eab308' > mine.yaml
  # is this text readable on this background, and if not, what is?
  relmu contrast '#999' white

Uso:
  relmu <comando> [opciones]

Comandos de color:
  color     Muestra un color en todos los modelos de color, su gamut y su contraste sobre negro y blanco
  contrast  Mide el contraste WCAG 2 y APCA de un color sobre un fondo
  gradient  Imprime puntos equidistantes entre dos colores
  mix       Mezcla dos colores como color-mix() de CSS
  name      Nombra un color: nombre del tono, paso de la rueda, entrada más cercana de cada conjunto con nombre y de una paleta
  scale     Crea una rampa de luminosidad 100…900, o pasos que alcancen ratios de contraste sobre un fondo
  spectrum  Imprime el espectro visible: el color, la frecuencia y la energía del fotón de cada longitud de onda

Comandos de paleta:
  apply     Build every palette of the host config and write all its targets
  build     Resuelve cada etiqueta de una paleta, exige a cada una su nivel de contraste e informa
  convert   Convierte el tema de una aplicación a otro formato, color por color
  env       Print every tag of a palette variant as shell variables
  example   List the example palettes relmu ships, or print one to start your own from
  fix       Hace que el tema de una aplicación cumpla cada nivel de contraste, en su propio formato
  fmt       Reescribe cada color de una paleta como oklch() canónico
  generate  Make a dark and light palette from a seed colour, a set of colours or an image
  inspect   Describe cada color de una paleta y resume cada variante
  pack      Lista y comprueba los paquetes que relmu encuentra
  recolor   Recolour an image to a palette, or write the mapping as a Hald CLUT
  use       Theme your apps with a palette and switch them to it

Comandos de la herramienta:
  check-updates  Compara esta versión con la última versión publicada (una solicitud HTTPS a kiota.ch)
  completion     Print the tab-completion script for bash, zsh or fish
  glossary       Explain the colour and relmu words the help and reports use
  help           Show the help of relmu or of one command, or explain a word
  notices        Print the licences and notices of the code and data relmu ships

Opciones:
      --format human|json|yaml|markdown|tsv  output format: human for a terminal, json or yaml for scripts, markdown for documents, tsv for one tab-separated record per line (por defecto human)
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
Build every palette of the host config and write all its targets.

apply builds each palette the host config ($XDG_CONFIG_HOME/relmu/config.yaml) lists with targets, renders every target, then writes them all. Nothing is written when any palette has text below its tier, when two targets would write the same file or the same marker region, or when a file relmu did not write would be replaced without --force.

After writing, apply runs the hooks of each target whose file changed, in config order. A hook sees every tag of the target’s variant as RELMU_<TAG>_HEX and RELMU_<TAG>_R, _G and _B (0–255), plus RELMU_PALETTE, RELMU_VARIANT, RELMU_TARGET and RELMU_OUTPUT. Exits 8 when a hook fails or runs past --hook-timeout; the other hooks still run.

Words used here:
  tag          A role a colour plays: bg (background), fg (text), accent, error, comment, red … Apps ask for tags, never for fixed colours, so one palette themes every app.
  variant      One complete theme inside a palette, named freely: dark, light, high-contrast … Its kind says whether it is dark or light.
  tier         The least contrast a tag must keep on every background it sits on, as a WCAG ratio and an APCA score.
  host config  $XDG_CONFIG_HOME/relmu/config.yaml: which palette goes to which app file on this machine.
  target       An app file relmu writes from a palette, such as a Konsole colour scheme or a VS Code theme.
  hook         A command the host config runs after relmu apply changed a target’s file, such as one that tells the app to reload its theme.
  rule pack    A file of rules (in CEL, a small expression language) holding the tiers, floors and gates.
  vocabulary   Every tag relmu knows, with its fallbacks, tier and the names editors use for it.
relmu glossary <word> says more.

Ejemplos:
  # theme every app the host config lists
  relmu apply
  # say which files would change and which hooks would run, write nothing
  relmu apply --dry-run
  # replace app files relmu did not write, without asking
  relmu apply --force
  # write the files but run no hook
  relmu apply --no-hooks
  # give slow hooks a minute each
  relmu apply --hook-timeout 1m
  # with your own rule packs, targets and vocabulary
  relmu apply --rules rules/ --targets targets/ --vocabulary vocabulary.yaml

Uso:
  relmu apply [flags]

Opciones:
  -n, --dry-run                render the targets and say which files would change and which hooks would run, without writing
  -f, --force                  reemplaza los archivos de destino que relmu no escribió, sin preguntar
  -h, --help                   muestra esta ayuda
      --hook-timeout duration  stop a hook still running after this duration (por defecto 30s)
      --no-hooks               write the targets but run none of their hooks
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

For each variant, build works out the colour of every tag (bg, fg, accent, red …): the colour that serves it, else its fallback, else one generated from the tone. It then checks that every text tag stays readable on each background it sits on, adjusting lightness where it falls short.

Prints a summary with every tag and text on background below its tier, the full report with --all, or --format json, yaml or markdown. Exits 4 when a tiered tag or a palette’s text on background stays below its tier. Rule packs in the rules directory replace the embedded ones of the same name. Use - to read the palette from stdin, example:<name> for an example palette.

Cuando la configuración del host ($XDG_CONFIG_HOME/relmu/config.yaml) incluye el archivo de paleta, build escribe entonces todos sus destinos, ya sea un archivo completo o la región entre sus marcadores; no se escribe nada mientras algo quede por debajo de su nivel.

Words used here:
  tag                 A role a colour plays: bg (background), fg (text), accent, error, comment, red … Apps ask for tags, never for fixed colours, so one palette themes every app.
  variant             One complete theme inside a palette, named freely: dark, light, high-contrast … Its kind says whether it is dark or light.
  serves              In a palette, the tags a colour fills beyond the one it is listed under: accent: {value: amber, serves: [yellow]} makes amber the yellow too.
  fallback            Where a tag no colour serves borrows its colour: info falls back to blue, then cyan, then accent.
  tone                Two palette colours, normal and bright, whose lightness and chroma every generated hue copies.
  tier                The least contrast a tag must keep on every background it sits on, as a WCAG ratio and an APCA score.
  adjustment          A change build makes to a colour so text stays readable: lighter or darker until it reaches its tier, or a little more colourful so two hues stay apart.
  text on background  A text tag and the background it sits on, which must reach a tier together, such as fg on bg-selection: selected text stays readable.
  rule pack           A file of rules (in CEL, a small expression language) holding the tiers, floors and gates.
  host config         $XDG_CONFIG_HOME/relmu/config.yaml: which palette goes to which app file on this machine.
  target              An app file relmu writes from a palette, such as a Konsole colour scheme or a VS Code theme.
  vocabulary          Every tag relmu knows, with its fallbacks, tier and the names editors use for it.
relmu glossary <word> says more.

Ejemplos:
  # is every text of this palette readable?
  relmu build ember.yaml
  # try an example palette, no file needed
  relmu build example:beacon
  # the full report: every tag, text on background and adjustment
  relmu build ember.yaml --all
  # say which app files would change, write nothing
  relmu build ember.yaml --dry-run
  # replace app files relmu did not write, without asking
  relmu build ember.yaml --force
  # the report as JSON, for scripts
  relmu build ember.yaml --format json
  # read the palette from a pipe
  relmu build - < ember.yaml
  # with your own rule packs, targets and vocabulary
  relmu build ember.yaml --rules rules/ --targets targets/ --vocabulary vocabulary.yaml

Uso:
  relmu build <palette.yaml> [flags]

Opciones:
  -a, --all                 print the full report: every tag, text on background, look-alike colour and adjustment
  -n, --dry-run             renderiza los destinos e indica qué archivos cambiarían, sin escribir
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
  # is a newer relmu out?
  relmu check-updates
  # only the answer, waiting up to 30 seconds on a slow line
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

A colour is any CSS colour: a hex code (#eab308), rgb(), hsl(), oklch(), color(display-p3 …) or a name (gold). Below the notations come the gamuts that hold it, its nearest names, and how readable it is as text on black and on white.

Toda notación impresa se puede leer de nuevo como entrada. Modelos: hex, rgb, srgb, srgb-linear, display-p3, dci-p3, a98-rgb, prophoto-rgb, rec2020, acescg, hsl, hsv, hsi, hwb, hcg, cmy, cmyk, ryb, xyz-d65, xyz-d50, xyy, lab, lch, lab-d65, lch-d65, luv, lchuv, hsluv, hpluv, hunter-lab, oklab, oklch, okhsl, okhsv, cam16-ucs, hct, jzazbz, jzczhz, ictcp, yiq, yuv, ycbcr-601, ycbcr-709, ycbcr-2020, ycocg, ansi256, ansi16.

Words used here:
  colour model  A way to write a colour as numbers: hex, rgb(), hsl(), oklch() and many more.
  gamut         The range of colours a screen or file format can show.
  OKLCH         A colour space where equal number steps look like equal steps: L lightness, C chroma, H hue.
  sRGB          The standard colour space of screens and the web.
relmu glossary <word> says more.

Ejemplos:
  # a hex code in every notation
  relmu color '#eab308'
  # a CSS name, only its OKLCH notation
  relmu color gold --to oklch
  # a wide-gamut red in Material’s HCT
  relmu color 'color(display-p3 1 0 0)' --to hct
  # everything as JSON, for scripts
  relmu color 'oklch(70% 0.3 150)' --format json
  # one notation per line, tab-separated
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

Both say how readable text in the first colour is on the second: WCAG 2 as a ratio from 1:1 to 21:1, APCA as an Lc score. contrast then says what the pair suits and, for every use it is too faint for, the closest colour of the same hue that would do with the numbers it reaches, the closest background instead, and the closest readable pair.

Tiers are the floors of the rule packs, strictest first (WCAG ratio / APCA Lc): body 7/75, text 4.5/60, dim 3/45, legible 3/30, and the syntax-role tiers critical, structural, semantic, contextual and ambient. With --tier, contrast checks that one tier: a pair below it exits 4 and shows the colours that reach it.

Words used here:
  contrast ratio  WCAG 2’s contrast measure, from 1:1 (same colour) to 21:1 (black on white).
  APCA            Accessible Perceptual Contrast Algorithm, a newer contrast measure tuned to how people read.
  tier            The least contrast a tag must keep on every background it sits on, as a WCAG ratio and an APCA score.
  floor           The two numbers that make a tier: a WCAG ratio and an APCA Lc.
  rule pack       A file of rules (in CEL, a small expression language) holding the tiers, floors and gates.
relmu glossary <word> says more.

Ejemplos:
  # how readable is brown text on cream?
  relmu contrast '#7a5c21' '#fcf9f0'
  # exit 4 unless gold on black suits body text
  relmu contrast gold black --tier body
  # the numbers alone, tab-separated, for scripts
  relmu contrast white '#3b82f6' --format tsv

Uso:
  relmu contrast <foreground> <background> [flags]

Opciones:
      --tier tier  exit 4 unless the pair reaches this tier: body, text, dim, legible, critical, structural, semantic, contextual or ambient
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

A format is one app’s theme file (konsole, kitty, vscode …); the list below marks the ones relmu also reads. --to relmu turns any theme into a palette you can edit, check and build.

Imports the file in the format its suffix names (or --from), keeps every colour as declared and exports it with --to; --to relmu writes a relmu palette. One output file goes to stdout; a format writing several needs --output, else convert stops with a usage error naming them before it writes anything. Colours below their tier are counted on stderr and never change the exit code; an exporter that refuses a colour exits 4. Use - with --from to read stdin.

A relmu palette (a .yaml palette, example:<name>, pack:<pack>/<palette> or --from relmu) is resolved as build does, adjustments included, so the files equal what build writes.

--templates renderiza un repositorio de plantillas de Tinted Theming en lugar de --to: cada plantilla base16 y base24, cada archivo en su propia ruta bajo --output.

Formats (← also read by --from), with the apps relmu use themes through them:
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

Words used here:
  tier        The least contrast a tag must keep on every background it sits on, as a WCAG ratio and an APCA score.
  target      An app file relmu writes from a palette, such as a Konsole colour scheme or a VS Code theme.
  base16      A theme standard of 16 numbered colours (base00 … base0F) that hundreds of app templates read; base24 adds eight.
  palette     A relmu YAML file: named colours, and per variant which colour serves which tag.
  rule pack   A file of rules (in CEL, a small expression language) holding the tiers, floors and gates.
  vocabulary  Every tag relmu knows, with its fallbacks, tier and the names editors use for it.
  pack        A directory of add-ons relmu finds by itself: extra app formats (targets), rule packs, named sets and palettes.
  adjustment  A change build makes to a colour so text stays readable: lighter or darker until it reaches its tier, or a little more colourful so two hues stay apart.
relmu glossary <word> says more.

Ejemplos:
  # a Konsole scheme as an OpenCode theme, on stdout
  relmu convert ember-dark.colorscheme --to opencode
  # any theme as a relmu palette to edit and build
  relmu convert ember-dark.colorscheme --to relmu > ember-copy.yaml
  # an example palette as kitty themes, one per variant
  relmu convert example:dusk --to kitty --output out/
  # from a pipe, naming the input format
  relmu convert --from konsole --to jetbrains --output out/ - < ember-dark.colorscheme
  # CSS custom properties with your own prefix
  relmu convert ember-dark.colorscheme --to css --option prefix=ember
  # into a directory, replacing files from an earlier run
  relmu convert ember-dark.colorscheme --to kitty --output out/ --force
  # every base16 template of a Tinted Theming checkout
  relmu convert ember-dark.colorscheme --templates ~/src/tinted-terminal --output out/
  # with your own targets, rule packs and vocabulary
  relmu convert ember-dark.colorscheme --to kitty --targets targets/ --rules rules/ --vocabulary vocabulary.yaml

Uso:
  relmu convert <theme-file> [flags]

Opciones:
      --from formato          formato de entrada (por defecto: el que reclama el sufijo del archivo)
  -o, --output directory      directory to write the output files into, or the `file` (a path with a suffix) for a one-file format; - or none is stdout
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
Print every tag of a palette variant as shell variables.

Each tag becomes RELMU_<TAG>_HEX and RELMU_<TAG>_R, _G and _B (0–255), the tag upper-cased with every other character as _. --shell picks sh (export NAME=value) or fish (set -gx NAME value); --format json or yaml prints them as one object. Like build, env prints nothing and exits 4 when text stays below its tier. Use - to read the palette from stdin, example:<name> for an example palette.

Words used here:
  tag         A role a colour plays: bg (background), fg (text), accent, error, comment, red … Apps ask for tags, never for fixed colours, so one palette themes every app.
  variant     One complete theme inside a palette, named freely: dark, light, high-contrast … Its kind says whether it is dark or light.
  tier        The least contrast a tag must keep on every background it sits on, as a WCAG ratio and an APCA score.
  rule pack   A file of rules (in CEL, a small expression language) holding the tiers, floors and gates.
  vocabulary  Every tag relmu knows, with its fallbacks, tier and the names editors use for it.
relmu glossary <word> says more.

Ejemplos:
  # load the first variant into this shell
  eval "$(relmu env ember.yaml)"
  # the light variant for fish, saved to source later
  relmu env ember.yaml --variant light --shell fish > ember-light.fish
  # every variable as JSON
  relmu env example:beacon --format json
  # with your own rule packs and vocabulary
  relmu env ember.yaml --rules rules/ --vocabulary vocabulary.yaml

Uso:
  relmu env <palette.yaml> [flags]

Opciones:
  -h, --help                muestra esta ayuda
      --rules directorio    directorio de paquetes de reglas (por defecto $XDG_CONFIG_HOME/relmu/rules)
      --shell shell         the shell syntax: sh or fish (por defecto sh)
      --variant variant     the variant to print: a name, dark or light (default the palette’s first)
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
List the example palettes relmu ships, or print one to start your own from.

Every palette command takes example:<name> wherever it takes a palette file, so the examples work with no file at hand. Dusk explains every key of the palette format in a comment; Beacon shows a high-contrast variant with raised floors.

Words used here:
  palette  A relmu YAML file: named colours, and per variant which colour serves which tag.
  variant  One complete theme inside a palette, named freely: dark, light, high-contrast … Its kind says whether it is dark or light.
  floor    The two numbers that make a tier: a WCAG ratio and an APCA Lc.
relmu glossary <word> says more.

Ejemplos:
  # list the examples with their descriptions
  relmu example
  # copy one to edit as your own palette
  relmu example dusk > my-palette.yaml
  # check an example without saving it
  relmu build example:beacon
  # names only, one per line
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

For a theme you did not make, such as one downloaded for your terminal, whose text is hard to read on its background.

Imports the file as convert does, moves each colour below its tier to the nearest lightness that passes (chroma and hue stay), prints every move to stderr and writes the theme back in its own format, or in --to. One output file goes to stdout, several need --output. --format json or yaml prints the report instead: on stderr beside the theme, or on stdout when --output writes the theme to files. Exits 4 and writes nothing when a tag or a text on its background cannot reach its tier. Use - with --from to read stdin.

Words used here:
  tier                The least contrast a tag must keep on every background it sits on, as a WCAG ratio and an APCA score.
  tag                 A role a colour plays: bg (background), fg (text), accent, error, comment, red … Apps ask for tags, never for fixed colours, so one palette themes every app.
  text on background  A text tag and the background it sits on, which must reach a tier together, such as fg on bg-selection: selected text stays readable.
  lightness           How light a colour looks, from 0 % (black) to 100 % (white).
  chroma              How colourful a colour is: 0 is grey, higher is more vivid.
  hue                 Which colour family a colour is: red, orange, yellow, green … The H of OKLCH, an angle from 0 to 360.
  target              An app file relmu writes from a palette, such as a Konsole colour scheme or a VS Code theme.
  rule pack           A file of rules (in CEL, a small expression language) holding the tiers, floors and gates.
  vocabulary          Every tag relmu knows, with its fallbacks, tier and the names editors use for it.
relmu glossary <word> says more.

Ejemplos:
  # make a Konsole scheme readable, same format
  relmu fix ember-dark.colorscheme > ember-fixed.colorscheme
  # fix it and write a kitty theme
  relmu fix ember-dark.colorscheme --to kitty
  # from a pipe, naming the input format
  relmu fix --from konsole - < ember-dark.colorscheme
  # into a directory, replacing files from an earlier run
  relmu fix ember-dark.colorscheme --to css --option prefix=ember --output out/ --force
  # with your own targets, rule packs and vocabulary
  relmu fix ember-dark.colorscheme --targets targets/ --rules rules/ --vocabulary vocabulary.yaml

Uso:
  relmu fix <theme-file> [flags]

Opciones:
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

Words used here:
  OKLCH    A colour space where equal number steps look like equal steps: L lightness, C chroma, H hue.
  tag      A role a colour plays: bg (background), fg (text), accent, error, comment, red … Apps ask for tags, never for fixed colours, so one palette themes every app.
  variant  One complete theme inside a palette, named freely: dark, light, high-contrast … Its kind says whether it is dark or light.
relmu glossary <word> says more.

Ejemplos:
  # rewrite every colour as oklch(), in place
  relmu fmt ember.yaml
  # which files would change, writing nothing
  relmu fmt --dry-run palettes/*.yaml
  # from a pipe to stdout
  relmu fmt - < ember.yaml
  # start your own palette from an example, then tidy it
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
Make a dark and light palette from a seed colour, a set of colours or an image.

Runs Material’s dynamic colour scheme on the seed (an image gives the colour Material’s scorer picks from it) and writes a relmu palette: surfaces, text, accent and error from the scheme, the tones every missing hue is generated from, and warning and success picked so the status colours stay apart under colour-vision simulation. The argument is a colour, a list of colours or an image file; --from-color, --from-colors and --from-image say which outright. On a terminal generate shows the palette’s colours per variant; piped, with --format yaml or into --output (as <name>.yaml) it writes the palette. Exits 4 and writes nothing when a tag or a text on its background stays below its tier. Images are PNG, JPEG, GIF, WebP or TIFF; - reads stdin.

--from-colors keeps every given colour exactly instead: the darkest and lightest are bg and fg (swapped in the light variant), neutrals close to bg serve the surface tags and the others the text tags, each chromatic colour its nearest hue name, and the most chromatic one is the accent and the tone every missing hue is generated from. The list is CSS colours split by commas, spaces or newlines; - reads it from stdin. --style and --chroma do not apply.

Styles: monochrome, neutral, tonal-spot, vibrant, expressive, fidelity, content, rainbow, fruit-salad.
Chroma presets, least chroma first: industrial, subtle, muted, normal, vibrant.

Words used here:
  seed colour               The one colour relmu generate builds a whole palette from.
  Material                  Google’s Material Design 3 colour system, which derives a whole scheme from one seed colour.
  tone                      Two palette colours, normal and bright, whose lightness and chroma every generated hue copies.
  chroma                    How colourful a colour is: 0 is grey, higher is more vivid.
  tag                       A role a colour plays: bg (background), fg (text), accent, error, comment, red … Apps ask for tags, never for fixed colours, so one palette themes every app.
  serves                    In a palette, the tags a colour fills beyond the one it is listed under: accent: {value: amber, serves: [yellow]} makes amber the yellow too.
  hue                       Which colour family a colour is: red, orange, yellow, green … The H of OKLCH, an angle from 0 to 360.
  tier                      The least contrast a tag must keep on every background it sits on, as a WCAG ratio and an APCA score.
  text on background        A text tag and the background it sits on, which must reach a tier together, such as fg on bg-selection: selected text stays readable.
  status colours            Tags that carry opposite meanings, such as error, warning and success, or added and removed lines.
  variant                   One complete theme inside a palette, named freely: dark, light, high-contrast … Its kind says whether it is dark or light.
  colour-vision deficiency  Seeing fewer colour differences than most people.
  rule pack                 A file of rules (in CEL, a small expression language) holding the tiers, floors and gates.
  vocabulary                Every tag relmu knows, with its fallbacks, tier and the names editors use for it.
relmu glossary <word> says more.

Ejemplos:
  # a whole palette from one colour: see it, then save it
  relmu generate '#eab308' > mine.yaml
  # from your wallpaper
  relmu generate wallpaper.png
  # say outright that the argument is a colour
  relmu generate --from-color '#eab308'
  # a livelier scheme with its own name
  relmu generate --from-color '#eab308' --style vibrant --name Amber > amber.yaml
  # from your wallpaper, toned down, into a directory
  relmu generate --from-image wallpaper.png --chroma muted --output palettes/
  # keep exactly the colours you already have
  relmu generate --from-colors '#1b1b1f #f7f3ea #8a8178 oklch(68% 0.16 45)' --name Ember
  # the colour list from a pipe
  printf '#1b1b1f\n#f7f3ea\n#e07a3f\n' | relmu generate --from-colors - --name Ember
  # replace an earlier palette, with your own rule packs and vocabulary
  relmu generate --from-color teal --output palettes/ --force --rules rules/ --vocabulary vocabulary.yaml

Uso:
  relmu generate [<colour> | <colours> | <image>] [flags]

Opciones:
      --from-color colour   seed colour, any CSS colour
      --from-colors list    list of CSS colours kept as given; - reads stdin
      --from-image image    seed image (PNG, JPEG, GIF, WebP or TIFF); - reads stdin
  -o, --output directorio   directorio donde escribir los archivos de salida; - o none es stdout
      --chroma preset       chroma preset every generated hue takes from the tones (por defecto normal)
  -f, --force               reemplaza los archivos de salida que relmu no escribió, sin preguntar
  -h, --help                muestra esta ayuda
      --name name           palette name (default: the image file name, else the nearest colour name)
      --rules directorio    directorio de paquetes de reglas (por defecto $XDG_CONFIG_HOME/relmu/rules)
      --style style         Material scheme style (por defecto tonal-spot)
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
Explain the colour and relmu words the help and reports use.

With no term, every entry. A term matches its name or another spelling (lc finds APCA, cvd finds colour-vision deficiency); relmu help <term> does the same.

Ejemplos:
  # every entry
  relmu glossary
  # what tier and tone mean
  relmu glossary tier tone
  # the same through help, by another spelling
  relmu help lc
  # every entry as JSON, for other tools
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
Print evenly spaced stops between two colours.

Both ends are included. --space picks the path: oklch (default) keeps the colourfulness by turning round the hue circle, oklab goes straight and may pass near grey, srgb blends the raw numbers as old CSS gradients did.

Words used here:
  OKLCH  A colour space where equal number steps look like equal steps: L lightness, C chroma, H hue.
  sRGB   The standard colour space of screens and the web.
relmu glossary <word> says more.

Ejemplos:
  # five stops from black to gold
  relmu gradient black gold --steps 5
  # a straight path, no turn round the hue circle
  relmu gradient red cyan --space oklab
  # only the colours, one per line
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

## relmu inspect

```console
$ relmu inspect --help
Describe cada color de una paleta y resume cada variante.

Each declared colour gets its passport, the facts relmu color prints (in full with --format json). Each variant then shows the widest gamut its tags need, its two closest hue names and whether its status tags (error, warning, success) stay apart under colour-vision simulation.

Words used here:
  gamut                     The range of colours a screen or file format can show.
  hue                       Which colour family a colour is: red, orange, yellow, green … The H of OKLCH, an angle from 0 to 360.
  tag                       A role a colour plays: bg (background), fg (text), accent, error, comment, red … Apps ask for tags, never for fixed colours, so one palette themes every app.
  variant                   One complete theme inside a palette, named freely: dark, light, high-contrast … Its kind says whether it is dark or light.
  colour-vision deficiency  Seeing fewer colour differences than most people.
  rule pack                 A file of rules (in CEL, a small expression language) holding the tiers, floors and gates.
  vocabulary                Every tag relmu knows, with its fallbacks, tier and the names editors use for it.
relmu glossary <word> says more.

Ejemplos:
  # every colour’s passport and a summary per variant
  relmu inspect ember.yaml
  # an example palette, no file needed
  relmu inspect example:meadow
  # the full passports as JSON
  relmu inspect ember.yaml --format json
  # with your own rule packs and vocabulary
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
Mix two colours like CSS color-mix().

--amount is the share of the second colour. --space picks the path between them: oklab (default) looks even to the eye, oklch keeps the colourfulness by turning round the hue circle, srgb mixes the raw red, green and blue numbers as old CSS did and dulls the middle.

Words used here:
  mix    Blending two colours: mix(a, b, 20) is 20 % of b in a.
  OKLCH  A colour space where equal number steps look like equal steps: L lightness, C chroma, H hue.
  sRGB   The standard colour space of screens and the web.
relmu glossary <word> says more.

Ejemplos:
  # 60 % white into gold: a pastel gold
  relmu mix gold white --amount 60
  # red and blue the way old CSS mixed them
  relmu mix red blue --space srgb
  # keep the colourfulness through the middle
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

Each name says how close it is, from the same to the eye (ΔE00 under 1, CIEDE2000) to far off; --format json gives the numbers. Named sets are the built-in ones (CSS, X11, xkcd, ISCC–NBS, Tailwind …), *.tsv files in $XDG_DATA_HOME/relmu/names and every pack’s names directory. With --palette, the nearest tag of each variant: which role of your palette the colour is closest to.

Words used here:
  hue         Which colour family a colour is: red, orange, yellow, green … The H of OKLCH, an angle from 0 to 360.
  hue wheel   The 360° circle of hues cut into 24 steps of 15°, tagged h000, h015 … h345, for apps that ask for a hue by angle.
  named set   A list of colour names with their colours (CSS, X11, xkcd, ISCC–NBS, Tailwind …).
  ΔE          How different two colours look.
  pack        A directory of add-ons relmu finds by itself: extra app formats (targets), rule packs, named sets and palettes.
  tag         A role a colour plays: bg (background), fg (text), accent, error, comment, red … Apps ask for tags, never for fixed colours, so one palette themes every app.
  variant     One complete theme inside a palette, named freely: dark, light, high-contrast … Its kind says whether it is dark or light.
  vocabulary  Every tag relmu knows, with its fallbacks, tier and the names editors use for it.
relmu glossary <word> says more.

Ejemplos:
  # hue name, wheel step and the nearest name of every set
  relmu name '#eab308'
  # only the xkcd and CSS names
  relmu name gold --set xkcd --set css
  # the nearest tag of a palette, dark variant only
  relmu name '#e0a030' --palette ember.yaml --variant dark
  # against an example palette
  relmu name '#3b82f6' --palette example:dusk
  # with your own vocabulary of tags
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
Print the licences and notices of the code and data relmu ships.

Ejemplos:
  # save every licence and attribution to a file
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

A pack is a directory of add-ons that relmu finds by itself, like a plugin: app formats, rules, colour names and palettes someone shares.

Un paquete es un directorio con un pack.yaml; sus subdirectorios targets y rules se suman a build y convert, su subdirectorio names añade conjuntos con nombre (*.tsv) a relmu name, y una paleta en su subdirectorio palettes se construye como pack:<pack>/<palette>. Los paquetes se buscan en $XDG_CONFIG_HOME/relmu/packs, $XDG_DATA_HOME/relmu/packs y .relmu/packs del directorio superior más cercano que contenga .relmu; un nombre que aparece dos veces es un error. RELMU_NO_PACKS=1 desactiva los paquetes.

Words used here:
  pack       A directory of add-ons relmu finds by itself: extra app formats (targets), rule packs, named sets and palettes.
  target     An app file relmu writes from a palette, such as a Konsole colour scheme or a VS Code theme.
  rule pack  A file of rules (in CEL, a small expression language) holding the tiers, floors and gates.
  named set  A list of colour names with their colours (CSS, X11, xkcd, ISCC–NBS, Tailwind …).
  palette    A relmu YAML file: named colours, and per variant which colour serves which tag.
relmu glossary <word> says more.

Ejemplos:
  # which packs relmu finds, and where
  relmu pack list
  # load everything they hold, failing on the first broken file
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
  # load every pack’s targets, rule packs, named sets and palettes
  relmu pack check
  # log each file as it is read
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
  # every pack with its version, licence and contents
  relmu pack list
  # the same as JSON, for scripts
  relmu pack list --format json
  # pack names only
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
Recolour an image to a palette, or write the mapping as a Hald CLUT.

Every colour of the palette variant is a destination. The gaussian method gives each pixel the OKLab mean of the destinations weighted by exp(−(ΔE/sigma)²), a soft blend; nearest snaps it to the closest destination, for hard flat colours. --keep-lightness keeps each pixel’s lightness, so shading survives. --hald writes the same mapping as a Hald CLUT PNG (level n: n² steps per channel) that GIMP, darktable, ImageMagick and ffmpeg apply. Images are PNG, JPEG, GIF, WebP or TIFF; the result is a PNG on stdout, or in --output as <image>-<palette>-<variant>.png.

Words used here:
  palette     A relmu YAML file: named colours, and per variant which colour serves which tag.
  variant     One complete theme inside a palette, named freely: dark, light, high-contrast … Its kind says whether it is dark or light.
  Hald CLUT   An image that encodes a colour mapping.
  OKLCH       A colour space where equal number steps look like equal steps: L lightness, C chroma, H hue.
  ΔE          How different two colours look.
  lightness   How light a colour looks, from 0 % (black) to 100 % (white).
  hue         Which colour family a colour is: red, orange, yellow, green … The H of OKLCH, an angle from 0 to 360.
  chroma      How colourful a colour is: 0 is grey, higher is more vivid.
  rule pack   A file of rules (in CEL, a small expression language) holding the tiers, floors and gates.
  vocabulary  Every tag relmu knows, with its fallbacks, tier and the names editors use for it.
relmu glossary <word> says more.

Ejemplos:
  # recolour a wallpaper to a palette
  relmu recolor --palette ember.yaml wallpaper.png > ember-wallpaper.png
  # flat colours: each pixel snaps to the nearest one of the light variant
  relmu recolor --palette ember.yaml --variant light --method nearest wallpaper.png --output out/
  # keep the shading, change only the colours
  relmu recolor --palette example:dusk --keep-lightness wallpaper.png > dusk-wallpaper.png
  # a softer blend, replacing an earlier result
  relmu recolor -p ember.yaml --sigma 0.15 wallpaper.png --output out/ --force
  # the same mapping as a Hald CLUT for GIMP, darktable or ffmpeg
  relmu recolor --palette ember.yaml --hald 8 --output luts/
  # with your own rule packs and vocabulary
  relmu recolor -p ember.yaml --rules rules/ --vocabulary vocabulary.yaml --hald 4 > lut.png

Uso:
  relmu recolor --palette <palette.yaml> (<image> | --hald <level>) [flags]

Opciones:
      --hald level          write a Hald CLUT of this level (2…16) instead of recolouring an image
  -o, --output directorio   directorio donde escribir los archivos de salida; - o none es stdout
  -p, --palette file        palette file whose colours the image takes
  -f, --force               reemplaza los archivos de salida que relmu no escribió, sin preguntar
  -h, --help                muestra esta ayuda
      --keep-lightness      keep each pixel’s lightness and map only its hue and chroma
      --method method       method: gaussian or nearest (por defecto gaussian)
      --rules directorio    directorio de paquetes de reglas (por defecto $XDG_CONFIG_HOME/relmu/rules)
      --sigma distance      gaussian width as an OKLab distance (por defecto 0.08)
      --variant variant     palette variant (default: the first)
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
Build a 100…900 lightness ramp, or steps reaching contrast ratios on a background.

The ramp is nine shades of one colour, 100 the lightest and 900 the darkest, as design systems such as Tailwind name them; the hue stays, and chroma shrinks where a screen cannot show the shade. With --on, relmu finds instead the shade that reaches each contrast ratio on that background, for text that must stay readable.

Words used here:
  lightness       How light a colour looks, from 0 % (black) to 100 % (white).
  hue             Which colour family a colour is: red, orange, yellow, green … The H of OKLCH, an angle from 0 to 360.
  chroma          How colourful a colour is: 0 is grey, higher is more vivid.
  contrast ratio  WCAG 2’s contrast measure, from 1:1 (same colour) to 21:1 (black on white).
relmu glossary <word> says more.

Ejemplos:
  # nine shades of orange
  relmu scale orange
  # the blues readable on white at 3, 4.5 and 7 to 1
  relmu scale '#3b82f6' --on white --ratio 3 --ratio 4.5 --ratio 7
  # the default ratios on a dark background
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

Words used here:
  sRGB  The standard colour space of screens and the web.
relmu glossary <word> says more.

Ejemplos:
  # every 50 nm across the visible range
  relmu spectrum --step 50
  # only the greens, every 5 nm
  relmu spectrum --from 495 --to 570 --step 5
  # every 10 nm as JSON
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
Theme your apps with a palette and switch them to it.

use writes every variant of the palette as each app’s theme files, in the place the app reads them, and adds the palette and those targets to the host config, so a later relmu build rewrites them. Every target the host config already lists for the palette is rewritten too, keeping all its apps on the same theme; --for picks the apps added and switched. An example or pack palette is first copied to $XDG_CONFIG_HOME/relmu/palettes/ for you to edit; your own file stays where it is.

Then it switches each app to the first variant, or to --variant; apps that follow the system’s light or dark setting get both. Switching edits the app’s own config, so use asks once on a terminal; --yes switches without asking, --dry-run shows every change and makes none. Without --for, use offers the apps it finds on this machine.

Words used here:
  palette      A relmu YAML file: named colours, and per variant which colour serves which tag.
  variant      One complete theme inside a palette, named freely: dark, light, high-contrast … Its kind says whether it is dark or light.
  pack         A directory of add-ons relmu finds by itself: extra app formats (targets), rule packs, named sets and palettes.
  host config  $XDG_CONFIG_HOME/relmu/config.yaml: which palette goes to which app file on this machine.
  target       An app file relmu writes from a palette, such as a Konsole colour scheme or a VS Code theme.
  rule pack    A file of rules (in CEL, a small expression language) holding the tiers, floors and gates.
  vocabulary   Every tag relmu knows, with its fallbacks, tier and the names editors use for it.
relmu glossary <word> says more.

Ejemplos:
  # theme kitty and Zed with your palette
  relmu use ember.yaml --for kitty,zed --yes
  # start from an example: copied to edit, then used
  relmu use example:dusk --for ghostty --yes
  # switch to the light variant
  relmu use ember.yaml --for kitty --variant light --yes
  # show what would change, change nothing
  relmu use ember.yaml --for kitty,zed --dry-run
  # replace theme files relmu did not write
  relmu use ember.yaml --for kitty --yes --force
  # with your own rule packs, targets and vocabulary
  relmu use ember.yaml --for kitty --yes --rules rules/ --targets targets/ --vocabulary vocabulary.yaml

Uso:
  relmu use <palette> [flags]

Opciones:
  -n, --dry-run             say what would be written and switched, change nothing
      --for apps            the apps to add and switch, comma-separated (default: ask among the apps found)
  -f, --force               replace theme files relmu did not write, without asking
  -h, --help                muestra esta ayuda
      --rules directorio    directorio de paquetes de reglas (por defecto $XDG_CONFIG_HOME/relmu/rules)
      --targets directorio  directorio de destinos declarados (por defecto $XDG_CONFIG_HOME/relmu/targets)
      --variant variant     the variant apps switch to (default: the first)
      --vocabulary archivo  archivo de vocabulario en lugar del integrado
  -y, --yes                 switch the apps without asking

Opciones globales:
  …

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md#relmu-use

Informar de un error:
  https://github.com/damian-buho/relmu/issues
```
<!-- textlint-enable -->
