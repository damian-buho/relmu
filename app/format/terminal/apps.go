// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package terminal

import "kiota.ch/damian-buho/relmu/app/format"

// apps are the terminals each format themes, by format name.
var apps = map[string][]format.App{
	"alacritty": {{Name: "alacritty", Title: "Alacritty", Kind: format.KindTerminal, Format: "alacritty", Binaries: []string{"alacritty"}, Config: "$XDG_CONFIG_HOME/alacritty", Themes: "$XDG_CONFIG_HOME/alacritty/themes", Switch: "add \"{file}\" to general.import in alacritty.toml"}},
	"foot":      {{Name: "foot", Title: "foot", Kind: format.KindTerminal, Format: "foot", Binaries: []string{"foot"}, Config: "$XDG_CONFIG_HOME/foot", Themes: "$XDG_CONFIG_HOME/foot/themes", Switch: "add include={file} to foot.ini", Auto: true}},
	"ghostty":   {{Name: "ghostty", Title: "Ghostty", Kind: format.KindTerminal, Format: "ghostty", Binaries: []string{"ghostty"}, Config: "$XDG_CONFIG_HOME/ghostty", Themes: "$XDG_CONFIG_HOME/ghostty/themes", Switch: "add theme = {name} to Ghostty’s config", Auto: true}},
	"kitty":     {{Name: "kitty", Title: "kitty", Kind: format.KindTerminal, Format: "kitty", Binaries: []string{"kitty"}, Config: "$XDG_CONFIG_HOME/kitty", Themes: "$XDG_CONFIG_HOME/kitty/themes", Switch: "add include {file} to kitty.conf"}},
	"warp":      {{Name: "warp", Title: "Warp", Kind: format.KindTerminal, Format: "warp", Binaries: []string{"warp-terminal", "warp"}, Config: "~/.warp", Themes: "~/.warp/themes", Switch: "Settings → Appearance → Themes → {name}"}},
	"wezterm":   {{Name: "wezterm", Title: "WezTerm", Kind: format.KindTerminal, Format: "wezterm", Binaries: []string{"wezterm"}, Config: "$XDG_CONFIG_HOME/wezterm", Themes: "$XDG_CONFIG_HOME/wezterm/colors", Switch: "set config.color_scheme = \"{name}\" in wezterm.lua"}},
}

// Apps are the applications this format themes.
func (f Format) Apps() []format.App { return apps[f.s.name] }
