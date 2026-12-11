<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu convert

```console
$ relmu convert --help
Перетворює тему застосунку в інший формат, колір за кольором.

A format is one app’s theme file (konsole, kitty, vscode …); the list below marks the ones relmu also reads. --to relmu turns any theme into a palette you can edit, check and build.

Імпортує файл у форматі, який називає його суфікс (або --from), зберігає кожен колір так, як його оголошено, і експортує його з --to; --to relmu записує палітру relmu. Один вихідний файл іде в stdout, кілька потребують --output. Звіт про контраст іде в stderr і ніколи не змінює код завершення; експортер, що відмовляється від кольору, завершується з кодом 4. Використайте - разом із --from, щоб читати stdin.

A relmu palette (a .yaml palette, example:<name>, pack:<pack>/<palette> or --from relmu) is resolved as build does, adjustments included, so the files equal what build writes.

--templates рендерить репозиторій шаблонів Tinted Theming замість --to: кожен шаблон base16 і base24, кожен файл за власним шляхом у --output.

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
  iterm2 ←            (лише читання)
  pywal ←             (лише читання)
  terminal-sexy ←     (лише читання)

Words used here:
  target      An app file relmu writes from a palette, such as a Konsole colour scheme or a VS Code theme.
  base16      A theme standard of 16 numbered colours (base00 … base0F) that hundreds of app templates read; base24 adds eight.
  palette     A relmu YAML file: named colours, and per variant which colour serves which tag.
  rule pack   A file of rules (in CEL, a small expression language) holding the tiers, floors and gates.
  vocabulary  Every tag relmu knows, with its fallbacks, tier and the names editors use for it.
  pack        A directory of add-ons relmu finds by itself: extra app formats (targets), rule packs, named sets and palettes.
  adjustment  A change build makes to a colour so text stays readable: lighter or darker until it reaches its tier, or a little more colourful so two hues stay apart.
relmu glossary <word> says more.

Приклади:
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

Використання:
  relmu convert <theme-file> [flags]

Прапорці:
      --from формат           формат вхідних даних (типово: той, що претендує на суфікс файлу)
  -o, --output каталог        каталог, до якого записати вихідні файли; - або none — stdout
      --to формат             формат виводу або relmu для палітри
  -f, --force                 замінює вихідні файли, яких relmu не записував, без запиту
  -h, --help                  показати цю довідку
      --option ключ=значення  параметр формату як ключ=значення, наприклад prefix=ember для css (можна повторювати)
      --rules каталог         каталог пакетів правил (типово $XDG_CONFIG_HOME/relmu/rules)
      --targets каталог       каталог оголошених цілей (типово $XDG_CONFIG_HOME/relmu/targets)
      --templates каталог     каталог шаблонів Tinted Theming для рендерингу замість --to (шаблони base16 і base24)
      --vocabulary файл       файл словника замість убудованого

Глобальні прапорці:
  …

Документація:
  https://github.com/damian-buho/relmu/blob/main/docs/uk/USAGE.md#relmu-convert

Повідомити про помилку:
  https://github.com/damian-buho/relmu/issues
```
