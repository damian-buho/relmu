<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# Пакети

Пакет збирає цілі, їхні шаблони, пакети правил, іменовані набори та палітри в одному каталозі, щоб ними можна було
ділитися й версіонувати разом. relmu знаходить кожен каталог із `pack.yaml` у `$XDG_CONFIG_HOME/relmu/packs/`,
`$XDG_DATA_HOME/relmu/packs/` і `.relmu/packs/` проєкту — найближчого з поточного каталогу та його батьківських, що
містить `.relmu/`; назва пакета, що трапляється у двох місцях, є помилкою, яка називає обидва. Вміст лежить у фіксованих
підкаталогах:

- `targets/` (оголошені цілі та їхні шаблони) і `rules/` (пакети правил) додаються до `build` і `convert` поряд із
  `--targets` і `--rules`. Цілі з усіх каталогів утворюють одну множину, тож `extends` сягає цілі власної або іншого
  пакета; ціль чи пакет правил, оголошені двічі, є помилкою, яка називає обидва файли.
- `palettes/<name>.yaml` збирається як `relmu build pack:<pack>/<name>`, а `pack:<pack>/<name>` працює як `path`
  палітри в конфігурації хоста.
- `names/` лише рахується, доки relmu не читатиме іменовані набори.

`relmu packs --check` завантажує кожну ціль, пакет правил і палітру та завершується з кодом 2 на першій зламаній.
`RELMU_NO_PACKS=1` вимикає пакети. Схема — `schema/pack-v1.json`.

```yaml
# ~/.local/share/relmu/packs/kitty-extras/pack.yaml
schema: 1
name: kitty-extras
version: 1.0.0
licence: MIT
homepage: https://example.org/kitty-extras
```

```console
$ relmu packs
kitty-extras 1.0.0 (MIT)  targets 1, rules 0, names 0, palettes 1
  /home/me/.local/share/relmu/packs/kitty-extras
```
