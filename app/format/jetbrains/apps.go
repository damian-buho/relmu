// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package jetbrains

import "kiota.ch/damian-buho/relmu/app/format"

// Apps are the applications this format themes.
func (e Exporter) Apps() []format.App {
	return format.Named([]format.App{
		{Title: "JetBrains IDEs", Kind: format.KindEditor, Binaries: []string{"idea", "pycharm", "goland", "webstorm", "clion", "rider", "phpstorm", "rubymine", "rustrover", "datagrip"}, Config: "$XDG_CONFIG_HOME/JetBrains", Themes: "$XDG_DATA_HOME/relmu/jetbrains", Switch: "Settings → Editor → Color Scheme → ⋮ → Import Scheme → {file}"},
	}, e.Name())
}
