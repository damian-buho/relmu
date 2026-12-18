<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>

SPDX-License-Identifier: MIT OR Apache-2.0
-->

# Collected palettes

Palettes gathered from outside sources, to try the app on real colour sets.
Unlike the palettes shipped inside the binary (`relmu example`), these are not
embedded: read one by path.

```sh
relmu build examples/web-01.yaml
relmu convert examples/web-01.yaml --to konsole --output dusk/
```

## Website colour schemes

`web-NN.yaml` holds one of 50 website colour schemes. The five hex values are
read from the published swatches beside each screenshot.

Each file keeps the five colours under the names `base` (darkest), `paper`
(lightest), `vivid` (most chromatic), `warm` and `cool`, then builds a dark and
a light variant from them. Only `bg`, `fg` and `accent` are declared: every
other tag comes from the vocabulary’s defaults, which derive `error`,
`warning` and `success` from the palette’s own colours by a stat
(`most-saturated`, `most-bright`, `warmest` …) and a `hue()` turn. A palette
that needs a different pick overrides that one tag.
