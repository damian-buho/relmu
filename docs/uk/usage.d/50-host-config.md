<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# Конфігурація хоста

`$XDG_CONFIG_HOME/relmu/config.yaml` називає палітри за шляхом і цілі, що з них створюються; відсутній файл означає, що
їх немає. Ціль, яка просить `dark`, бере варіант, який запис палітри позначає як `dark`, а за його відсутності — перший
темний варіант; ціль без `variant` створює темний і світлий варіанти в одному файлі (OpenCode містить обидва).

`relmu build` для палітри зі списку записує кожну з її цілей, коли звіт пройдено: увесь файл `output` або лише рядки між
`markers` у ньому. Ціль, що створює кілька файлів (JetBrains без `variant`, по одному `.icls` на варіант), розглядає
`output` як каталог і записує кожен файл під його власним іменем усередині; `markers` потребують одного файлу. Доки тег
чи пара лишається нижче свого рівня, нічого не записується; `--dry-run` називає файли, які змінилися б. Формати:
`konsole`, `jetbrains` (`.icls`), `opencode`, `dircolors` (інверсія кольорів для кольорових тл,
відхиляється нижче `text`), `preview` (HTML), `base16` і `base24`
(YAML зі схемами Tinted Theming), а також `css`, `dtcg` і термінали `alacritty`, `foot`, `ghostty`, `kitty`, `warp`,
`wezterm` та `windows-terminal`, а також редактори `neovim`, `vim`, `helix`, `zed`, `sublime` і `vscode`.

Термінали записують тло, колір тексту, курсор, виділення та 16 кольорів ANSI; текст курсора, виділений текст і приглушені
кольори Alacritty та foot — лише коли палітра обслуговує `cursor-text`, `selected-text` або `faint-<ANSI tag>`.
`alacritty`, `wezterm` (`<slug>-<variant>.toml`), `kitty` (`.conf`) і `warp` (`.yaml`) записують по одному файлу на
варіант; `ghostty` так само, під назвою `<Name> <Variant>`, як її приймає `theme = light:…,dark:…`. `foot` записує
`<slug>.ini` із `[colors-dark]` і `[colors-light]` для `include=`; `windows-terminal` записує `<slug>.json` —
фрагмент з усіма варіантами під `schemes`.

Редактори відображають кожну роль синтаксису на власні групи: `neovim` записує `<slug>-<variant>.lua` для `colors/`
(класичні групи, кожне захоплення Tree-sitter і кожну групу `@lsp.type.*` словника та 16 кольорів терміналу), `vim`
записує `<slug>-<variant>.vim` (hex для GUI плюс найближчий індекс xterm-256 для `cterm`), `helix` записує
`<slug>-<variant>.toml` для `themes/`, `zed` записує `<slug>.json` — одну родину тем з усіма варіантами, `sublime`
записує `<slug>-<variant>.sublime-color-scheme`, а `vscode` записує `<slug>-<variant>-color-theme.json` з `tokenColors`
і `semanticTokenColors` (Cursor, Windsurf і VSCodium читають той самий файл). Ключові слова виділено жирним, коментарі
та константи — курсивом.

`css` записує `<slug>.css`, де кожен тег — це `--<prefix>-<tag>`: перший варіант у `:root`, перший варіант іншого виду в
`@media (prefers-color-scheme: …)`, кожен варіант у `[data-theme="<variant>"]` (перемикач на сторінці переважає над ОС),
кожен блок зі своїм `color-scheme`, значення в `oklch()` і резервний sRGB hex усередині
`@supports not (color: oklch(0% 0 0))`. Опція `prefix` (типово slug палітри; порожня дає `--<tag>`). `dtcg` записує
`<slug>-<variant>.tokens.json` на варіант (`colorSpace: oklch` із резервним `hex`) і, для кількох варіантів,
`<slug>.resolver.json`, чий модифікатор `theme` їх перемикає.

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
