<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu contrast

```console
$ relmu contrast --help
Вимірює контраст WCAG 2 і APCA кольору на тлі.

Обидві кажуть, наскільки читабельний текст першого кольору на другому: WCAG 2 як відношення від 1:1 до 21:1, APCA як оцінку Lc. Далі contrast каже, для чого пара годиться, і для кожного застосування, для якого вона занадто тьмяна, — найближчий колір того ж відтінку, що підійшов би, з числами, яких він сягає, найближче тло натомість і найближчу читабельну пару.

Рівні — це пороги пакетів правил, від найсуворішого (відношення WCAG / Lc APCA): body 7/75, text 4.5/60, dim 3/45, legible 3/30, і рівні синтаксичних ролей critical, structural, semantic, contextual та ambient. З --tier contrast перевіряє лише цей рівень: пара нижче нього завершується з кодом 4 і показує кольори, що його сягають.

Слова, вжиті тут:
  contrast ratio  Міра контрасту WCAG 2: від 1:1 (той самий колір) до 21:1 (чорний на білому).
  APCA            Accessible Perceptual Contrast Algorithm, новіша міра контрасту, налаштована на те, як люди читають.
  tier            Найменший контраст, який тег має зберігати на кожному тлі, на якому лежить, як відношення WCAG і оцінку APCA.
  floor           Два числа, з яких складається рівень: відношення WCAG і Lc APCA.
  rule pack       Файл правил (мова CEL, невелика мова виразів), що містить рівні, пороги й умови.
relmu glossary <word> розповість більше.

Приклади:
  # наскільки читабельний коричневий текст на кремовому?
  relmu contrast '#7a5c21' '#fcf9f0'
  # код 4, якщо gold на black не годиться для основного тексту
  relmu contrast gold black --tier body
  # лише числа, через табуляцію, для скриптів
  relmu contrast white '#3b82f6' --format tsv

Використання:
  relmu contrast <foreground> <background> [flags]

Прапорці:
      --tier tier  код 4, якщо пара не сягає цього tier: body, text, dim, legible, critical, structural, semantic, contextual або ambient
  -h, --help       показати цю довідку

Глобальні прапорці:
  …

Документація:
  https://github.com/damian-buho/relmu/blob/main/docs/uk/USAGE.md#relmu-contrast

Повідомити про помилку:
  https://github.com/damian-buho/relmu/issues
```
