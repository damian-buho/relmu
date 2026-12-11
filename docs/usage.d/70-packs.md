<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# Packs

```text
relmu pack list
relmu pack check
```

A pack bundles targets, their templates, rule packs, named sets and palettes in one directory, so they are shared and
versioned together. relmu finds every directory holding a `pack.yaml` in `$XDG_CONFIG_HOME/relmu/packs/`,
`$XDG_DATA_HOME/relmu/packs/` and `.relmu/packs/` of the project, the nearest of the current directory and its parents
holding `.relmu/`; a pack name found in two places is an error naming both. Content sits in fixed subdirectories:

- `targets/` (declared targets and their templates) and `rules/` (rule packs) join `build` and `convert` beside
  `--targets` and `--rules`. Targets of every directory form one set, so `extends` reaches a target of your own or of
  another pack; a target or rule pack name declared twice is an error naming both files.
- `palettes/<name>.yaml` builds as `relmu build pack:<pack>/<name>`, and `pack:<pack>/<name>` works as a host-config
  palette `path`.
- `names/<id>.tsv` adds a named set to `relmu name` (format under `relmu name`).

`RELMU_NO_PACKS=1` turns packs off. The schema is `schema/pack-v1.json`.

```yaml
# ~/.local/share/relmu/packs/kitty-extras/pack.yaml
schema: 1
name: kitty-extras
version: 1.0.0
licence: MIT
homepage: https://example.org/kitty-extras
```

### `relmu pack list`

Lists each pack with its version, licence, contents and directory; `--quiet` prints only the names, `--format json` all of it.
With no pack it names the directories it searched.

```console
$ relmu pack list
kitty-extras 1.0.0 (MIT)  targets 1, rules 0, names 0, palettes 1
  /home/me/.local/share/relmu/packs/kitty-extras
```

### `relmu pack check`

Loads every target, rule pack and palette of every pack, exits 6 on the first broken one, then lists the packs like
`relmu pack list`. Run it after editing a pack, before `relmu build` uses it.
