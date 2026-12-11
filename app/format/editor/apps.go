// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package editor

import "kiota.ch/damian-buho/relmu/app/format"

// apps are the editors each format themes, by format name.
var apps = map[string][]format.App{
	"helix":   {{Name: "helix", Title: "Helix", Kind: format.KindEditor, Format: "helix", Binaries: []string{"hx", "helix"}, Config: "$XDG_CONFIG_HOME/helix", Themes: "$XDG_CONFIG_HOME/helix/themes", Switch: "set theme = \"{base}\" in Helix’s config.toml"}},
	"neovim":  {{Name: "neovim", Title: "Neovim", Kind: format.KindEditor, Format: "neovim", Binaries: []string{"nvim"}, Config: "$XDG_CONFIG_HOME/nvim", Themes: "$XDG_CONFIG_HOME/nvim/colors", Switch: "add vim.cmd.colorscheme(\"{base}\") to init.lua"}},
	"sublime": {{Name: "sublime", Title: "Sublime Text", Kind: format.KindEditor, Format: "sublime", Binaries: []string{"subl", "sublime_text"}, Config: "$XDG_CONFIG_HOME/sublime-text", Themes: "$XDG_CONFIG_HOME/sublime-text/Packages/User", Switch: "Preferences → Select Color Scheme → {base}"}},
	"vim":     {{Name: "vim", Title: "Vim", Kind: format.KindEditor, Format: "vim", Binaries: []string{"vim"}, Config: "~/.vim", Themes: "~/.vim/colors", Switch: "add colorscheme {base} to ~/.vimrc"}},
	"zed":     {{Name: "zed", Title: "Zed", Kind: format.KindEditor, Format: "zed", Binaries: []string{"zed", "zeditor"}, Config: "$XDG_CONFIG_HOME/zed", Themes: "$XDG_CONFIG_HOME/zed/themes", Switch: "theme selector (ctrl-k ctrl-t) → {name}", Auto: true}},
}

// Apps are the applications this format themes.
func (e Exporter) Apps() []format.App { return apps[e.name] }
