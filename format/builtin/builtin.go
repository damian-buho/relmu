// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package builtin registers every format compiled into relmu.
package builtin

import (
	"log/slog"

	"kiota.ch/damian-buho/relmu/format"
	"kiota.ch/damian-buho/relmu/format/ansi16"
	"kiota.ch/damian-buho/relmu/format/base16"
	"kiota.ch/damian-buho/relmu/format/css"
	"kiota.ch/damian-buho/relmu/format/desktop"
	"kiota.ch/damian-buho/relmu/format/dircolors"
	"kiota.ch/damian-buho/relmu/format/dtcg"
	"kiota.ch/damian-buho/relmu/format/editor"
	"kiota.ch/damian-buho/relmu/format/iterm2"
	"kiota.ch/damian-buho/relmu/format/jetbrains"
	"kiota.ch/damian-buho/relmu/format/konsole"
	"kiota.ch/damian-buho/relmu/format/opencode"
	"kiota.ch/damian-buho/relmu/format/preview"
	"kiota.ch/damian-buho/relmu/format/swatch"
	"kiota.ch/damian-buho/relmu/format/terminal"
	"kiota.ch/damian-buho/relmu/format/termsvg"
	"kiota.ch/damian-buho/relmu/format/vscode"
	"kiota.ch/damian-buho/relmu/format/wallpaper"
)

// Registry holds every compiled-in format plus extra exporters; log receives exporter diagnostics.
func Registry(log *slog.Logger, extra ...format.Exporter) (*format.Registry, error) {
	exporters := []format.Exporter{
		base16.Exporter{System: "base16"},
		base16.Exporter{System: "base24"},
		css.Exporter{},
		dircolors.Exporter{Log: log},
		dtcg.Exporter{},
		jetbrains.Exporter{},
		konsole.Exporter{},
		opencode.Exporter{},
		preview.Exporter{},
		termsvg.Exporter{},
		wallpaper.Exporter{},
		vscode.Exporter{},
	}
	importers := []format.Importer{
		base16.Importer{Log: log},
		css.Importer{Log: log},
		dtcg.Importer{Log: log},
		iterm2.Importer{Log: log},
		jetbrains.Importer{Log: log},
		opencode.Importer{Log: log},
		ansi16.Pywal{Log: log},
		ansi16.TerminalSexy{Log: log},
		vscode.Importer{Log: log},
		konsole.Importer{Log: log},
	}
	for _, e := range desktop.Exporters(log) {
		exporters = append(exporters, e)
	}
	for _, e := range editor.Exporters() {
		exporters = append(exporters, e)
	}
	for _, s := range swatch.Formats(log) {
		exporters, importers = append(exporters, s), append(importers, s)
	}
	for _, t := range terminal.Formats(log) {
		exporters, importers = append(exporters, t), append(importers, t)
	}
	return format.NewRegistry(append(exporters, extra...), importers)
}
