<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu convert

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
