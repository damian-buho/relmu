<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# Colours relmu reads

relmu converts, mixes, scales and checks the contrast of colours, on the command line and as Go packages. It runs on
Linux (amd64, arm64, riscv64); every help block below is captured from the release it ships with. A word you do not know is in the [glossary](how-to/glossary.md), and
`relmu glossary <word>` prints the same entry.

Every command takes any CSS colour: hex (`#eab308`, `#f00`, `#eab30880`), a CSS name (`gold`, `rebeccapurple`,
`transparent`), `rgb()`, `hsl()`, `hwb()`, `lab()`, `lch()`, `oklch()`, `oklab()`, `device-cmyk()` or `color()` in
`srgb`, `srgb-linear`, `display-p3`, `a98-rgb`, `prophoto-rgb`, `rec2020`, `xyz`, `xyz-d65` or `xyz-d50`, with or
without `/ alpha`. Every other notation `relmu color` prints reads back too (`hsv(…)`, `hct(…)`, `ycbcr-709(…)`, …). Quote a colour that holds `#`,
spaces or parentheses so the shell passes it whole: `relmu color 'oklch(70% 0.3 150)'`.

relmu writes a colour as `oklch(L% C H)`, rounded to two decimals for L and H and four for C.
