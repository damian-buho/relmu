<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu glossary

```console
$ relmu glossary --help
Explica las palabras de color y de relmu que usan la ayuda y los informes.

Sin término, cada entrada. Un término coincide con su nombre u otra grafía (lc encuentra APCA, cvd encuentra colour-vision deficiency); relmu help <term> hace lo mismo.

Ejemplos:
  # cada entrada
  relmu glossary
  # qué significan nivel y tono
  relmu glossary tier tone
  # lo mismo mediante help, con otra grafía
  relmu help lc
  # cada entrada como JSON, para otras herramientas
  relmu glossary --format json

Uso:
  relmu glossary [term]... [flags]

Opciones:
  …

Opciones globales:
  …

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md#relmu-glossary

Informar de un error:
  https://github.com/damian-buho/relmu/issues
```
