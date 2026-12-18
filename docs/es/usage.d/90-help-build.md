<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu build

```console
$ relmu build --help
Resuelve cada etiqueta de una paleta, exige a cada una su nivel de contraste e informa.

Para cada variante, build calcula el color de cada etiqueta (bg, fg, accent, red …): el color que la sirve, si no su alternativa, si no uno generado a partir del tono. Luego comprueba que cada etiqueta de texto siga siendo legible sobre cada fondo en el que se apoya, ajustando la luminosidad donde no alcanza.

Imprime un resumen con cada etiqueta y texto sobre fondo por debajo de su nivel, el informe completo con --all, o --format json, yaml o markdown. Sale con 4 cuando una etiqueta con nivel o un texto de la paleta sobre fondo queda por debajo de su nivel. Los paquetes de reglas del directorio rules reemplazan a los integrados del mismo nombre. Usa - para leer la paleta de stdin, example:<name> para una paleta de ejemplo.

Cuando la configuración del host ($XDG_CONFIG_HOME/relmu/config.yaml) incluye el archivo de paleta, build escribe entonces todos sus destinos, ya sea un archivo completo o la región entre sus marcadores; no se escribe nada mientras algo quede por debajo de su nivel.

Palabras usadas aquí:
  tag                 Un papel que juega un color: bg (fondo), fg (texto), accent, error, comment, red … Las aplicaciones piden etiquetas, nunca colores fijos, así que una paleta tematiza cada aplicación.
  variant             Un tema completo dentro de una paleta, con nombre libre: dark, light, high-contrast … Su tipo dice si es oscuro o claro.
  serves              En una paleta, las etiquetas que un color cubre además de aquella bajo la que se lista: accent: {value: amber, serves: [yellow]} hace que amber sea también el yellow.
  fallback            De dónde toma su color una etiqueta que ningún color sirve: info recurre a blue, luego a cyan, luego a accent.
  tone                Dos colores de la paleta, normal y brillante, cuya luminosidad y croma copia cada tono generado.
  tier                El contraste mínimo que una etiqueta debe mantener en cada fondo en el que se apoya, como ratio WCAG y puntuación APCA.
  adjustment          Un cambio que build hace a un color para que el texto siga siendo legible: más claro u oscuro hasta alcanzar su nivel, o un poco más cromático para que dos tonos se separen.
  text on background  Una etiqueta de texto y el fondo sobre el que se apoya, que deben alcanzar un nivel juntos, como fg sobre bg-selection: el texto seleccionado sigue siendo legible.
  rule pack           Un archivo de reglas (en CEL, un pequeño lenguaje de expresiones) que contiene los niveles, los mínimos y las condiciones.
  host config         $XDG_CONFIG_HOME/relmu/config.yaml: qué paleta va a qué archivo de cada aplicación en esta máquina.
  target              Un archivo de aplicación que relmu escribe desde una paleta, como un esquema de colores de Konsole o un tema de VS Code.
  vocabulary          Cada etiqueta que relmu conoce, con sus alternativas, su nivel y los nombres que usan los editores para ella.
relmu glossary <word> dice más.

Ejemplos:
  # ¿es legible cada texto de esta paleta?
  relmu build ember.yaml
  # prueba una paleta de ejemplo, sin archivo
  relmu build example:beacon
  # una sola variante, oscura o clara
  relmu build ember.yaml --variant dark
  # el informe completo: cada etiqueta, texto sobre fondo y ajuste
  relmu build ember.yaml --all
  # di qué archivos de aplicaciones cambiarían, sin escribir nada
  relmu build ember.yaml --dry-run
  # reemplaza archivos de aplicaciones que relmu no escribió, sin preguntar
  relmu build ember.yaml --force
  # el informe como JSON, para scripts
  relmu build ember.yaml --format json
  # lee la paleta de una tubería
  relmu build - < ember.yaml
  # con tus propios paquetes de reglas, destinos y vocabulario
  relmu build ember.yaml --rules rules/ --targets targets/ --vocabulary vocabulary.yaml

Uso:
  relmu build <palette.yaml> [flags]

Opciones:
  -a, --all                 imprime el informe completo: cada etiqueta, texto sobre fondo, color parecido y ajuste
  -n, --dry-run             renderiza los destinos e indica qué archivos cambiarían, sin escribir
      --variant variant     la variant a construir: un nombre, dark o light (por defecto, todas las variantes)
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
