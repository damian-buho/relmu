// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package vscode

import "kiota.ch/damian-buho/relmu/app/format"

// Apps are the applications this format themes.
func (Exporter) Apps() []format.App {
	return []format.App{
		{Name: "vscode", Title: "VS Code", Kind: format.KindEditor, Format: "vscode", Binaries: []string{"code", "codium"}, Config: "$XDG_CONFIG_HOME/Code", Themes: "$XDG_DATA_HOME/relmu/vscode", Switch: "VS Code reads colour themes only from an extension: package {file} as one, then Preferences → Color Theme → {name}"},
	}
}
