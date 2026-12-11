// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package swatch

import "kiota.ch/damian-buho/relmu/app/format"

// apps are the applications each swatch format themes, by format name.
var apps = map[string][]format.App{
	"gpl": {
		{Name: "gimp", Title: "GIMP", Kind: format.KindGraphics, Binaries: []string{"gimp", "gimp-3.0"}, Config: "$XDG_CONFIG_HOME/GIMP", Themes: "$XDG_CONFIG_HOME/GIMP/3.0/palettes", Switch: "Windows → Dockable Dialogs → Palettes → {name}"},
		{Name: "inkscape", Title: "Inkscape", Kind: format.KindGraphics, Binaries: []string{"inkscape"}, Config: "$XDG_CONFIG_HOME/inkscape", Themes: "$XDG_CONFIG_HOME/inkscape/palettes", Switch: "the palette menu at the bottom of the window → {name}"},
	},
}

// Apps are the applications this format themes, each named after the format unless its row names it.
func (f Format) Apps() []format.App { return format.Named(apps[f.name], f.name) }
