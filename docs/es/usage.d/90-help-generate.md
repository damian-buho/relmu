<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu generate

```console
$ relmu generate --help
Make a dark and light palette from a seed colour, a set of colours or an image.

Runs Material’s dynamic colour scheme on the seed (an image gives the colour Material’s scorer picks from it) and writes a relmu palette: surfaces, text, accent and error from the scheme, the souls every missing hue is generated from, and warning and success picked so the status colours stay apart under colour-vision simulation. The argument is a colour, a list of colours or an image file; --from-color, --from-colors and --from-image say which outright. On a terminal generate shows the palette’s colours per variant; piped, with --format yaml or into --output (as <name>.yaml) it writes the palette. Exits 4 and writes nothing when a tag or a text on its background stays below its tier. Images are PNG, JPEG, GIF, WebP or TIFF; - reads stdin.

--from-colors keeps every given colour exactly instead: the darkest and lightest are bg and fg (swapped in the light variant), neutrals close to bg serve the surface tags and the others the text tags, each chromatic colour its nearest hue name, and the most chromatic one is the accent and the soul every missing hue is generated from. The list is CSS colours split by commas, spaces or newlines; - reads it from stdin. --style and --chroma do not apply.

Styles: monochrome, neutral, tonal-spot, vibrant, expressive, fidelity, content, rainbow, fruit-salad.
Chroma presets, least chroma first: industrial, subtle, muted, normal, vibrant.

Words used here:
  seed colour               The one colour relmu generate builds a whole palette from.
  Material                  Google’s Material Design 3 colour system, which derives a whole scheme from one seed colour.
  soul                      Two palette colours, normal and bright, whose lightness and chroma every generated hue copies.
  chroma                    How colourful a colour is: 0 is grey, higher is more vivid.
  tag                       A role a colour plays: bg (background), fg (text), accent, error, comment, red … Apps ask for tags, never for fixed colours, so one palette themes every app.
  serves                    In a palette, the tags a colour fills beyond the one it is listed under: accent: {value: amber, serves: [yellow]} makes amber the yellow too.
  hue                       Which colour family a colour is: red, orange, yellow, green … The H of OKLCH, an angle from 0 to 360.
  tier                      The least contrast a tag must keep on every background it sits on: body 7:1 (Lc 75), text 4.5:1 (Lc 60), dim 3:1 (Lc 45), legible 3:1 (Lc 30).
  text on background        A text tag and the background it sits on, which must reach a tier together, such as fg on bg-selection: selected text stays readable.
  status colours            Tags that carry opposite meanings, such as error, warning and success, or added and removed lines.
  variant                   One complete theme inside a palette, named freely: dark, light, high-contrast … Its kind says whether it is dark or light.
  colour-vision deficiency  Seeing fewer colour differences than most people.
  rule pack                 A file of rules (in CEL, a small expression language) holding the tiers, floors and gates.
  vocabulary                Every tag relmu knows, with its fallbacks, tier and the names editors use for it.
relmu glossary <word> says more.

Ejemplos:
  # a whole palette from one colour: see it, then save it
  relmu generate '#eab308' > mine.yaml
  # from your wallpaper
  relmu generate wallpaper.png
  # say outright that the argument is a colour
  relmu generate --from-color '#eab308'
  # a livelier scheme with its own name
  relmu generate --from-color '#eab308' --style vibrant --name Amber > amber.yaml
  # from your wallpaper, toned down, into a directory
  relmu generate --from-image wallpaper.png --chroma muted --output palettes/
  # keep exactly the colours you already have
  relmu generate --from-colors '#1b1b1f #f7f3ea #8a8178 oklch(68% 0.16 45)' --name Ember
  # the colour list from a pipe
  printf '#1b1b1f\n#f7f3ea\n#e07a3f\n' | relmu generate --from-colors - --name Ember
  # replace an earlier palette, with your own rule packs and vocabulary
  relmu generate --from-color teal --output palettes/ --force --rules rules/ --vocabulary vocabulary.yaml

Uso:
  relmu generate [<colour> | <colours> | <image>] [flags]

Opciones:
      --from-color colour   seed colour, any CSS colour
      --from-colors list    list of CSS colours kept as given; - reads stdin
      --from-image image    seed image (PNG, JPEG, GIF, WebP or TIFF); - reads stdin
  -o, --output directorio   directorio donde escribir los archivos de salida; - o none es stdout
      --chroma preset       chroma preset every generated hue takes from the souls (por defecto normal)
  -f, --force               reemplaza los archivos de salida que relmu no escribió, sin preguntar
  -h, --help                muestra esta ayuda
      --name name           palette name (default: the image file name, else the nearest colour name)
      --rules directorio    directorio de paquetes de reglas (por defecto $XDG_CONFIG_HOME/relmu/rules)
      --style style         Material scheme style (por defecto tonal-spot)
      --vocabulary archivo  archivo de vocabulario en lugar del integrado

Opciones globales:
  …

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md#relmu-generate

Informar de un error:
  https://github.com/damian-buho/relmu/issues
```
