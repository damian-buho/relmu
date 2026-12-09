# Deus palette report

## dark

| tag | colour | source | WCAG | APCA Lc | tier | ok |
|---|---|---|---|---|---|---|
| accent | `#daab57` | amber = amber | 9.20 | 61 | text | yes |
| accent-strong | `#d9cca4` | gold = gold | 12.12 | 75 | text | yes |
| ansi-black | `#241d10` | bg-element = mix(black, brown, 45) | 1.16 | 0 |  |  |
| ansi-bright-black | `#b29258` | bronze = bronze | 6.57 | 45 |  |  |
| ansi-bright-white | `#eee9d9` | pale = mix(gold, white, 60) | 16.01 | 93 |  |  |
| ansi-white | `#e4cda2` | fg = mix(amber, white, 50) | 12.55 | 78 |  |  |
| bg | `#0d0d0d` | bg = black | 1.00 | 0 |  |  |
| bg-element | `#241d10` | bg-element = mix(black, brown, 45) | 1.16 | 0 |  |  |
| bg-line | `#16130e` | bg-line = mix(black, brown, 18) | 1.05 | 0 |  |  |
| bg-panel | `#1a160f` | bg-panel = mix(black, brown, 25) | 1.08 | 0 |  |  |
| bg-selection | `#3e3116` | bg-selection = mix(black, bronze, 45) | 1.53 | 0 |  |  |
| blue | `#77b7f9` | generated: amber L/C at 250° | 9.18 | 61 | text | yes |
| border | `#403014` | brown = brown | 1.53 | 0 |  |  |
| border-active | `#b29258` | bronze = bronze | 6.57 | 45 | dim | yes |
| bright-blue | `#aeccec` | generated: gold L/C at 250° | 11.69 | 73 | text | yes |
| bright-cyan | `#9ed4d7` | generated: gold L/C at 200° | 11.88 | 74 | text | yes |
| bright-green | `#b0d3b6` | generated: gold L/C at 150° | 11.88 | 74 | text | yes |
| bright-magenta | `#debcda` | generated: gold L/C at 330° | 11.39 | 72 | text | yes |
| bright-red | `#eabbb5` | generated: gold L/C at 27° | 11.41 | 72 | text | yes |
| bright-yellow | `#d9cca4` | gold = gold | 12.12 | 75 | text | yes |
| builtin | `#eabbb5` | via bright-red | 11.41 | 72 | text | yes |
| comment | `#cfae74` | via fg-faint | 9.24 | 61 | text | yes |
| constant | `#debcda` | via bright-magenta | 11.39 | 72 | text | yes |
| cursor | `#d9cca4` | via accent-strong | 12.12 | 75 | dim | yes |
| cyan | `#36c4cb` | generated: amber L/C at 200° | 9.14 | 61 | text | yes |
| decorator | `#9ed4d7` | via bright-cyan | 11.88 | 74 | text | yes |
| diff-added | `#77c488` | via green | 9.31 | 61 |  |  |
| diff-added-bg | `#161d18` | mix(bg, diff-added, 9) | 1.14 | 0 |  |  |
| diff-added-gutter | `#26392b` | mix(bg, diff-added, 24) | 1.58 | 0 |  |  |
| diff-removed | `#fa9b90` | via red | 9.36 | 62 |  |  |
| diff-removed-bg | `#221a19` | mix(bg, diff-removed, 9) | 1.14 | 0 |  |  |
| diff-removed-gutter | `#462f2c` | mix(bg, diff-removed, 24) | 1.58 | 0 |  |  |
| error | `#ff9488` | error = error | 9.14 | 61 | text | yes |
| escape | `#d9cca4` | via bright-yellow | 12.12 | 75 | text | yes |
| fg | `#e4cda2` | fg = mix(amber, white, 50) | 12.55 | 78 | body | yes |
| fg-faint | `#b29258` | bronze = bronze | 6.57 | 45 | dim | yes |
| fg-heading | `#d9cca4` | gold = gold | 12.12 | 75 | body | yes |
| fg-muted | `#daab57` | amber = amber | 9.20 | 61 | text | yes |
| field | `#77b7f9` | via blue | 9.18 | 61 | text | yes |
| function | `#d9cca4` | via accent-strong | 12.12 | 75 | text | yes |
| green | `#76c387` | generated: amber L/C at 150° | 9.23 | 61 | text | yes |
| info | `#77b7f9` | via blue | 9.18 | 61 | text | yes |
| keyword | `#daab57` | via accent | 9.20 | 61 | text | yes |
| link | `#77b7f9` | via blue | 9.18 | 61 | text | yes |
| magenta | `#e19bda` | generated: amber L/C at 330° | 9.16 | 61 | text | yes |
| number | `#e19bda` | via magenta | 9.16 | 61 | text | yes |
| operator | `#daab57` | via fg-muted | 9.20 | 61 | text | yes |
| parameter | `#aeccec` | via bright-blue | 11.69 | 73 | text | yes |
| punctuation | `#daab57` | via fg-muted | 9.20 | 61 | text | yes |
| red | `#f8998e` | generated: amber L/C at 27° | 9.19 | 61 | text | yes |
| search-bg | `#4a3c23` | mix(bg, accent, 30) | 1.83 | 8 |  |  |
| string | `#76c387` | via green | 9.23 | 61 | text | yes |
| success | `#2ccb63` | success = success | 9.07 | 60 | text | yes |
| type | `#36c4cb` | via cyan | 9.14 | 61 | text | yes |
| variable | `#e4cda2` | via fg | 12.55 | 78 | body | yes |
| warning | `#eab308` | warning = warning | 10.13 | 66 | text | yes |
| yellow | `#daab57` | amber = amber | 9.20 | 61 | text | yes |

Pairs:

- red on ansi-black: WCAG 7.91, APCA 59 (legible: yes)
- yellow on ansi-black: WCAG 7.92, APCA 59 (legible: yes)
- green on ansi-black: WCAG 7.94, APCA 59 (legible: yes)
- cyan on ansi-black: WCAG 7.87, APCA 59 (legible: yes)
- blue on ansi-black: WCAG 7.90, APCA 59 (legible: yes)
- magenta on ansi-black: WCAG 7.88, APCA 59 (legible: yes)
- bright-red on ansi-black: WCAG 9.81, APCA 70 (legible: yes)
- bright-yellow on ansi-black: WCAG 10.42, APCA 74 (legible: yes)
- bright-green on ansi-black: WCAG 10.23, APCA 73 (legible: yes)
- bright-cyan on ansi-black: WCAG 10.22, APCA 73 (legible: yes)
- bright-blue on ansi-black: WCAG 10.06, APCA 72 (legible: yes)
- bright-magenta on ansi-black: WCAG 9.80, APCA 70 (legible: yes)
- fg on bg-selection: WCAG 8.22, APCA 72 (text: yes)
- fg on bg-line: WCAG 11.93, APCA 77 (body: yes)
- fg on bg-panel: WCAG 11.66, APCA 77 (body: yes)
- comment on bg-line: WCAG 8.79, APCA 60 (text: yes)
- diff-added on diff-added-bg: WCAG 8.19, APCA 60 (text: yes)
- diff-removed on diff-removed-bg: WCAG 8.24, APCA 60 (text: yes)

Closest distinct hues (OKLab ΔE, 0.02 is barely visible):

- bright-green / bright-cyan: 0.047
- bright-cyan / bright-blue: 0.047
- bright-red / bright-magenta: 0.053
- bright-yellow / bright-green: 0.055

Lightness nudges:

- gold: L 83.3% → 84.5% for body
- amber: L 71.6% → 76.8% for text
- bronze: L 49.4% → 67.5% for dim
- error: L 57.7% → 77.8% for text
- success: L 72.3% → 74.0% for text
- red: L 71.6% → 77.8% for text
- green: L 71.6% → 75.2% for text
- cyan: L 71.6% → 75.0% for text
- blue: L 71.6% → 76.2% for text
- magenta: L 71.6% → 77.8% for text
- diff-added: L 75.2% → 75.5% for text
- diff-removed: L 77.8% → 78.2% for text
- comment: L 67.5% → 76.8% for text

## light

| tag | colour | source | WCAG | APCA Lc | tier | ok |
|---|---|---|---|---|---|---|
| accent | `#7a5c21` | bronze = bronze | 5.87 | 77 | text | yes |
| accent-strong | `#231d11` | heading = mix(black, bronze, 20) | 15.84 | 100 | text | yes |
| ansi-black | `#0d0d0d` | ink = black | 18.36 | 102 |  |  |
| ansi-bright-black | `#9b8558` | faint = mix(bronze, white, 25) | 3.37 | 59 |  |  |
| ansi-bright-white | `#faf8f4` | bg = mix(gold, white, 88) | 1.00 | 0 |  |  |
| ansi-white | `#f0ecde` | bg-element = mix(gold, white, 65) | 1.12 | 0 |  |  |
| bg | `#faf8f4` | bg = mix(gold, white, 88) | 1.00 | 0 |  |  |
| bg-element | `#f0ecde` | bg-element = mix(gold, white, 65) | 1.12 | 0 |  |  |
| bg-line | `#f7f5ee` | bg-line = mix(gold, white, 82) | 1.03 | 0 |  |  |
| bg-panel | `#f6f3ea` | bg-panel = mix(gold, white, 78) | 1.05 | 0 |  |  |
| bg-selection | `#e7d2ac` | bg-selection = mix(amber, white, 55) | 1.40 | 19 |  |  |
| blue | `#4874a0` | generated: bronze L/C at 250° | 4.66 | 70 | text | yes |
| border | `#e7d2ac` | border = mix(amber, white, 55) | 1.40 | 19 |  |  |
| border-active | `#7a5c21` | border-active = bronze | 5.87 | 77 | dim | yes |
| bright-blue | `#3474b1` | generated: amber L/C at 250° | 4.67 | 70 | text | yes |
| bright-cyan | `#007d82` | generated: amber L/C at 200° | 4.68 | 70 | text | yes |
| bright-green | `#317f47` | generated: amber L/C at 150° | 4.68 | 70 | text | yes |
| bright-magenta | `#9a5a95` | generated: amber L/C at 330° | 4.67 | 70 | text | yes |
| bright-red | `#ae574e` | generated: amber L/C at 27° | 4.65 | 70 | text | yes |
| bright-yellow | `#946900` | amber = amber | 4.65 | 70 | text | yes |
| builtin | `#ae574e` | via bright-red | 4.65 | 70 | text | yes |
| comment | `#836e42` | via fg-faint | 4.65 | 70 | text | yes |
| constant | `#9a5a95` | via bright-magenta | 4.67 | 70 | text | yes |
| cursor | `#231d11` | via accent-strong | 15.84 | 100 | dim | yes |
| cyan | `#1c7c81` | generated: bronze L/C at 200° | 4.65 | 70 | text | yes |
| decorator | `#007d82` | via bright-cyan | 4.68 | 70 | text | yes |
| diff-added | `#42764e` | via green | 5.05 | 73 |  |  |
| diff-added-bg | `#eaede5` | mix(bg, diff-added, 9) | 1.12 | 0 |  |  |
| diff-added-gutter | `#ced9cc` | mix(bg, diff-added, 24) | 1.38 | 18 |  |  |
| diff-removed | `#995a53` | via red | 5.03 | 72 |  |  |
| diff-removed-bg | `#f2ebe6` | mix(bg, diff-removed, 9) | 1.12 | 0 |  |  |
| diff-removed-gutter | `#e3d2cd` | mix(bg, diff-removed, 24) | 1.38 | 18 |  |  |
| error | `#da2424` | error = error | 4.65 | 68 | text | yes |
| escape | `#946900` | via bright-yellow | 4.65 | 70 | text | yes |
| fg | `#584624` | fg = mix(black, amber, 40) | 8.58 | 87 | body | yes |
| fg-faint | `#9b8558` | faint = mix(bronze, white, 25) | 3.37 | 59 | dim | yes |
| fg-heading | `#231d11` | heading = mix(black, bronze, 20) | 15.84 | 100 | body | yes |
| fg-muted | `#7a5c21` | bronze = bronze | 5.87 | 77 | text | yes |
| field | `#4874a0` | via blue | 4.66 | 70 | text | yes |
| function | `#231d11` | via accent-strong | 15.84 | 100 | text | yes |
| green | `#487c53` | generated: bronze L/C at 150° | 4.64 | 70 | text | yes |
| info | `#4874a0` | via blue | 4.66 | 70 | text | yes |
| keyword | `#7a5c21` | via accent | 5.87 | 77 | text | yes |
| link | `#4874a0` | via blue | 4.66 | 70 | text | yes |
| magenta | `#90618b` | generated: bronze L/C at 330° | 4.64 | 70 | text | yes |
| number | `#90618b` | via magenta | 4.64 | 70 | text | yes |
| operator | `#7a5c21` | via fg-muted | 5.87 | 77 | text | yes |
| parameter | `#3474b1` | via bright-blue | 4.67 | 70 | text | yes |
| punctuation | `#7a5c21` | via fg-muted | 5.87 | 77 | text | yes |
| red | `#9f5f58` | generated: bronze L/C at 27° | 4.67 | 70 | text | yes |
| search-bg | `#d4c9b4` | mix(bg, accent, 30) | 1.54 | 24 |  |  |
| string | `#487c53` | via green | 4.64 | 70 | text | yes |
| success | `#008238` | success = success | 4.67 | 70 | text | yes |
| type | `#1c7c81` | via cyan | 4.65 | 70 | text | yes |
| variable | `#584624` | via fg | 8.58 | 87 | body | yes |
| warning | `#8e6b00` | warning = warning | 4.67 | 70 | text | yes |
| yellow | `#8a6b32` | bronze = bronze | 4.67 | 70 | text | yes |

Pairs:

- red on ansi-black: WCAG 3.93, APCA 27 (legible: short, best effort)
- yellow on ansi-black: WCAG 3.93, APCA 27 (legible: short, best effort)
- green on ansi-black: WCAG 3.95, APCA 27 (legible: short, best effort)
- cyan on ansi-black: WCAG 3.95, APCA 28 (legible: short, best effort)
- blue on ansi-black: WCAG 3.94, APCA 27 (legible: short, best effort)
- magenta on ansi-black: WCAG 3.96, APCA 28 (legible: short, best effort)
- bright-red on ansi-black: WCAG 3.95, APCA 28 (legible: short, best effort)
- bright-yellow on ansi-black: WCAG 3.95, APCA 28 (legible: short, best effort)
- bright-green on ansi-black: WCAG 3.92, APCA 27 (legible: short, best effort)
- bright-cyan on ansi-black: WCAG 3.92, APCA 28 (legible: short, best effort)
- bright-blue on ansi-black: WCAG 3.94, APCA 28 (legible: short, best effort)
- bright-magenta on ansi-black: WCAG 3.93, APCA 27 (legible: short, best effort)
- fg on bg-selection: WCAG 6.14, APCA 66 (text: yes)
- fg on bg-line: WCAG 8.33, APCA 85 (body: yes)
- fg on bg-panel: WCAG 8.17, APCA 84 (body: yes)
- comment on bg-line: WCAG 4.52, APCA 68 (text: yes)
- diff-added on diff-added-bg: WCAG 4.52, APCA 65 (text: yes)
- diff-removed on diff-removed-bg: WCAG 4.50, APCA 65 (text: yes)

Closest distinct hues (OKLab ΔE, 0.02 is barely visible):

- green / cyan: 0.071
- cyan / blue: 0.072
- green / bright-cyan: 0.075
- blue / bright-cyan: 0.075

Lightness nudges:

- amber: L 71.6% → 55.0% for text
- error: L 57.7% → 57.2% for text
- warning: L 79.5% → 54.8% for text
- success: L 72.3% → 53.0% for text
- bright-red: L 71.6% → 56.0% for text
- bright-green: L 71.6% → 53.2% for text
- bright-cyan: L 71.6% → 53.5% for text
- bright-blue: L 71.6% → 54.5% for text
- bright-magenta: L 71.6% → 56.0% for text
- bright-blue: L 54.5% → 54.5% for legible, text (soft rules short, closest kept)
- bright-cyan: L 53.5% → 53.5% for legible, text (soft rules short, closest kept)
- yellow: L 49.4% → 54.8% for legible, text (soft rules short, closest kept)
- bright-magenta: L 56.0% → 56.0% for legible, text (soft rules short, closest kept)
- bright-yellow: L 55.0% → 55.0% for legible, text (soft rules short, closest kept)
- bright-red: L 56.0% → 56.0% for legible, text (soft rules short, closest kept)
- red: L 49.4% → 55.5% for legible, text (soft rules short, closest kept)
- green: L 49.4% → 53.8% for legible, text (soft rules short, closest kept)
- blue: L 49.4% → 54.5% for legible, text (soft rules short, closest kept)
- bright-green: L 53.2% → 53.2% for legible, text (soft rules short, closest kept)
- cyan: L 49.4% → 53.8% for legible, text (soft rules short, closest kept)
- diff-added: L 53.8% → 51.7% for text
- diff-removed: L 55.5% → 53.8% for text
- magenta: L 49.4% → 55.8% for legible, text (soft rules short, closest kept)
- comment: L 62.6% → 54.8% for text
