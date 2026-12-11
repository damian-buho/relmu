// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package terminal

import "kiota.ch/damian-buho/relmu/app/format"

// apps are the terminals each format themes, by format name.
var apps = map[string][]format.App{
	"alacritty": {{Title: "Alacritty", Kind: format.KindTerminal, Config: "$XDG_CONFIG_HOME/alacritty", Themes: "$XDG_CONFIG_HOME/alacritty/themes", Switch: "add \"{file}\" to general.import in alacritty.toml"}},
	"foot":      {{Kind: format.KindTerminal, Config: "$XDG_CONFIG_HOME/foot", Themes: "$XDG_CONFIG_HOME/foot/themes", Switch: "add include={file} to foot.ini", Auto: true}},
	"ghostty":   {{Title: "Ghostty", Kind: format.KindTerminal, Config: "$XDG_CONFIG_HOME/ghostty", Themes: "$XDG_CONFIG_HOME/ghostty/themes", Switch: "add theme = {name} to Ghostty’s config", Auto: true}},
	"kitty":     {{Kind: format.KindTerminal, Config: "$XDG_CONFIG_HOME/kitty", Themes: "$XDG_CONFIG_HOME/kitty/themes", Switch: "add include {file} to kitty.conf"}},
	"warp":      {{Title: "Warp", Kind: format.KindTerminal, Binaries: []string{"warp-terminal"}, Config: "~/.warp", Themes: "~/.warp/themes", Switch: "Settings → Appearance → Themes → {name}"}},
	"wezterm":   {{Title: "WezTerm", Kind: format.KindTerminal, Config: "$XDG_CONFIG_HOME/wezterm", Themes: "$XDG_CONFIG_HOME/wezterm/colors", Switch: "set config.color_scheme = \"{name}\" in wezterm.lua"}},
}

// Apps are the applications this format themes, each named after the format unless its row names it.
func (f Format) Apps() []format.App { return format.Named(apps[f.s.name], f.s.name) }
