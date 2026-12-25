// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package ansi16

import (
	"log/slog"
	"strings"
	"testing"
)

func TestImport_More(t *testing.T) {
	if _, err := (Pywal{}).Import([]byte("{")); err == nil {
		t.Error("malformed pywal accepted")
	}
	if _, err := (Pywal{}).Import([]byte(`{"special":{"background":"#000000","foreground":"#ffffff"},"colors":{"color0":"nope"}}`)); err == nil || !strings.Contains(err.Error(), "color0") {
		t.Errorf("pywal colour error = %v", err)
	}
	if _, err := (TerminalSexy{}).Import([]byte("{")); err == nil {
		t.Error("malformed terminal-sexy accepted")
	}
	colors := make([]string, len(tags))
	for i := range colors {
		colors[i] = `"#112233"`
	}
	badBackground := `{"color":[` + strings.Join(colors, ",") + `],"background":"nope","foreground":"#ffffff"}`
	if _, err := (TerminalSexy{}).Import([]byte(badBackground)); err == nil || !strings.Contains(err.Error(), "background") {
		t.Errorf("background error = %v", err)
	}
	colors[3] = `"nope"`
	badColor := `{"color":[` + strings.Join(colors, ",") + `],"background":"#000000","foreground":"#ffffff"}`
	if _, err := (TerminalSexy{}).Import([]byte(badColor)); err == nil || !strings.Contains(err.Error(), "color3") {
		t.Errorf("colour error = %v", err)
	}
	if logger(slog.Default()) == nil {
		t.Error("non-nil logger returned nil")
	}
}
