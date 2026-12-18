<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# relmu use

```console
$ relmu use --help
Theme your apps with a palette and switch them to it.

use writes every variant of the palette as each app’s theme files, in the place the app reads them, and adds the palette and those targets to the host config, so a later relmu build rewrites them. Every target the host config already lists for the palette is rewritten too, keeping all its apps on the same theme; --for picks the apps added and switched. An example or pack palette is first copied to $XDG_CONFIG_HOME/relmu/palettes/ for you to edit; your own file stays where it is.

Then it switches each app to the first variant, or to --variant; apps that follow the system’s light or dark setting get both. Switching edits the app’s own config, so use asks once on a terminal; --yes switches without asking, --dry-run shows every change and makes none. Without --for, use offers the apps it finds on this machine, in table order (terminals, editors, graphics, shells), marking the ones with no config directory yet.

Words used here:
  palette      A relmu YAML file: named colours, and per variant which colour serves which tag.
  variant      One complete theme inside a palette, named freely: dark, light, high-contrast … Its kind says whether it is dark or light.
  pack         A directory of add-ons relmu finds by itself: extra app formats (targets), rule packs, named sets and palettes.
  host config  $XDG_CONFIG_HOME/relmu/config.yaml: which palette goes to which app file on this machine.
  target       An app file relmu writes from a palette, such as a Konsole colour scheme or a VS Code theme.
  rule pack    A file of rules (in CEL, a small expression language) holding the tiers, floors and gates.
  vocabulary   Every tag relmu knows, with its fallbacks, tier and the names editors use for it.
relmu glossary <word> says more.

Examples:
  # theme kitty and Zed with your palette
  relmu use ember.yaml --for kitty,zed --yes
  # theme every app found here
  relmu use example:dusk --for all --yes
  # start from an example: copied to edit, then used
  relmu use example:dusk --for ghostty --yes
  # switch to the light variant
  relmu use ember.yaml --for kitty --variant light --yes
  # show what would change, change nothing
  relmu use ember.yaml --for kitty,zed --dry-run
  # replace theme files relmu did not write
  relmu use ember.yaml --for kitty --yes --force
  # with your own rule packs, targets and vocabulary
  relmu use ember.yaml --for kitty --yes --rules rules/ --targets targets/ --vocabulary vocabulary.yaml

Usage:
  relmu use <palette> [flags]

Flags:
  -n, --dry-run            say what would be written and switched, change nothing
      --for apps           the apps to add and switch, comma-separated, or all for every app found here (default: ask among the apps found)
  -f, --force              replace theme files relmu did not write, without asking
  -h, --help               show this help
      --rules directory    rule pack directory (default $XDG_CONFIG_HOME/relmu/rules)
      --targets directory  declared target directory (default $XDG_CONFIG_HOME/relmu/targets)
      --variant variant    the variant apps switch to (default: the first)
      --vocabulary file    vocabulary file instead of the embedded one
  -y, --yes                switch the apps without asking

Global flags:
  …

Documentation:
  https://github.com/damian-buho/relmu/blob/main/docs/USAGE.md#relmu-use

Report a bug:
  https://github.com/damian-buho/relmu/issues
```
