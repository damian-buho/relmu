<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# Configuración del equipo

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
