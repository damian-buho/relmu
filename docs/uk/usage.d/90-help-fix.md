<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu fix

```console
$ relmu fix --help
Робить так, щоб тема застосунку відповідала кожному рівню контрасту, у її власному форматі.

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

Приклади:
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

Використання:
  relmu fix <theme-file> [flags]

Прапорці:
      --from формат           формат вхідних даних (типово: той, що претендує на суфікс файлу)
  -o, --output каталог        каталог, до якого записати вихідні файли; - або none — stdout
      --to формат             формат виводу (типово: формат вхідного файлу)
  -f, --force                 замінює вихідні файли, яких relmu не записував, без запиту
  -h, --help                  показати цю довідку
      --option ключ=значення  параметр формату як ключ=значення, наприклад prefix=ember для css (можна повторювати)
      --rules каталог         каталог пакетів правил (типово $XDG_CONFIG_HOME/relmu/rules)
      --targets каталог       каталог оголошених цілей (типово $XDG_CONFIG_HOME/relmu/targets)
      --vocabulary файл       файл словника замість убудованого

Глобальні прапорці:
  …

Документація:
  https://github.com/damian-buho/relmu/blob/main/docs/uk/USAGE.md#relmu-fix

Повідомити про помилку:
  https://github.com/damian-buho/relmu/issues
```
