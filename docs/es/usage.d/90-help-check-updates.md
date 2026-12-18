<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu check-updates

```console
$ relmu check-updates --help
Compara esta versión con la última versión publicada (una solicitud HTTPS a kiota.ch).

Ejemplos:
  # ¿hay un relmu más nuevo?
  relmu check-updates
  # solo la respuesta, esperando hasta 30 segundos en una línea lenta
  relmu check-updates --quiet --timeout 30s

Uso:
  relmu check-updates [flags]

Opciones:
      --timeout duración  duración que puede tardar cada solicitud, como 10s (por defecto 10s)
  -h, --help              muestra esta ayuda

Opciones globales:
  …

Documentación:
  https://github.com/damian-buho/relmu/blob/main/docs/es/USAGE.md#relmu-check-updates

Informar de un error:
  https://github.com/damian-buho/relmu/issues
```
