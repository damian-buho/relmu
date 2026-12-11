<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu fmt

```console
$ relmu fmt --help
Rewrite every colour of a palette as canonical oklch().

Rewrites each file in place and keeps comments. Palette colours are sorted by name; variant colours keep their order, because the first colour to claim a tag owns it. Use - to read stdin and write stdout.

Words used here:
  OKLCH    A colour space where equal number steps look like equal steps: L lightness, C chroma, H hue.
  tag      A role a colour plays: bg (background), fg (text), accent, error, comment, red … Apps ask for tags, never for fixed colours, so one palette themes every app.
  variant  One complete theme inside a palette, named freely: dark, light, high-contrast … Its kind says whether it is dark or light.
relmu glossary <word> says more.

Examples:
  # rewrite every colour as oklch(), in place
  relmu fmt ember.yaml
  # which files would change, writing nothing
  relmu fmt --dry-run palettes/*.yaml
  # from a pipe to stdout
  relmu fmt - < ember.yaml
  # start your own palette from an example, then tidy it
  relmu example paper > paper.yaml && relmu fmt paper.yaml

Usage:
  relmu fmt <palette.yaml>... [flags]

Flags:
  -n, --dry-run  report which files would change, write nothing
  -h, --help     show this help

Global flags:
  …

Documentation:
  https://github.com/damian-buho/relmu/blob/main/docs/USAGE.md#relmu-fmt

Report a bug:
  https://github.com/damian-buho/relmu/issues
```
