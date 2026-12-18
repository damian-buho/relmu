<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu recolor

```console
$ relmu recolor --help
Recolorea una imagen con una paleta, o escribe la transformación como Hald CLUT.

Cada color de la variante de la paleta es un destino. El método gaussiano da a cada píxel la media OKLab de los destinos ponderada por exp(−(ΔE/sigma)²), una mezcla suave; nearest lo ajusta al destino más cercano, para colores planos duros. --keep-lightness conserva la luminosidad de cada píxel, así sobrevive el sombreado. --hald escribe la misma transformación como PNG de Hald CLUT (nivel n: n² pasos por canal) que aplican GIMP, darktable, ImageMagick y ffmpeg. Las imágenes son PNG, JPEG, GIF, WebP o TIFF; el resultado es un PNG en stdout, o en --output como <image>-<palette>-<variant>.png.

Palabras usadas aquí:
  palette     Un archivo YAML de relmu: colores con nombre y, por variante, qué color sirve a qué etiqueta.
  variant     Un tema completo dentro de una paleta, con nombre libre: dark, light, high-contrast … Su tipo dice si es oscuro o claro.
  Hald CLUT   Una imagen que codifica una transformación de color.
  OKLCH       Un espacio de color donde pasos numéricos iguales parecen pasos iguales: L luminosidad, C croma, H tono.
  ΔE          Cuán diferentes se ven dos colores.
  lightness   Cuán claro se ve un color, de 0 % (negro) a 100 % (blanco).
  hue         A qué familia de color pertenece un color: red, orange, yellow, green … La H de OKLCH, un ángulo de 0 a 360.
  chroma      Cuán colorido es un color: 0 es gris, más alto es más vivo.
  rule pack   Un archivo de reglas (en CEL, un pequeño lenguaje de expresiones) que contiene los niveles, los mínimos y las condiciones.
  vocabulary  Cada etiqueta que relmu conoce, con sus alternativas, su nivel y los nombres que usan los editores para ella.
relmu glossary <word> dice más.

Ejemplos:
  # recolorea un fondo de pantalla con una paleta
  relmu recolor --palette ember.yaml wallpaper.png > ember-wallpaper.png
  # colores planos: cada píxel se ajusta al más cercano de la variante clara
  relmu recolor --palette ember.yaml --variant light --method nearest wallpaper.png --output out/
  # conserva el sombreado, cambia solo los colores
  relmu recolor --palette example:dusk --keep-lightness wallpaper.png > dusk-wallpaper.png
  # una mezcla más suave, que reemplaza un resultado anterior
  relmu recolor -p ember.yaml --sigma 0.15 wallpaper.png --output out/ --force
  # la misma transformación como Hald CLUT para GIMP, darktable o ffmpeg
  relmu recolor --palette ember.yaml --hald 8 --output luts/
  # con tus propios paquetes de reglas y vocabulario
  relmu recolor -p ember.yaml --rules rules/ --vocabulary vocabulary.yaml --hald 4 > lut.png

Uso:
  relmu recolor --palette <palette.yaml> (<image> | --hald <level>) [flags]

Opciones:
      --hald level          escribe un Hald CLUT de este level (2…16) en vez de recolorear una imagen
  -o, --output directorio   directorio donde escribir los archivos de salida; - o none es stdout
  -p, --palette file        file de paleta cuyos colores toma la imagen
  -f, --force               reemplaza los archivos de salida que relmu no escribió, sin preguntar
  -h, --help                muestra esta ayuda
      --keep-lightness      conserva la luminosidad de cada píxel y transforma solo su tono y croma
      --method method       method: gaussian o nearest (por defecto gaussian)
      --rules directorio    directorio de paquetes de reglas (por defecto $XDG_CONFIG_HOME/relmu/rules)
      --sigma distance      ancho gaussiano como distance en OKLab (por defecto 0.08)
      --variant variant     variant de la paleta (por defecto: la primera)
      --vocabulary archivo  archivo de vocabulario en lugar del integrado

Opciones globales:
  …

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md#relmu-recolor

Informar de un error:
  https://github.com/damian-buho/relmu/issues
```
