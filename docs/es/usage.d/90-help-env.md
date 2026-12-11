<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu env

```console
$ relmu env --help
Print every tag of a palette variant as shell variables.

Each tag becomes RELMU_<TAG>_HEX and RELMU_<TAG>_R, _G and _B (0–255), the tag upper-cased with every other character as _. --shell picks sh (export NAME=value) or fish (set -gx NAME value); --format json or yaml prints them as one object. Like build, env prints nothing and exits 4 when text stays below its tier. Use - to read the palette from stdin, example:<name> for an example palette.

Words used here:
  tag         A role a colour plays: bg (background), fg (text), accent, error, comment, red … Apps ask for tags, never for fixed colours, so one palette themes every app.
  variant     One complete theme inside a palette, named freely: dark, light, high-contrast … Its kind says whether it is dark or light.
  tier        The least contrast a tag must keep on every background it sits on, as a WCAG ratio and an APCA score.
  rule pack   A file of rules (in CEL, a small expression language) holding the tiers, floors and gates.
  vocabulary  Every tag relmu knows, with its fallbacks, tier and the names editors use for it.
relmu glossary <word> says more.

Ejemplos:
  # load the first variant into this shell
  eval "$(relmu env ember.yaml)"
  # the light variant for fish, saved to source later
  relmu env ember.yaml --variant light --shell fish > ember-light.fish
  # every variable as JSON
  relmu env example:beacon --format json
  # with your own rule packs and vocabulary
  relmu env ember.yaml --rules rules/ --vocabulary vocabulary.yaml

Uso:
  relmu env <palette.yaml> [flags]

Opciones:
  -h, --help                muestra esta ayuda
      --rules directorio    directorio de paquetes de reglas (por defecto $XDG_CONFIG_HOME/relmu/rules)
      --shell shell         the shell syntax: sh or fish (por defecto sh)
      --variant variant     the variant to print: a name, dark or light (default the palette’s first)
      --vocabulary archivo  archivo de vocabulario en lugar del integrado

Opciones globales:
  …

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md#relmu-env

Informar de un error:
  https://github.com/damian-buho/relmu/issues
```
