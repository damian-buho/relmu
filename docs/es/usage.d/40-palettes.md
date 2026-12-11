<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# Paletas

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
