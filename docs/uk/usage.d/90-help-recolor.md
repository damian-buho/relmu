<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu recolor

```console
$ relmu recolor --help
Перефарбовує зображення в палітру або записує відображення як Hald CLUT.

Кожен колір варіанта палітри є призначенням. Гаусів метод дає кожному пікселю середнє OKLab призначень, зважене на exp(−(ΔE/sigma)²), — м’яке змішування; nearest прив’язує його до найближчого призначення, для різких плоских кольорів. --keep-lightness зберігає світлоту кожного пікселя, тож затінення лишається. --hald записує те саме відображення як Hald CLUT PNG (рівень n: n² кроків на канал), який застосовують GIMP, darktable, ImageMagick і ffmpeg. Зображення — PNG, JPEG, GIF, WebP або TIFF; результат — PNG у stdout або в --output як <image>-<palette>-<variant>.png.

Слова, вжиті тут:
  palette     YAML-файл relmu: іменовані кольори та, для кожного варіанта, який колір обслуговує який тег.
  variant     Одна повна тема всередині палітри, названа вільно: dark, light, high-contrast … Її вид каже, темна вона чи світла.
  Hald CLUT   Зображення, що кодує відображення кольорів.
  OKLCH       Простір кольорів, де однакові числові кроки виглядають однаковими: L світлота, C насиченість, H відтінок.
  ΔE          Наскільки різними виглядають два кольори.
  lightness   Наскільки світлим виглядає колір: від 0 % (чорний) до 100 % (білий).
  hue         До якої родини належить колір: red, orange, yellow, green … H в OKLCH, кут від 0 до 360.
  chroma      Наскільки колір насичений: 0 — сірий, більше — яскравіше.
  rule pack   Файл правил (мова CEL, невелика мова виразів), що містить рівні, пороги й умови.
  vocabulary  Кожен тег, який знає relmu, з його запасними варіантами, рівнем і назвами, які вживають редактори.
relmu glossary <word> розповість більше.

Приклади:
  # перефарбовує шпалери в палітру
  relmu recolor --palette ember.yaml wallpaper.png > ember-wallpaper.png
  # плоскі кольори: кожен піксель прив’язується до найближчого зі світлого варіанта
  relmu recolor --palette ember.yaml --variant light --method nearest wallpaper.png --output out/
  # зберігає затінення, змінює лише кольори
  relmu recolor --palette example:dusk --keep-lightness wallpaper.png > dusk-wallpaper.png
  # м’якше змішування, що замінює попередній результат
  relmu recolor -p ember.yaml --sigma 0.15 wallpaper.png --output out/ --force
  # те саме відображення як Hald CLUT для GIMP, darktable або ffmpeg
  relmu recolor --palette ember.yaml --hald 8 --output luts/
  # з вашими пакетами правил і словником
  relmu recolor -p ember.yaml --rules rules/ --vocabulary vocabulary.yaml --hald 4 > lut.png

Використання:
  relmu recolor --palette <palette.yaml> (<image> | --hald <level>) [flags]

Прапорці:
      --hald level       записує Hald CLUT цього level (2…16) замість перефарбування зображення
  -o, --output каталог   каталог, до якого записати вихідні файли; - або none — stdout
  -p, --palette file     file палітри, чиї кольори бере зображення
  -f, --force            замінює вихідні файли, яких relmu не записував, без запиту
  -h, --help             показати цю довідку
      --keep-lightness   зберігає світлоту кожного пікселя й відображає лише його відтінок і насиченість
      --method method    method: gaussian або nearest (типово gaussian)
      --rules каталог    каталог пакетів правил (типово $XDG_CONFIG_HOME/relmu/rules)
      --sigma distance   ширина гауса як distance в OKLab (типово 0.08)
      --variant variant  variant палітри (типово: перший)
      --vocabulary файл  файл словника замість убудованого

Глобальні прапорці:
  …

Документація:
  https://github.com/damian-buho/relmu/blob/main/docs/uk/USAGE.md#relmu-recolor

Повідомити про помилку:
  https://github.com/damian-buho/relmu/issues
```
