// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package dircolors

import "kiota.ch/damian-buho/relmu/app/format"

// Apps are the applications this format themes.
func (Exporter) Apps() []format.App {
	return []format.App{
		{Name: "dircolors", Title: "dircolors (ls colours)", Kind: format.KindShell, Format: "dircolors", Binaries: []string{"dircolors"}, Themes: "$XDG_CONFIG_HOME/dircolors", Switch: "add eval \"$(dircolors {file})\" to your shell’s rc file, then open a new terminal"},
	}
}
