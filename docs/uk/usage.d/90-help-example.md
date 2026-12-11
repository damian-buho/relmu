<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu example

```console
$ relmu example --help
List the example palettes relmu ships, or print one to start your own from.

Every palette command takes example:<name> wherever it takes a palette file, so the examples work with no file at hand. Dusk explains every key of the palette format in a comment; Beacon shows a high-contrast variant with raised floors.

Words used here:
  palette  A relmu YAML file: named colours, and per variant which colour serves which tag.
  variant  One complete theme inside a palette, named freely: dark, light, high-contrast … Its kind says whether it is dark or light.
  floor    The two numbers that make a tier: a WCAG ratio and an APCA Lc.
relmu glossary <word> says more.

Приклади:
  # list the examples with their descriptions
  relmu example
  # copy one to edit as your own palette
  relmu example dusk > my-palette.yaml
  # check an example without saving it
  relmu build example:beacon
  # names only, one per line
  relmu example --quiet

Використання:
  relmu example [name] [flags]

Прапорці:
  …

Глобальні прапорці:
  …

Документація:
  https://github.com/damian-buho/relmu/blob/main/docs/uk/USAGE.md#relmu-example

Повідомити про помилку:
  https://github.com/damian-buho/relmu/issues
```
