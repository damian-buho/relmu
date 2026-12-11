<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu convert

```console
$ relmu convert --help
Convierte el tema de una aplicación a otro formato, color por color.

A format is one app’s theme file (konsole, kitty, vscode …); the list below marks the ones relmu also reads. --to relmu turns any theme into a palette you can edit, check and build.

Importa el archivo en el formato que indica su sufijo (o --from), conserva cada color tal como se declara y lo exporta con --to; --to relmu escribe una paleta de relmu. Un solo archivo de salida va a stdout; varios requieren --output. El informe de contraste va a stderr y nunca cambia el código de salida; un exportador que rechaza un color sale con 4. Usa - con --from para leer stdin.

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
  -o, --output directorio     directorio donde escribir los archivos de salida; - o none es stdout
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
