<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# Declared targets

An app relmu has no format for needs no Go code: a target file in `$XDG_CONFIG_HOME/relmu/targets/` (or `--targets
DIR` on `build` and `convert`) names the files it renders, and its `name` then works as a format in host-config targets
and in `convert --to`. Each artifact’s `template` sits beside the target file; a `.mustache` suffix selects Mustache,
any other Go `text/template`. The `file` name is a template too, so one artifact can write a file per variant; `kind:
dark` or `light` limits it to those variants. `extends` inherits another target’s artifacts, and an artifact with the
same `file` replaces the inherited one. `gamut` (`srgb` by default, inherited through `extends`) names the widest gamut
the app shows, one of `srgb`, `display-p3`, `dci-p3`, `a98-rgb`, `rec2020`, `prophoto-rgb` and `acescg`. The schema
is `schema/target-v1.json`.

```yaml
# ~/.config/relmu/targets/fuzzel.yaml
version: 1
name: fuzzel
artifacts:
  - {file: fuzzel.ini, template: fuzzel.ini.tmpl}
```

```text
[colors]
background={{.colors.bg.hex_no_hash}}ff
text={{tag "fg" | hex_no_hash}}ff
selection={{tag "accent" | darken 0.2 | hex_no_hash}}ff
```

With `{name: fuzzel, palette: ember, variant: dark, format: fuzzel, output: ~/.config/fuzzel/ember.ini}` in the host
config, `relmu build ember.yaml` writes:

```text
[colors]
background=1b1b1fff
text=f7f3eaff
selection=bb5e30ff
```

Templates see `name`, `slug`, `description`, `author`, `variant`, `variant_slug`, `kind` and `colors`, every tag
the variant resolves with its parameterless filters: the vocabulary’s, and each framework variable or extra tag its
colours serve (`{{colors.bg.hex}}` in Mustache). Go templates also get `tag`, which picks any tag through its fallback
chain, and every colour filter: `hex`, `hex_no_hash`, `hex_upper`, `rgb`, `rgba
ALPHA`, `rgb_csv` (`26,22,15`), `rgb_float`, `oklch`, `ansi256`, `alpha P`, `lighten P`, `darken P`; `title` upper-cases each word of a string. A template never reads another file, and a variable that does not resolve fails the render in either engine. The name
`relmu` is reserved for `convert --to relmu`.
