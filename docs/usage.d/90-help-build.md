<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu build

```console
$ relmu build --help
Resolve every tag of a palette, hold each to its contrast tier and report.

For each variant, build works out the colour of every tag (bg, fg, accent, red …): the colour that serves it, else its fallback, else one generated from the tone. It then checks that every text tag stays readable on each background it sits on, adjusting lightness where it falls short.

Prints a summary with every tag and text on background below its tier, the full report with --all, or --format json, yaml or markdown. Exits 4 when a tiered tag or a palette’s text on background stays below its tier. Rule packs in the rules directory replace the embedded ones of the same name. Use - to read the palette from stdin, example:<name> for an example palette.

When the host config ($XDG_CONFIG_HOME/relmu/config.yaml) lists the palette file, build then writes every target of it, a whole file or the region between its markers; nothing is written while anything stays below its tier.

Words used here:
  tag                 A role a colour plays: bg (background), fg (text), accent, error, comment, red … Apps ask for tags, never for fixed colours, so one palette themes every app.
  variant             One complete theme inside a palette, named freely: dark, light, high-contrast … Its kind says whether it is dark or light.
  serves              In a palette, the tags a colour fills beyond the one it is listed under: accent: {value: amber, serves: [yellow]} makes amber the yellow too.
  fallback            Where a tag no colour serves borrows its colour: info falls back to blue, then cyan, then accent.
  tone                Two palette colours, normal and bright, whose lightness and chroma every generated hue copies.
  tier                The least contrast a tag must keep on every background it sits on, as a WCAG ratio and an APCA score.
  adjustment          A change build makes to a colour so text stays readable: lighter or darker until it reaches its tier, or a little more colourful so two hues stay apart.
  text on background  A text tag and the background it sits on, which must reach a tier together, such as fg on bg-selection: selected text stays readable.
  rule pack           A file of rules (in CEL, a small expression language) holding the tiers, floors and gates.
  host config         $XDG_CONFIG_HOME/relmu/config.yaml: which palette goes to which app file on this machine.
  target              An app file relmu writes from a palette, such as a Konsole colour scheme or a VS Code theme.
  vocabulary          Every tag relmu knows, with its fallbacks, tier and the names editors use for it.
relmu glossary <word> says more.

Examples:
  # is every text of this palette readable?
  relmu build ember.yaml
  # try an example palette, no file needed
  relmu build example:beacon
  # one variant only, dark or light
  relmu build ember.yaml --variant dark
  # the full report: every tag, text on background and adjustment
  relmu build ember.yaml --all
  # say which app files would change, write nothing
  relmu build ember.yaml --dry-run
  # replace app files relmu did not write, without asking
  relmu build ember.yaml --force
  # the report as JSON, for scripts
  relmu build ember.yaml --format json
  # read the palette from a pipe
  relmu build - < ember.yaml
  # with your own rule packs, targets and vocabulary
  relmu build ember.yaml --rules rules/ --targets targets/ --vocabulary vocabulary.yaml

Usage:
  relmu build <palette.yaml> [flags]

Flags:
  -a, --all                print the full report: every tag, text on background, look-alike colour and adjustment
  -n, --dry-run            render the targets and say which files would change, without writing
      --variant variant    the variant to build: a name, dark or light (default every variant)
  -f, --force              replace target files relmu did not write, without asking
  -h, --help               show this help
      --rules directory    rule pack directory (default $XDG_CONFIG_HOME/relmu/rules)
      --targets directory  declared target directory (default $XDG_CONFIG_HOME/relmu/targets)
      --vocabulary file    vocabulary file instead of the embedded one

Global flags:
  …

Documentation:
  https://github.com/damian-buho/relmu/blob/main/docs/USAGE.md#relmu-build

Report a bug:
  https://github.com/damian-buho/relmu/issues
```
