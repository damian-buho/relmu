<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu generate

```console
$ relmu generate --help
Створює темну й світлу палітру з початкового кольору, набору кольорів або зображення.

Запускає динамічну схему кольорів Material на початковому кольорі (зображення дає колір, який обирає її оцінювач) і записує палітру relmu: поверхні, текст, акцент і помилку зі схеми, тони, з яких генерується кожен відсутній відтінок, а warning і success обрані так, щоб кольори стану лишалися розрізненними за симуляції сприйняття кольорів. Аргумент — колір, список кольорів або файл зображення; --from-color, --from-colors і --from-image кажуть це прямо. У терміналі generate показує кольори палітри для кожного варіанта; через конвеєр, з --format yaml або в --output (як <name>.yaml) записує палітру. Завершується з кодом 4 і нічого не пише, коли тег або текст на його тлі лишається нижче свого рівня. Зображення — PNG, JPEG, GIF, WebP або TIFF; - читає stdin.

--from-colors натомість зберігає кожен заданий колір точно: найтемніший і найсвітліший — це bg і fg (поміняні місцями у світлому варіанті), нейтральні близькі до bg обслуговують теги поверхонь, а решта — теги тексту, кожен хроматичний колір — своє найближче ім’я відтінку, а найбільш хроматичний стає акцентом і тоном, з якого генерується кожен відсутній відтінок. Список — це кольори CSS, розділені комами, пробілами або рядками; - читає його з stdin. --style і --chroma не діють.

Стилі: monochrome, neutral, tonal-spot, vibrant, expressive, fidelity, content, rainbow, fruit-salad.
Набори насиченості, від найменшої: industrial, subtle, muted, normal, vibrant.

Слова, вжиті тут:
  seed colour               Єдиний колір, з якого relmu generate будує цілу палітру.
  Material                  Система кольорів Material Design 3 від Google, яка виводить цілу схему з одного початкового кольору.
  tone                      Два кольори палітри, звичайний і яскравий, чию світлоту й насиченість копіює кожен згенерований відтінок.
  chroma                    Наскільки колір насичений: 0 — сірий, більше — яскравіше.
  tag                       Роль, яку грає колір: bg (тло), fg (текст), accent, error, comment, red … Застосунки просять теги, а не фіксовані кольори, тож одна палітра оформлює кожен застосунок.
  serves                    У палітрі — теги, які колір заповнює понад той, під яким його записано: accent: {value: amber, serves: [yellow]} робить amber також yellow.
  hue                       До якої родини належить колір: red, orange, yellow, green … H в OKLCH, кут від 0 до 360.
  tier                      Найменший контраст, який тег має зберігати на кожному тлі, на якому лежить, як відношення WCAG і оцінку APCA.
  text on background        Текстовий тег і тло, на якому він лежить, які разом мають сягнути рівня, як-от fg на bg-selection: виділений текст лишається читабельним.
  status colours            Теги з протилежними значеннями, як-от error, warning і success або додані й видалені рядки.
  variant                   Одна повна тема всередині палітри, названа вільно: dark, light, high-contrast … Її вид каже, темна вона чи світла.
  colour-vision deficiency  Бачить менше різниці кольорів, ніж більшість людей.
  rule pack                 Файл правил (мова CEL, невелика мова виразів), що містить рівні, пороги й умови.
  vocabulary                Кожен тег, який знає relmu, з його запасними варіантами, рівнем і назвами, які вживають редактори.
relmu glossary <word> розповість більше.

Приклади:
  # ціла палітра з одного кольору: побачити її, потім зберегти
  relmu generate '#eab308' > mine.yaml
  # з вашого шпалерного зображення
  relmu generate wallpaper.png
  # сказати прямо, що аргумент — це колір
  relmu generate --from-color '#eab308'
  # жвавіша схема з власною назвою
  relmu generate --from-color '#eab308' --style vibrant --name Amber > amber.yaml
  # з вашого шпалерного зображення, приглушено, у каталог
  relmu generate --from-image wallpaper.png --chroma muted --output palettes/
  # зберігає точно ті кольори, які вже маєте
  relmu generate --from-colors '#1b1b1f #f7f3ea #8a8178 oklch(68% 0.16 45)' --name Ember
  # список кольорів з конвеєра
  printf '#1b1b1f\n#f7f3ea\n#e07a3f\n' | relmu generate --from-colors - --name Ember
  # замінює попередню палітру, з вашими пакетами правил і словником
  relmu generate --from-color teal --output palettes/ --force --rules rules/ --vocabulary vocabulary.yaml

Використання:
  relmu generate [<colour> | <colours> | <image>] [flags]

Прапорці:
      --from-color colour  початковий colour, будь-який колір CSS
      --from-colors list   list кольорів CSS, збережених як є; - читає stdin
      --from-image image   початкове image (PNG, JPEG, GIF, WebP або TIFF); - читає stdin
  -o, --output каталог     каталог, до якого записати вихідні файли; - або none — stdout
      --chroma preset      preset насиченості, який кожен згенерований відтінок бере з тонів (типово normal)
  -f, --force              замінює вихідні файли, яких relmu не записував, без запиту
  -h, --help               показати цю довідку
      --name name          name палітри (типово: назва файлу зображення, інакше найближча назва кольору)
      --rules каталог      каталог пакетів правил (типово $XDG_CONFIG_HOME/relmu/rules)
      --style style        схема Material style (типово tonal-spot)
      --vocabulary файл    файл словника замість убудованого

Глобальні прапорці:
  …

Документація:
  https://github.com/damian-buho/relmu/blob/main/docs/uk/USAGE.md#relmu-generate

Повідомити про помилку:
  https://github.com/damian-buho/relmu/issues
```
