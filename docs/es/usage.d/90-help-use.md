<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu use

```console
$ relmu use --help
Tematiza tus aplicaciones con una paleta y cámbialas a ella.

use escribe cada variante de la paleta como los archivos de tema de cada aplicación, en el lugar donde la aplicación los lee, y añade la paleta y esos destinos a la configuración del host, para que un relmu build posterior los reescriba. Cada destino que la configuración del host ya lista para la paleta también se reescribe, manteniendo todas sus aplicaciones en el mismo tema; --for elige las aplicaciones añadidas y cambiadas. Una paleta de ejemplo o de paquete se copia primero a $XDG_CONFIG_HOME/relmu/palettes/ para que la edites; tu propio archivo se queda donde está.

Luego cambia cada aplicación a la primera variante, o a --variant; las aplicaciones que siguen el ajuste claro u oscuro del sistema reciben ambas. Cambiar edita la propia configuración de la aplicación, así que use pregunta una vez en una terminal; --yes cambia sin preguntar, --dry-run muestra cada cambio y no hace ninguno. Sin --for, use ofrece las aplicaciones que encuentra en esta máquina, en orden de tabla (terminales, editores, gráficos, shells), marcando las que aún no tienen directorio de configuración.

Palabras usadas aquí:
  palette      Un archivo YAML de relmu: colores con nombre y, por variante, qué color sirve a qué etiqueta.
  variant      Un tema completo dentro de una paleta, con nombre libre: dark, light, high-contrast … Su tipo dice si es oscuro o claro.
  pack         Un directorio de complementos que relmu encuentra por sí mismo: formatos extra de aplicaciones (destinos), paquetes de reglas, conjuntos con nombre y paletas.
  host config  $XDG_CONFIG_HOME/relmu/config.yaml: qué paleta va a qué archivo de cada aplicación en esta máquina.
  target       Un archivo de aplicación que relmu escribe desde una paleta, como un esquema de colores de Konsole o un tema de VS Code.
  rule pack    Un archivo de reglas (en CEL, un pequeño lenguaje de expresiones) que contiene los niveles, los mínimos y las condiciones.
  vocabulary   Cada etiqueta que relmu conoce, con sus alternativas, su nivel y los nombres que usan los editores para ella.
relmu glossary <word> dice más.

Ejemplos:
  # tematiza kitty y Zed con tu paleta
  relmu use ember.yaml --for kitty,zed --yes
  # aplicar el tema a cada aplicación encontrada aquí
  relmu use example:dusk --for all --yes
  # empieza desde un ejemplo: copiado para editar y luego usado
  relmu use example:dusk --for ghostty --yes
  # cambia a la variante clara
  relmu use ember.yaml --for kitty --variant light --yes
  # muestra qué cambiaría, sin cambiar nada
  relmu use ember.yaml --for kitty,zed --dry-run
  # reemplaza archivos de tema que relmu no escribió
  relmu use ember.yaml --for kitty --yes --force
  # con tus propios paquetes de reglas, destinos y vocabulario
  relmu use ember.yaml --for kitty --yes --rules rules/ --targets targets/ --vocabulary vocabulary.yaml

Uso:
  relmu use <palette> [flags]

Opciones:
  -n, --dry-run             di qué se escribiría y cambiaría, sin cambiar nada
      --for apps            las apps que añadir y cambiar, separadas por comas, o all para cada aplicación encontrada aquí (por defecto: preguntar entre las encontradas)
  -f, --force               reemplaza archivos de tema que relmu no escribió, sin preguntar
  -h, --help                muestra esta ayuda
      --rules directorio    directorio de paquetes de reglas (por defecto $XDG_CONFIG_HOME/relmu/rules)
      --targets directorio  directorio de destinos declarados (por defecto $XDG_CONFIG_HOME/relmu/targets)
      --variant variant     la variant a la que cambian las aplicaciones (por defecto: la primera)
      --vocabulary archivo  archivo de vocabulario en lugar del integrado
  -y, --yes                 cambia las aplicaciones sin preguntar

Opciones globales:
  …

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md#relmu-use

Informar de un error:
  https://github.com/damian-buho/relmu/issues
```
