// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package desktop holds the desktop formats (KDE, GTK, Qt, Hyprland, Waybar) as embedded declared targets.
package desktop

import (
	"embed"
	"io/fs"
	"log/slog"

	"kiota.ch/damian-buho/relmu/app/format/declarative"
)

//go:embed targets
var targets embed.FS

// Exporters loads the embedded targets; a broken embed is a build defect, so it panics.
func Exporters(log *slog.Logger) []declarative.Exporter {
	sub, err := fs.Sub(targets, "targets")
	if err == nil {
		var out []declarative.Exporter
		if out, err = declarative.LoadDirs(log, declarative.Dir{Name: "embedded:desktop", FS: sub}); err == nil {
			return out
		}
	}
	panic("embedded desktop targets: " + err.Error())
}
