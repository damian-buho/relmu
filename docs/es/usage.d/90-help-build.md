<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu build

```console
$ relmu build --help
Resuelve cada etiqueta de una paleta, exige a cada una su nivel de contraste e informa.

For each variant, build works out the colour of every tag (bg, fg, accent, red …): the colour that serves it, else its fallback, else one generated from the soul. It then checks that every text tag stays readable on each background it sits on, nudging lightness where it falls short.

Prints a summary with every tag and pair below its tier, the full report with --all, or --format json, yaml or markdown. Exits 4 when a tiered tag or a palette pair stays below its tier. Rule packs in the rules directory replace the embedded ones of the same name. Use - to read the palette from stdin, example:<name> for an example palette.

Cuando la configuración del host ($XDG_CONFIG_HOME/relmu/config.yaml) incluye el archivo de paleta, build escribe entonces todos sus destinos, ya sea un archivo completo o la región entre sus marcadores; no se escribe nada mientras algo quede por debajo de su nivel.

Words used here:
  tag          A role a colour plays: bg (background), fg (text), accent, error, comment, red … Apps ask for tags, never for fixed colours, so one palette themes every app.
  variant      One complete theme inside a palette, named freely: dark, light, high-contrast … Its kind says whether it is dark or light.
  serves       In a palette, the tags a colour fills beyond the one it is listed under: accent: {value: amber, serves: [yellow]} makes amber the yellow too.
  fallback     Where a tag no colour serves borrows its colour: info falls back to blue, then cyan, then accent.
  soul         Two palette colours, normal and bright, whose lightness and chroma every generated hue copies.
  tier         The least contrast a tag must keep on every background it sits on: body 7:1 (Lc 75), text 4.5:1 (Lc 60), dim 3:1 (Lc 45), legible 3:1 (Lc 30).
  nudge        A lightness change build makes so a tag reaches its tier.
  pair         Two tags, a text and a background, that must reach a tier together, such as fg on bg-selection.
  rule pack    A file of rules (in CEL, a small expression language) holding the tiers, floors and gates.
  host config  $XDG_CONFIG_HOME/relmu/config.yaml: which palette goes to which app file on this machine.
  target       An app file relmu writes from a palette, such as a Konsole colour scheme or a VS Code theme.
  vocabulary   Every tag relmu knows, with its fallbacks, tier and the names editors use for it.
relmu glossary <word> says more.

Ejemplos:
  # is every text of this palette readable?
  relmu build ember.yaml
  # try an example palette, no file needed
  relmu build example:beacon
  # the full report: every tag, pair and nudge
  relmu build ember.yaml --all
  # say which app files would change, write nothing
  relmu build ember.yaml --dry-run
  # replace app files relmu did not write, without asking
  relmu build ember.yaml --force
  # the report as JSON, for scripts
  relmu build ember.yaml --format json
  # read the palette from a pipe
  relmu build - < ember.yaml
  # with your own rule packs, targets and vocabulary
  relmu build ember.yaml --rules rules/ --targets targets/ --vocabulary vocabulary.yaml

Uso:
  relmu build <palette.yaml> [flags]

Opciones:
  -a, --all                 imprime el informe completo: cada etiqueta, par, par de tonos cercanos y ajuste
  -n, --dry-run             renderiza los destinos e indica qué archivos cambiarían, sin escribir
  -f, --force               reemplaza los archivos de destino que relmu no escribió, sin preguntar
  -h, --help                muestra esta ayuda
      --rules directorio    directorio de paquetes de reglas (por defecto $XDG_CONFIG_HOME/relmu/rules)
      --targets directorio  directorio de destinos declarados (por defecto $XDG_CONFIG_HOME/relmu/targets)
      --vocabulary archivo  archivo de vocabulario en lugar del integrado

Opciones globales:
  …

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md#relmu-build

Informar de un error:
  https://github.com/damian-buho/relmu/issues
```
