// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package konsole

import "kiota.ch/damian-buho/relmu/app/format"

// Apps are the applications this format themes.
func (Exporter) Apps() []format.App {
	return []format.App{
		{Name: "konsole", Title: "Konsole", Kind: format.KindTerminal, Format: "konsole", Binaries: []string{"konsole"}, Config: "$XDG_DATA_HOME/konsole", Themes: "$XDG_DATA_HOME/konsole", Switch: "Settings → Edit Current Profile → Appearance → {name}"},
	}
}
