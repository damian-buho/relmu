// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package editor

import "kiota.ch/damian-buho/relmu/app/format"

// Editor format names the table and apps share.
const (
	helixName = "helix"
	vimName   = "vim"
	zedName   = "zed"
)

// apps are the editors each format themes, by format name.
var apps = map[string][]format.App{
	helixName: {{Title: "Helix", Kind: format.KindEditor, Binaries: []string{"hx", helixName}, Config: "$XDG_CONFIG_HOME/helix", Themes: "$XDG_CONFIG_HOME/helix/themes", Switch: "set theme = \"{base}\" in Helix’s config.toml"}},
	"neovim":  {{Title: "Neovim", Kind: format.KindEditor, Binaries: []string{"nvim"}, Config: "$XDG_CONFIG_HOME/nvim", Themes: "$XDG_CONFIG_HOME/nvim/colors", Switch: "add vim.cmd.colorscheme(\"{base}\") to init.lua"}},
	"sublime": {{Title: "Sublime Text", Kind: format.KindEditor, Binaries: []string{"subl", "sublime_text"}, Config: "$XDG_CONFIG_HOME/sublime-text", Themes: "$XDG_CONFIG_HOME/sublime-text/Packages/User", Switch: "Preferences → Select Color Scheme → {base}"}},
	vimName:   {{Title: "Vim", Kind: format.KindEditor, Config: "~/.vim", Themes: "~/.vim/colors", Switch: "add colorscheme {base} to ~/.vimrc"}},
	zedName:   {{Title: "Zed", Kind: format.KindEditor, Binaries: []string{zedName, "zeditor"}, Config: "$XDG_CONFIG_HOME/zed", Themes: "$XDG_CONFIG_HOME/zed/themes", Switch: "theme selector (ctrl-k ctrl-t) → {name}", Auto: true}},
}

// Apps are the applications this format themes, each named after the format unless its row names it.
func (e Exporter) Apps() []format.App { return format.Named(apps[e.name], e.name) }
