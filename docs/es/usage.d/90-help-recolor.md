<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu recolor

```console
$ relmu recolor --help
Recolour an image to a palette, or write the mapping as a Hald CLUT.

Every colour of the palette variant is a destination. The gaussian method gives each pixel the OKLab mean of the destinations weighted by exp(−(ΔE/sigma)²), a soft blend; nearest snaps it to the closest destination, for hard flat colours. --keep-lightness keeps each pixel’s lightness, so shading survives. --hald writes the same mapping as a Hald CLUT PNG (level n: n² steps per channel) that GIMP, darktable, ImageMagick and ffmpeg apply. Images are PNG, JPEG, GIF, WebP or TIFF; the result is a PNG on stdout, or in --output as <image>-<palette>-<variant>.png.

Words used here:
  palette     A relmu YAML file: named colours, and per variant which colour serves which tag.
  variant     One complete theme inside a palette, named freely: dark, light, high-contrast … Its kind says whether it is dark or light.
  Hald CLUT   An image that encodes a colour mapping.
  OKLCH       A colour space where equal number steps look like equal steps: L lightness, C chroma, H hue.
  ΔE          How different two colours look.
  lightness   How light a colour looks, from 0 % (black) to 100 % (white).
  hue         Which colour family a colour is: red, orange, yellow, green … The H of OKLCH, an angle from 0 to 360.
  chroma      How colourful a colour is: 0 is grey, higher is more vivid.
  rule pack   A file of rules (in CEL, a small expression language) holding the tiers, floors and gates.
  vocabulary  Every tag relmu knows, with its fallbacks, tier and the names editors use for it.
relmu glossary <word> says more.

Ejemplos:
  # recolour a wallpaper to a palette
  relmu recolor --palette ember.yaml wallpaper.png > ember-wallpaper.png
  # flat colours: each pixel snaps to the nearest one of the light variant
  relmu recolor --palette ember.yaml --variant light --method nearest wallpaper.png --output out/
  # keep the shading, change only the colours
  relmu recolor --palette example:dusk --keep-lightness wallpaper.png > dusk-wallpaper.png
  # a softer blend, replacing an earlier result
  relmu recolor -p ember.yaml --sigma 0.15 wallpaper.png --output out/ --force
  # the same mapping as a Hald CLUT for GIMP, darktable or ffmpeg
  relmu recolor --palette ember.yaml --hald 8 --output luts/
  # with your own rule packs and vocabulary
  relmu recolor -p ember.yaml --rules rules/ --vocabulary vocabulary.yaml --hald 4 > lut.png

Uso:
  relmu recolor --palette <palette.yaml> (<image> | --hald <level>) [flags]

Opciones:
      --hald level          write a Hald CLUT of this level (2…16) instead of recolouring an image
  -o, --output directorio   directorio donde escribir los archivos de salida; - o none es stdout
  -p, --palette file        palette file whose colours the image takes
  -f, --force               reemplaza los archivos de salida que relmu no escribió, sin preguntar
  -h, --help                muestra esta ayuda
      --keep-lightness      keep each pixel’s lightness and map only its hue and chroma
      --method method       method: gaussian or nearest (por defecto gaussian)
      --rules directorio    directorio de paquetes de reglas (por defecto $XDG_CONFIG_HOME/relmu/rules)
      --sigma distance      gaussian width as an OKLab distance (por defecto 0.08)
      --variant variant     palette variant (default: the first)
      --vocabulary archivo  archivo de vocabulario en lugar del integrado

Opciones globales:
  …

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md#relmu-recolor

Informar de un error:
  https://github.com/damian-buho/relmu/issues
```
