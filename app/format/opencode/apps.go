// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package opencode

import "kiota.ch/damian-buho/relmu/app/format"

// Apps are the applications this format themes.
func (e Exporter) Apps() []format.App {
	return format.Named([]format.App{
		{Title: "OpenCode", Kind: format.KindEditor, Config: "$XDG_CONFIG_HOME/opencode", Themes: "$XDG_CONFIG_HOME/opencode/themes", Switch: "type /theme in OpenCode, then pick {base}", Auto: true},
	}, e.Name())
}
