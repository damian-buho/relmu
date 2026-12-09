<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>

SPDX-License-Identifier: MIT OR Apache-2.0
-->

# damian-buho/relmu

Go colour library and CLI. No container image: the `projectfile/core` library shape plus the Go binary trait.

## Key facts

- Module `kiota.ch/damian-buho/relmu` (v0, `v`-prefixed tags), CLI in `cmd/relmu`, cobra for flags
- Licence `MIT OR Apache-2.0` everywhere; no GPL, AGPL or otherwise restricted dependency or copied code
- Pure packages `color`, `gamut`, `contrast`, `scale` import only the standard library and log nothing
- `color.Color` stores OKLCH; OKLab → sRGB uses Ottosson’s published matrices and sRGB → OKLab their exact float64
  inverse, so a round trip holds to 1e-12 and halves round up (`byte255`)
- APCA is clean-room from the published formula; `apca-w3` (W3-only licence) is a black-box reference for
  test values, never a source to copy
- Goldens name their source: palette-lab `13f5252` for the colour model, contrast and clip; colorjs.io 0.6.1 for
  `Mix` and `MapCSS` (its matrices differ by ~1e-9, hence looser tolerances); apca-w3 0.1.9 for APCA
- CLI messages: English msgids in `internal/i18n/locale/relmu.pot`, rewritten by
  `go test ./cmd/relmu -run TestCatalog_PotMatchesSource -update`; `es.po` and `uk.po` must stay complete
  (`TestCatalog_EveryLanguageComplete`)
- Exit codes 0 ok, 1 internal, 2 usage, 3 unreadable colour, 4 below tier or unreachable ratio, 5 network
- Docs examples in `docs/how-to/cli.md` are real output; rerun them when output changes
