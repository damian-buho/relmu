<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu generate

```console
$ relmu generate --help
Crea una paleta oscura y clara a partir de un color semilla, un conjunto de colores o una imagen.

Ejecuta el esquema de color dinámico de Material sobre la semilla (una imagen da el color que su puntuador elige de ella) y escribe una paleta de relmu: superficies, texto, acento y error del esquema, los tonos de los que se genera cada tono faltante, y warning y success elegidos para que los colores de estado se mantengan separados bajo simulación de visión del color. El argumento es un color, una lista de colores o un archivo de imagen; --from-color, --from-colors y --from-image lo dicen directamente. En una terminal generate muestra los colores de la paleta por variante; por tubería, con --format yaml o hacia --output (como <name>.yaml) escribe la paleta. Sale con 4 y no escribe nada cuando una etiqueta o un texto sobre su fondo queda por debajo de su nivel. Las imágenes son PNG, JPEG, GIF, WebP o TIFF; - lee stdin.

--from-colors conserva exactamente cada color dado: el más oscuro y el más claro son bg y fg (intercambiados en la variante clara), los neutros cercanos a bg sirven las etiquetas de superficie y los demás las de texto, cada color cromático su nombre de tono más cercano, y el más cromático es el acento y el tono del que se genera cada tono faltante. La lista son colores CSS separados por comas, espacios o saltos de línea; - la lee de stdin. --style y --chroma no se aplican.

Estilos: monochrome, neutral, tonal-spot, vibrant, expressive, fidelity, content, rainbow, fruit-salad.
Ajustes de croma, del menos cromático al más: industrial, subtle, muted, normal, vibrant.

Palabras usadas aquí:
  seed colour               El único color del que relmu generate construye toda una paleta.
  Material                  El sistema de color Material Design 3 de Google, que deriva todo un esquema de un solo color semilla.
  tone                      Dos colores de la paleta, normal y brillante, cuya luminosidad y croma copia cada tono generado.
  chroma                    Cuán colorido es un color: 0 es gris, más alto es más vivo.
  tag                       Un papel que juega un color: bg (fondo), fg (texto), accent, error, comment, red … Las aplicaciones piden etiquetas, nunca colores fijos, así que una paleta tematiza cada aplicación.
  serves                    En una paleta, las etiquetas que un color cubre además de aquella bajo la que se lista: accent: {value: amber, serves: [yellow]} hace que amber sea también el yellow.
  hue                       A qué familia de color pertenece un color: red, orange, yellow, green … La H de OKLCH, un ángulo de 0 a 360.
  tier                      El contraste mínimo que una etiqueta debe mantener en cada fondo en el que se apoya, como ratio WCAG y puntuación APCA.
  text on background        Una etiqueta de texto y el fondo sobre el que se apoya, que deben alcanzar un nivel juntos, como fg sobre bg-selection: el texto seleccionado sigue siendo legible.
  status colours            Etiquetas con significados opuestos, como error, warning y success, o líneas añadidas y eliminadas.
  variant                   Un tema completo dentro de una paleta, con nombre libre: dark, light, high-contrast … Su tipo dice si es oscuro o claro.
  colour-vision deficiency  Ver menos diferencias de color que la mayoría.
  rule pack                 Un archivo de reglas (en CEL, un pequeño lenguaje de expresiones) que contiene los niveles, los mínimos y las condiciones.
  vocabulary                Cada etiqueta que relmu conoce, con sus alternativas, su nivel y los nombres que usan los editores para ella.
relmu glossary <word> dice más.

Ejemplos:
  # una paleta entera desde un color: verla y luego guardarla
  relmu generate '#eab308' > mine.yaml
  # desde tu fondo de pantalla
  relmu generate wallpaper.png
  # di directamente que el argumento es un color
  relmu generate --from-color '#eab308'
  # un esquema más vivo con nombre propio
  relmu generate --from-color '#eab308' --style vibrant --name Amber > amber.yaml
  # desde tu fondo de pantalla, atenuado, a un directorio
  relmu generate --from-image wallpaper.png --chroma muted --output palettes/
  # conserva exactamente los colores que ya tienes
  relmu generate --from-colors '#1b1b1f #f7f3ea #8a8178 oklch(68% 0.16 45)' --name Ember
  # la lista de colores desde una tubería
  printf '#1b1b1f\n#f7f3ea\n#e07a3f\n' | relmu generate --from-colors - --name Ember
  # reemplaza una paleta anterior, con tus propios paquetes de reglas y vocabulario
  relmu generate --from-color teal --output palettes/ --force --rules rules/ --vocabulary vocabulary.yaml

Uso:
  relmu generate [<colour> | <colours> | <image>] [flags]

Opciones:
      --from-color colour   colour semilla, cualquier color CSS
      --from-colors list    list de colores CSS conservados tal cual; - lee stdin
      --from-image image    image semilla (PNG, JPEG, GIF, WebP o TIFF); - lee stdin
  -o, --output directorio   directorio donde escribir los archivos de salida; - o none es stdout
      --chroma preset       preset de croma que cada tono generado copia de los tonos (por defecto normal)
  -f, --force               reemplaza los archivos de salida que relmu no escribió, sin preguntar
  -h, --help                muestra esta ayuda
      --name name           name de la paleta (por defecto: el nombre del archivo de imagen, si no el nombre de color más cercano)
      --rules directorio    directorio de paquetes de reglas (por defecto $XDG_CONFIG_HOME/relmu/rules)
      --style style         esquema de Material style (por defecto tonal-spot)
      --vocabulary archivo  archivo de vocabulario en lugar del integrado

Opciones globales:
  …

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md#relmu-generate

Informar de un error:
  https://github.com/damian-buho/relmu/issues
```
