<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu pack

```console
$ relmu pack --help
Показує й перевіряє пакети, які знаходить relmu.

A pack is a directory of add-ons that relmu finds by itself, like a plugin: app formats, rules, colour names and palettes someone shares.

Пакет — це каталог із pack.yaml; його підкаталоги targets і rules додаються до build і convert, його підкаталог names додає іменовані набори (*.tsv) до relmu name, а палітра в його підкаталозі palettes збирається як pack:<pack>/<palette>. Пакети шукають у $XDG_CONFIG_HOME/relmu/packs, $XDG_DATA_HOME/relmu/packs і .relmu/packs найближчого каталогу вгору, що містить .relmu; назва, що трапляється двічі, є помилкою. RELMU_NO_PACKS=1 вимикає пакети.

Words used here:
  pack       A directory of add-ons relmu finds by itself: extra app formats (targets), rule packs, named sets and palettes.
  target     An app file relmu writes from a palette, such as a Konsole colour scheme or a VS Code theme.
  rule pack  A file of rules (in CEL, a small expression language) holding the tiers, floors and gates.
  named set  A list of colour names with their colours (CSS, X11, xkcd, ISCC–NBS, Tailwind …).
  palette    A relmu YAML file: named colours, and per variant which colour serves which tag.
relmu glossary <word> says more.

Приклади:
  # which packs relmu finds, and where
  relmu pack list
  # load everything they hold, failing on the first broken file
  relmu pack check

Використання:
  relmu pack <команда> [прапорці]

Команди:
  check  Завантажує кожну ціль, пакет правил і палітру кожного пакета, зупиняючись на першому зламаному
  list   Показує пакети, які знаходить relmu, і звідки походить кожен

Прапорці:
  …

Глобальні прапорці:
  …

Документація:
  https://github.com/damian-buho/relmu/blob/main/docs/uk/USAGE.md#relmu-pack

Повідомити про помилку:
  https://github.com/damian-buho/relmu/issues

Запустіть relmu pack <команда> --help, щоб побачити прапорці команди.
```
