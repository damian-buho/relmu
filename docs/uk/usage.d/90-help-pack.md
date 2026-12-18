<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu pack

```console
$ relmu pack --help
Показує й перевіряє пакети, які знаходить relmu.

Пакет — це каталог додатків, які relmu знаходить сам, немов плагін: формати застосунків, правила, назви кольорів і палітри, якими хтось ділиться.

Пакет — це каталог із pack.yaml; його підкаталоги targets і rules додаються до build і convert, його підкаталог names додає іменовані набори (*.tsv) до relmu name, а палітра в його підкаталозі palettes збирається як pack:<pack>/<palette>. Пакети шукають у $XDG_CONFIG_HOME/relmu/packs, $XDG_DATA_HOME/relmu/packs і .relmu/packs найближчого каталогу вгору, що містить .relmu; назва, що трапляється двічі, є помилкою. RELMU_NO_PACKS=1 вимикає пакети.

Слова, вжиті тут:
  pack       Каталог додатків, які relmu знаходить сам: додаткові формати застосунків (цілі), пакети правил, іменовані набори й палітри.
  target     Файл застосунку, який relmu пише з палітри, як-от схема кольорів Konsole чи тема VS Code.
  rule pack  Файл правил (мова CEL, невелика мова виразів), що містить рівні, пороги й умови.
  named set  Список назв кольорів з їхніми кольорами (CSS, X11, xkcd, ISCC–NBS, Tailwind …).
  palette    YAML-файл relmu: іменовані кольори та, для кожного варіанта, який колір обслуговує який тег.
relmu glossary <word> розповість більше.

Приклади:
  # які пакети знаходить relmu і де
  relmu pack list
  # завантажує все, що вони містять, зупиняючись на першому зламаному файлі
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
