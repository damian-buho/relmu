<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu inspect

```console
$ relmu inspect --help
Описує кожен колір палітри та підсумовує кожен варіант.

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

Приклади:
  # every colour’s passport and a summary per variant
  relmu inspect ember.yaml
  # an example palette, no file needed
  relmu inspect example:meadow
  # the full passports as JSON
  relmu inspect ember.yaml --format json
  # with your own rule packs and vocabulary
  relmu inspect ember.yaml --rules rules/ --vocabulary vocabulary.yaml

Використання:
  relmu inspect <palette.yaml> [flags]

Прапорці:
  -h, --help             показати цю довідку
      --rules каталог    каталог пакетів правил (типово $XDG_CONFIG_HOME/relmu/rules)
      --vocabulary файл  файл словника замість убудованого

Глобальні прапорці:
  …

Документація:
  https://github.com/damian-buho/relmu/blob/main/docs/uk/USAGE.md#relmu-inspect

Повідомити про помилку:
  https://github.com/damian-buho/relmu/issues
```
