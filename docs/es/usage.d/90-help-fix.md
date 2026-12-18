<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu fix

```console
$ relmu fix --help
Hace que el tema de una aplicación cumpla cada nivel de contraste, en su propio formato.

Para un tema que no hiciste, como uno descargado para tu terminal, cuyo texto cuesta leer sobre su fondo.

Importa el archivo como convert, mueve cada color por debajo de su nivel a la luminosidad más cercana que pasa (el croma y el tono se conservan), imprime cada movimiento en stderr y escribe el tema de vuelta en su propio formato, o en --to. Un archivo de salida va a stdout; varios necesitan --output. --format json o yaml imprime el informe en su lugar: en stderr junto al tema, o en stdout cuando --output escribe el tema en archivos. Sale con 4 y no escribe nada cuando una etiqueta o un texto sobre su fondo no puede alcanzar su nivel. Usa - con --from para leer stdin.

--dry-run no escribe nada y dice qué colores se moverían y qué etiquetas del archivo escrito seguirían por debajo de su nivel; --check además sale con 4 cuando algo se movería, para CI.

Palabras usadas aquí:
  tier                El contraste mínimo que una etiqueta debe mantener en cada fondo en el que se apoya, como ratio WCAG y puntuación APCA.
  tag                 Un papel que juega un color: bg (fondo), fg (texto), accent, error, comment, red … Las aplicaciones piden etiquetas, nunca colores fijos, así que una paleta tematiza cada aplicación.
  text on background  Una etiqueta de texto y el fondo sobre el que se apoya, que deben alcanzar un nivel juntos, como fg sobre bg-selection: el texto seleccionado sigue siendo legible.
  lightness           Cuán claro se ve un color, de 0 % (negro) a 100 % (blanco).
  chroma              Cuán colorido es un color: 0 es gris, más alto es más vivo.
  hue                 A qué familia de color pertenece un color: red, orange, yellow, green … La H de OKLCH, un ángulo de 0 a 360.
  target              Un archivo de aplicación que relmu escribe desde una paleta, como un esquema de colores de Konsole o un tema de VS Code.
  rule pack           Un archivo de reglas (en CEL, un pequeño lenguaje de expresiones) que contiene los niveles, los mínimos y las condiciones.
  vocabulary          Cada etiqueta que relmu conoce, con sus alternativas, su nivel y los nombres que usan los editores para ella.
relmu glossary <word> dice más.

Ejemplos:
  # hacer legible un esquema de Konsole, mismo formato
  relmu fix ember-dark.colorscheme > ember-fixed.colorscheme
  # corrígelo y escribe un tema de kitty
  relmu fix ember-dark.colorscheme --to kitty
  # de una tubería, nombrando el formato de entrada
  relmu fix --from konsole - < ember-dark.colorscheme
  # decir qué colores se moverían, no escribir nada
  relmu fix ember-dark.colorscheme --dry-run
  # falla cuando el tema necesita un arreglo, para CI
  relmu fix ember-dark.colorscheme --check
  # a un directorio, reemplazando archivos de una ejecución anterior
  relmu fix ember-dark.colorscheme --to css --option prefix=ember --output out/ --force
  # con tus propios destinos, paquetes de reglas y vocabulario
  relmu fix ember-dark.colorscheme --targets targets/ --rules rules/ --vocabulary vocabulary.yaml

Uso:
  relmu fix <theme-file> [flags]

Opciones:
      --check               como --dry-run, pero sale con 4 cuando algún color se movería
  -n, --dry-run             decir qué colores se moverían y qué etiquetas seguirían por debajo de su nivel, sin escribir
      --from formato        formato de entrada (por defecto: el que reclama el sufijo del archivo)
  -o, --output directorio   directorio donde escribir los archivos de salida; - o none es stdout
      --to formato          formato de salida (por defecto: el formato de entrada)
  -f, --force               reemplaza los archivos de salida que relmu no escribió, sin preguntar
  -h, --help                muestra esta ayuda
      --option clave=valor  opción del formato como clave=valor, por ejemplo prefix=ember para css (repetible)
      --rules directorio    directorio de paquetes de reglas (por defecto $XDG_CONFIG_HOME/relmu/rules)
      --targets directorio  directorio de destinos declarados (por defecto $XDG_CONFIG_HOME/relmu/targets)
      --vocabulary archivo  archivo de vocabulario en lugar del integrado

Opciones globales:
  …

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md#relmu-fix

Informar de un error:
  https://github.com/damian-buho/relmu/issues
```
