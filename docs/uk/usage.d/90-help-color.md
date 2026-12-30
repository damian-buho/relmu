<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu color

```console
$ relmu color --help
Показує колір у кожній колірній моделі, його гамут і контраст на чорному та білому.

Колір — це будь-який колір CSS: hex-код (#eab308), rgb(), hsl(), oklch(), color(display-p3 …) або назва (gold). Під нотаціями йдуть гамути, що його містять, найближчі назви та те, наскільки він читабельний як текст на чорному й білому.

Кожен виведений запис можна прочитати назад як вхідні дані. Моделі: hex, rgb, srgb, srgb-linear, display-p3, dci-p3, a98-rgb, prophoto-rgb, rec2020, acescg, hsl, hsv, hsi, hwb, hcg, cmy, cmyk, ryb, xyz-d65, xyz-d50, xyy, lab, lch, lab-d65, lch-d65, luv, lchuv, hsluv, hpluv, hunter-lab, oklab, oklch, okhsl, okhsv, okhwb, cam16-ucs, dlab, dlch, hct, jzazbz, jzczhz, ictcp, xyb, yiq, yuv, ycbcr-601, ycbcr-709, ycbcr-2020, ycocg, ansi256, ansi16.

Слова, вжиті тут:
  colour model  Спосіб записати колір числами: hex, rgb(), hsl(), oklch() і багато інших.
  gamut         Діапазон кольорів, які може показати екран або формат файлу.
  OKLCH         Простір кольорів, де однакові числові кроки виглядають однаковими: L світлота, C насиченість, H відтінок.
  sRGB          Стандартний простір кольорів екранів і вебу.
relmu glossary <word> розповість більше.

Приклади:
  # hex-код у кожній нотації
  relmu color '#eab308'
  # назва CSS, лише її нотація OKLCH
  relmu color gold --to oklch
  # червоний широкого гамуту в HCT Material
  relmu color 'color(display-p3 1 0 0)' --to hct
  # усе як JSON, для скриптів
  relmu color 'oklch(70% 0.3 150)' --format json
  # одна нотація на рядок, через табуляцію
  relmu color teal --format tsv

Використання:
  relmu color <colour> [flags]

Псевдоніми:
  colour

Прапорці:
      --to модель  вивести лише цю модель кольору, напр. hct або display-p3
  -h, --help       показати цю довідку

Глобальні прапорці:
  …

Документація:
  https://github.com/damian-buho/relmu/blob/main/docs/uk/USAGE.md#relmu-color

Повідомити про помилку:
  https://github.com/damian-buho/relmu/issues
```
