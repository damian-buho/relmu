<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu pack

```console
$ relmu pack --help
List and check the packs relmu finds.

A pack is a directory of add-ons that relmu finds by itself, like a plugin: app formats, rules, colour names and palettes someone shares.

A pack is a directory with a pack.yaml; its targets and rules subdirectories join build and convert, its names subdirectory adds named sets (*.tsv) to relmu name, and a palette in its palettes subdirectory builds as pack:<pack>/<palette>. Packs are searched in $XDG_CONFIG_HOME/relmu/packs, $XDG_DATA_HOME/relmu/packs and .relmu/packs of the nearest directory up holding .relmu; a name found twice is an error. RELMU_NO_PACKS=1 turns packs off.

Words used here:
  pack       A directory of add-ons relmu finds by itself: extra app formats (targets), rule packs, named sets and palettes.
  target     An app file relmu writes from a palette, such as a Konsole colour scheme or a VS Code theme.
  rule pack  A file of rules (in CEL, a small expression language) holding the tiers, floors and gates.
  named set  A list of colour names with their colours (CSS, X11, xkcd, ISCC–NBS, Tailwind …).
  palette    A relmu YAML file: named colours, and per variant which colour serves which tag.
relmu glossary <word> says more.

Examples:
  # which packs relmu finds, and where
  relmu pack list
  # load everything they hold, failing on the first broken file
  relmu pack check

Usage:
  relmu pack <command> [flags]

Commands:
  check  Load every target, rule pack and palette of every pack, failing on the first broken one
  list   List the packs relmu finds and where each comes from

Flags:
  …

Global flags:
  …

Documentation:
  https://github.com/damian-buho/relmu/blob/main/docs/USAGE.md#relmu-pack

Report a bug:
  https://github.com/damian-buho/relmu/issues

Run relmu pack <command> --help for a command’s flags.
```
