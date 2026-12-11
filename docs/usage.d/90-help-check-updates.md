<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu check-updates

```console
$ relmu check-updates --help
Compare this version with the latest release (one HTTPS request to kiota.ch).

Examples:
  # is a newer relmu out?
  relmu check-updates
  # only the answer, waiting up to 30 seconds on a slow line
  relmu check-updates --quiet --timeout 30s

Usage:
  relmu check-updates [flags]

Flags:
      --timeout duration  duration each request may take, such as 10s (default 10s)
  -h, --help              show this help

Global flags:
  …

Documentation:
  https://github.com/damian-buho/relmu/blob/main/docs/USAGE.md#relmu-check-updates

Report a bug:
  https://github.com/damian-buho/relmu/issues
```
