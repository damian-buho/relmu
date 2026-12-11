<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# Host config

`$XDG_CONFIG_HOME/relmu/config.yaml` names palettes by path and the targets rendered from them; a missing file means
none. A target asking for `dark` takes the variant the palette entry marks as `dark`, else the first dark variant; a
target without `variant` renders the dark and the light variant into one file (OpenCode holds both), and `variant: all` renders every variant.

`relmu build` on a listed palette writes each of its targets after the report passes: the whole `output` file, or only
the lines between `markers` inside it. A target rendering several files (JetBrains without `variant`, one `.icls` per
variant) treats `output` as a directory and writes each file at its own name inside; `markers` need one file. Nothing is written while a tag or pair stays below its tier; `--dry-run` names
the files that would change.

`relmu apply` does the same for every palette the host config lists with targets, all at once: nothing is written
when any palette fails, when two targets write the same file (two different `markers` regions of one file are fine),
or when a file relmu did not write would be replaced. It then runs the `hooks` of each target whose file changed, in
config order, each with a `--hook-timeout` (30 s); a hook sees every tag of the target’s variant as
`RELMU_<TAG>_HEX` and `RELMU_<TAG>_R`, `_G`, `_B`, plus `RELMU_PALETTE`, `RELMU_VARIANT`, `RELMU_TARGET` and
`RELMU_OUTPUT`. A failing hook exits 8 after the other hooks ran; `--no-hooks` skips them. `relmu env <palette>`
prints the same variables for a shell (`--shell sh|fish`, `--format json`).

relmu replaces a whole `output` file only when it wrote that file itself, or when the file already holds the new
content: it records a SHA-256 of every file it writes in `$XDG_STATE_HOME/relmu/written.json`. Any other existing
file, such as a theme you edited by hand or one another tool made, is left alone: on a terminal relmu lists them and
asks once, `yes` replaces them all; otherwise it exits 7 and `-f`/`--force` replaces them. A file edited while relmu
runs is never replaced. `convert --output` follows the same rule; `markers` targets only rewrite their own region. Formats: `konsole`, `jetbrains` (`.icls`), `opencode`, `dircolors` (reverse video for
coloured backgrounds, refused below `text`), `preview` (HTML), `term-svg` (a terminal window as SVG), `wallpaper` (an SVG wallpaper), `base16` and `base24` (Tinted Theming scheme YAML),
`css`, `dtcg`, the terminals `alacritty`, `foot`, `ghostty`, `kitty`, `warp`, `wezterm` and `windows-terminal`,
and the editors `neovim`, `vim`, `helix`, `zed`, `sublime` and `vscode`, the swatches `gpl` and `aco`, and the desktop formats `kde`, `gtk3`, `gtk4`, `qt`, `hyprland` and `waybar`.

Terminals write the background, foreground, cursor, selection and the 16 ANSI colours; cursor text, selected text and
the dim colours of Alacritty and foot only when the palette serves `cursor-text`, `selected-text` or `faint-<ANSI tag>`.
`alacritty`, `wezterm` (`<slug>-<variant>.toml`), `kitty` (`.conf`) and `warp` (`.yaml`) write one file per variant;
`ghostty` too, named `<Name> <Variant>` as `theme = light:…,dark:…` takes it. `foot` writes `<slug>.ini` with
`[colors-dark]` and `[colors-light]` for `include=`; `windows-terminal` writes `<slug>.json`, a fragment holding every
variant under `schemes`.

Editors map every syntax role onto their own groups: `neovim` writes `<slug>-<variant>.lua` for `colors/` (the
classic groups, every Tree-sitter capture and `@lsp.type.*` group of the vocabulary, and the 16 terminal colours),
`vim` writes `<slug>-<variant>.vim` (GUI hex plus the nearest xterm-256 index for `cterm`), `helix` writes
`<slug>-<variant>.toml` for `themes/`, `zed` writes `<slug>.json`, one theme family holding every variant, `sublime`
writes `<slug>-<variant>.sublime-color-scheme`, and `vscode` writes `<slug>-<variant>-color-theme.json` with
`tokenColors` and `semanticTokenColors` (Cursor, Windsurf and VSCodium read the same file). Keywords are bold,
comments and constants italic.

Swatches write `<slug>-<variant>.gpl` (GIMP and Inkscape) and `<slug>-<variant>.aco` (Adobe), one swatch per tag
named after it, sRGB at 8 bits (ACO scales them to 16, ×257); `build` maps an out-of-gamut colour into sRGB first
and reports it, `convert` clamps each channel.

Desktop formats write one file per variant: `kde` writes `<slug>-<variant>.colors` for
`~/.local/share/color-schemes/` (every `Colors:` group, `[WM]`; text on `fg`, inactive text `fg-muted`, links `link`,
negative, neutral and positive `error`, `warning`, `success`, selections `bg-selection`); `gtk3` writes the libadwaita
and adw-gtk3 named colours (`@define-color window_bg_color …`) for `~/.config/gtk-3.0/gtk.css`; `gtk4` writes the same
names plus libadwaita’s CSS variables (`--window-bg-color`) for `~/.config/gtk-4.0/gtk.css`; `qt` writes a qt5ct and
qt6ct colour scheme (the 21 QPalette roles, active, inactive and disabled) for `~/.config/qt6ct/colors/`; `hyprland`
writes variables (`$bg`, `$accent`, `$bg_panel`, every hue) to `source` from `hyprland.conf`; `waybar` writes
`@define-color` for every tag (`@bg-panel`) to `@import` from `style.css`. They are declared targets built into relmu
(`relmu convert --to kde`), so a user target named like one is refused.

`term-svg` writes `<slug>-<variant>.svg`: a terminal window replaying recorded `ls`, `git status`, `git diff`,
`git log --graph` and the 16-colour grid in the palette’s colours, with SGR dim from `faint-<ANSI tag>` when served.
The option `scenes` picks some of `ls`, `git-status`, `git-diff`, `git-log` and `colors`
(`--option scenes=git-diff,git-log`). [docs/images/deus-dark.svg](images/deus-dark.svg) is one.

`wallpaper` writes `<slug>-<variant>-wallpaper.svg`, the same picture for the same palette. Style `ridges` (default)
layers six hills of the palette’s hues under an `accent` sun on a `bg` sky; `bands` shows every hue, normal above and
bright below. Options `style`, `width` and `height` (pixels, 1…16384, default 3840×2160):
`relmu convert ember-dark.colorscheme --to wallpaper --option style=bands --option width=2560 --option height=1440`,
or `options:` on a host-config target.

`css` writes `<slug>.css` with every tag as `--<prefix>-<tag>`: the first variant on `:root`, the first of the other
kind under `@media (prefers-color-scheme: …)`, every variant under `[data-theme="<variant>"]` (a page toggle beats the
OS), each block with its `color-scheme`, values in `oklch()` and an sRGB hex fallback inside
`@supports not (color: oklch(0% 0 0))`. Option `prefix` (default: the palette slug; empty for `--<tag>`). `dtcg`
writes `<slug>-<variant>.tokens.json` per variant (`colorSpace: oklch` with a `hex` fallback) and, for several
variants, `<slug>.resolver.json` whose `theme` modifier switches them.

Every target shows a gamut: `css` and `dtcg` Display P3, every other format sRGB. `build` resolves the palette once per
gamut its targets show, and maps a colour outside it into it (CSS Color 4 gamut mapping) before the contrast gate, so
the gate judges the colour the app shows; the report lists each move with its OKLab ΔE under “Mapped into”. The
report starts with the sRGB theme; each wider gamut a target shows follows as its own report (`wider` in `--format json`), and
a tag below its tier there fails the build too.

```yaml
version: 1
palettes:
  ember: {path: ~/palettes/ember.yaml, dark: dark}
targets:
  - {name: konsole, palette: ember, variant: dark, format: konsole, output: ~/.local/share/konsole/Ember.colorscheme}
  - {name: opencode, palette: ember, format: opencode, output: ~/.config/opencode/themes/ember.json}
  - {name: ls, palette: ember, variant: dark, format: dircolors, output: ~/.dircolors}
  - {name: kitty, palette: ember, variant: dark, format: kitty, output: ~/.config/kitty/current-theme.conf, hooks: [[pkill, -USR1, -x, kitty]]}
  - {name: web, palette: ember, format: css, output: ~/src/site/ember.css, options: {prefix: ui}}
rings:
  daynight: [ember/dark, ember/light]
```
