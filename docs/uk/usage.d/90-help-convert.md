<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu convert

```console
$ relmu convert --help
Перетворює тему застосунку в інший формат, колір за кольором.

Формат — це файл теми одного застосунку (konsole, kitty, vscode …); список нижче позначає ті, які relmu також читає. --to relmu перетворює будь-яку тему на палітру, яку можна редагувати, перевіряти й збирати.

Імпортує файл у форматі, який називає його суфікс (або --from), зберігає кожен колір як оголошено й експортує його через --to; --to relmu пише палітру relmu. Один вихідний файл іде в stdout; формату, що пише кілька, потрібен --output, інакше convert зупиняється з помилкою використання, називаючи їх, ще до запису. Кольори нижче їхнього рівня рахуються в stderr і ніколи не змінюють код виходу; експортер, що відмовляє колір, завершується з кодом 4. Використайте - з --from, щоб читати stdin.

Палітра relmu (палітра .yaml, example:<name>, pack:<pack>/<palette> або --from relmu) розв’язується так само, як у build, разом із коригуваннями, тож файли дорівнюють тому, що пише build.

--templates рендерить репозиторій шаблонів Tinted Theming замість --to: кожен шаблон base16 і base24, кожен файл за власним шляхом у --output.

Формати (← також читаються --from), із застосунками, які relmu use оформлює через них:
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

Слова, вжиті тут:
  tier        Найменший контраст, який тег має зберігати на кожному тлі, на якому лежить, як відношення WCAG і оцінку APCA.
  target      Файл застосунку, який relmu пише з палітри, як-от схема кольорів Konsole чи тема VS Code.
  base16      Стандарт тем із 16 пронумерованих кольорів (base00 … base0F), які читають сотні шаблонів застосунків; base24 додає ще вісім.
  palette     YAML-файл relmu: іменовані кольори та, для кожного варіанта, який колір обслуговує який тег.
  rule pack   Файл правил (мова CEL, невелика мова виразів), що містить рівні, пороги й умови.
  vocabulary  Кожен тег, який знає relmu, з його запасними варіантами, рівнем і назвами, які вживають редактори.
  pack        Каталог додатків, які relmu знаходить сам: додаткові формати застосунків (цілі), пакети правил, іменовані набори й палітри.
  adjustment  Зміна, яку build робить із кольором, щоб текст лишався читабельним: світліше або темніше, доки не сягне свого рівня, або трохи насиченіше, щоб два відтінки розійшлися.
relmu glossary <word> розповість більше.

Приклади:
  # схема Konsole як тема OpenCode, у stdout
  relmu convert ember-dark.colorscheme --to opencode
  # будь-яка тема як палітра relmu для редагування й збирання
  relmu convert ember-dark.colorscheme --to relmu > ember-copy.yaml
  # приклад палітри як теми kitty, одна на варіант
  relmu convert example:dusk --to kitty --output out/
  # з конвеєра, називаючи вхідний формат
  relmu convert --from konsole --to jetbrains --output out/ - < ember-dark.colorscheme
  # Власні властивості CSS із вашим префіксом
  relmu convert ember-dark.colorscheme --to css --option prefix=ember
  # у каталог, замінюючи файли з попереднього запуску
  relmu convert ember-dark.colorscheme --to kitty --output out/ --force
  # кожен шаблон base16 з копії Tinted Theming
  relmu convert ember-dark.colorscheme --templates ~/src/tinted-terminal --output out/
  # з вашими цілями, пакетами правил і словником
  relmu convert ember-dark.colorscheme --to kitty --targets targets/ --rules rules/ --vocabulary vocabulary.yaml

Використання:
  relmu convert <theme-file> [flags]

Прапорці:
      --from формат           формат вхідних даних (типово: той, що претендує на суфікс файлу)
  -o, --output directory      directory, куди писати вихідні файли, або `file` (шлях із суфіксом) для однофайлового формату; - або нічого — stdout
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
