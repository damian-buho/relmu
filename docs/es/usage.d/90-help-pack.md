<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu pack

```console
$ relmu pack --help
Lista y comprueba los paquetes que relmu encuentra.

Un paquete es un directorio de complementos que relmu encuentra por sí mismo, como un plugin: formatos de aplicaciones, reglas, nombres de colores y paletas que alguien comparte.

Un paquete es un directorio con un pack.yaml; sus subdirectorios targets y rules se suman a build y convert, su subdirectorio names añade conjuntos con nombre (*.tsv) a relmu name, y una paleta en su subdirectorio palettes se construye como pack:<pack>/<palette>. Los paquetes se buscan en $XDG_CONFIG_HOME/relmu/packs, $XDG_DATA_HOME/relmu/packs y .relmu/packs del directorio superior más cercano que contenga .relmu; un nombre que aparece dos veces es un error. RELMU_NO_PACKS=1 desactiva los paquetes.

Palabras usadas aquí:
  pack       Un directorio de complementos que relmu encuentra por sí mismo: formatos extra de aplicaciones (destinos), paquetes de reglas, conjuntos con nombre y paletas.
  target     Un archivo de aplicación que relmu escribe desde una paleta, como un esquema de colores de Konsole o un tema de VS Code.
  rule pack  Un archivo de reglas (en CEL, un pequeño lenguaje de expresiones) que contiene los niveles, los mínimos y las condiciones.
  named set  Una lista de nombres de colores con sus colores (CSS, X11, xkcd, ISCC–NBS, Tailwind …).
  palette    Un archivo YAML de relmu: colores con nombre y, por variante, qué color sirve a qué etiqueta.
relmu glossary <word> dice más.

Ejemplos:
  # qué paquetes encuentra relmu y dónde
  relmu pack list
  # carga todo lo que contienen, fallando en el primer archivo roto
  relmu pack check

Uso:
  relmu pack <comando> [opciones]

Comandos:
  check  Carga cada destino, paquete de reglas y paleta de cada paquete, y falla en el primero roto
  list   Lista los paquetes que relmu encuentra y de dónde viene cada uno

Opciones:
  …

Opciones globales:
  …

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md#relmu-pack

Informar de un error:
  https://github.com/damian-buho/relmu/issues

Ejecuta relmu pack <comando> --help para ver las opciones de un comando.
```
