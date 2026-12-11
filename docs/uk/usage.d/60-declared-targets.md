<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# Оголошені цілі

Застосунок, для якого в relmu немає формату, не потребує коду на Go: файл цілі в `$XDG_CONFIG_HOME/relmu/targets/`
(або `--targets DIR` для `build` і `convert`) називає файли, які він створює, а його `name` відтоді працює як формат у
цілях конфігурації хоста та в `convert --to`. `template` кожного артефакту лежить поруч із файлом цілі; суфікс
`.mustache` вибирає Mustache, будь-який інший — Go `text/template`. Назва `file` теж є шаблоном, тож один артефакт може
записувати файл для кожного варіанта; `kind: dark` або `light` обмежує його цими варіантами. `extends` успадковує
артефакти іншої цілі, а артефакт із тим самим `file` замінює успадкований. Схема — `schema/target-v1.json`.

```yaml
# ~/.config/relmu/targets/fuzzel.yaml
version: 1
name: fuzzel
artifacts:
  - {file: fuzzel.ini, template: fuzzel.ini.tmpl}
```

```text
[colors]
background={{.colors.bg.hex_no_hash}}ff
text={{tag "fg" | hex_no_hash}}ff
selection={{tag "accent" | darken 0.2 | hex_no_hash}}ff
```

Із `{name: fuzzel, palette: ember, variant: dark, format: fuzzel, output: ~/.config/fuzzel/ember.ini}` у конфігурації
хоста `relmu build ember.yaml` записує:

```text
[colors]
background=1b1b1fff
text=f7f3eaff
selection=bb5e30ff
```

Шаблони бачать `name`, `slug`, `description`, `author`, `variant`, `variant_slug`, `kind` і `colors`, кожен тег
словника з його фільтрами без параметрів (`{{colors.bg.hex}}` у Mustache). Шаблони Go отримують ще `tag`, що вибирає
будь-який тег через його ланцюжок підстановки, і всі кольорові фільтри: `hex`, `hex_no_hash`, `hex_upper`, `rgb`,
`rgba ALPHA`, `rgb_float`, `oklch`, `ansi256`, `alpha P`, `lighten P`, `darken P`. Шаблон ніколи не читає інший файл,
а змінна, що не розв’язується, спричиняє помилку рендерингу в обох рушіях. Назва `relmu` зарезервована для
`convert --to relmu`.
