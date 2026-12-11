<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu

```console
$ relmu --help
Convert, mix, scale and check the contrast of colours.

Keep your colours in one palette file that says what each colour is for (background, text, accent, error …); build checks every text stays readable on its background and writes the theme of each app from it.

New here? relmu example lists palettes to try, relmu glossary explains every colour word.

Examples:
  # see one colour in every notation
  relmu color '#eab308'
  # is this text readable on this background?
  relmu contrast '#7a5c21' '#fcf9f0' --tier text
  # check an example palette
  relmu build example:dusk
  # write an example palette as VS Code themes
  relmu convert example:dusk --to vscode --output dusk/

Usage:
  relmu <command> [flags]

Colour commands:
  color     Show a colour in every colour model, its gamut and its contrast on black and white
  contrast  Measure WCAG 2 and APCA contrast of a colour on a background
  gradient  Print evenly spaced stops between two colours
  mix       Mix two colours like CSS color-mix()
  name      Name a colour: hue name, wheel step, nearest entry of each named set and of a palette
  scale     Build a 100…900 lightness ramp, or steps reaching contrast ratios on a background
  spectrum  Print the visible spectrum: each wavelength’s colour, frequency and photon energy

Palette commands:
  build     Resolve every tag of a palette, hold each to its contrast tier and report
  convert   Convert an app’s theme to another format, colour for colour
  example   List the example palettes relmu ships, or print one to start your own from
  fix       Make an app’s theme meet every contrast tier, in its own format
  fmt       Rewrite every colour of a palette as canonical oklch()
  generate  Make a dark and light palette from a seed colour, a set of colours or an image
  inspect   Describe every colour of a palette and sum up each variant
  pack      List and check the packs relmu finds
  recolor   Recolour an image to a palette, or write the mapping as a Hald CLUT
  use       Theme your apps with a palette and switch them to it

Tool commands:
  check-updates  Compare this version with the latest release (one HTTPS request to kiota.ch)
  completion     Print the tab-completion script for bash or zsh
  glossary       Explain the colour and relmu words the help and reports use
  help           Show the help of relmu or of one command, or explain a word
  notices        Print the licences and notices of the code and data relmu ships

Flags:
      --format human|json|yaml|markdown|tsv  output format: human for a terminal, json or yaml for scripts, markdown for documents, tsv for one tab-separated record per line (default human)
  -q, --quiet                                print only the essential result
      --color auto|always|never              when to colour the output (default auto)
  -h, --help                                 show this help
      --no-input                             never prompt; fail instead when an argument is missing
  -v, --verbose                              log each decision and every file read to stderr
  -V, --version                              print the version and exit

Documentation:
  https://github.com/damian-buho/relmu/blob/main/docs/USAGE.md

Report a bug:
  https://github.com/damian-buho/relmu/issues

Run relmu <command> --help for a command’s flags.
```
