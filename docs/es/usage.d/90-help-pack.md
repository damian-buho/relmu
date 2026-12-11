<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu pack

```console
$ relmu pack --help
Lista y comprueba los paquetes que relmu encuentra.

A pack is a directory of add-ons that relmu finds by itself, like a plugin: app formats, rules, colour names and palettes someone shares.

Un paquete es un directorio con un pack.yaml; sus subdirectorios targets y rules se suman a build y convert, su subdirectorio names añade conjuntos con nombre (*.tsv) a relmu name, y una paleta en su subdirectorio palettes se construye como pack:<pack>/<palette>. Los paquetes se buscan en $XDG_CONFIG_HOME/relmu/packs, $XDG_DATA_HOME/relmu/packs y .relmu/packs del directorio superior más cercano que contenga .relmu; un nombre que aparece dos veces es un error. RELMU_NO_PACKS=1 desactiva los paquetes.

Words used here:
  pack       A directory of add-ons relmu finds by itself: extra app formats (targets), rule packs, named sets and palettes.
  target     An app file relmu writes from a palette, such as a Konsole colour scheme or a VS Code theme.
  rule pack  A file of rules (in CEL, a small expression language) holding the tiers, floors and gates.
  named set  A list of colour names with their colours (CSS, X11, xkcd, ISCC–NBS, Tailwind …).
  palette    A relmu YAML file: named colours, and per variant which colour serves which tag.
relmu glossary <word> says more.

Ejemplos:
  # which packs relmu finds, and where
  relmu pack list
  # load everything they hold, failing on the first broken file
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
