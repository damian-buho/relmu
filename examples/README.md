<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>

SPDX-License-Identifier: MIT OR Apache-2.0
-->

# Collected palettes

Palettes gathered from outside sources, to try the app on real colour sets.
Unlike the palettes shipped inside the binary (`relmu example`), these are not
embedded: read one by path.

```sh
relmu build examples/amber-drift.yaml
relmu convert examples/amber-drift.yaml --to konsole --output out/
```

## Example palettes

Each `*.yaml` holds one collected colour scheme, named for the palette rather
than its source. The five hex values are read from published swatches.

Every file keeps the five colours under the names `base` (darkest), `paper`
(lightest), `vivid` (most chromatic), `warm` and `cool`, then builds a dark and
a light variant from them. Only `bg`, `fg` and `accent` are declared: every
other tag comes from the vocabulary’s defaults, which derive `error`,
`warning` and `success` from the palette’s own colours by a stat
(`most-saturated`, `most-bright`, `warmest` …) and a `hue()` turn. A palette
that needs a different pick overrides that one tag.

`preview/index.html` links an HTML preview of every palette.
