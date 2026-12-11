// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"fmt"

	"kiota.ch/damian-buho/relmu/app/internal/i18n"
	"kiota.ch/damian-buho/relmu/color"
)

// parseFormats translates every message color.Parse fails with; TestParseFormats_CoverParser keeps it complete.
func parseFormats(format string) (string, bool) {
	switch format {
	case "empty input, expected a colour":
		return i18n.T("empty input, expected a colour"), true
	case "missing “)”":
		return i18n.T("missing “)”"), true
	case "unknown function %q, expected a colour model such as rgb, hsl, oklch or lab":
		return i18n.T("unknown function %q, expected a colour model such as rgb, hsl, oklch or lab"), true
	case "unknown colour space %q in color()":
		return i18n.T("unknown colour space %q in color()"), true
	case "%q takes no percentage":
		return i18n.T("%q takes no percentage"), true
	case "%q is not a hex digit":
		return i18n.T("%q is not a hex digit"), true
	case "hex needs 3, 4, 6 or 8 digits, got %d":
		return i18n.T("hex needs 3, 4, 6 or 8 digits, got %d"), true
	case "unknown colour name %q":
		return i18n.T("unknown colour name %q"), true
	case "a second “/”":
		return i18n.T("a second “/”"), true
	case "unexpected %q after alpha":
		return i18n.T("unexpected %q after alpha"), true
	case "expected %d values, got %d":
		return i18n.T("expected %d values, got %d"), true
	case "%q is not a number":
		return i18n.T("%q is not a number"), true
	case "a hue takes degrees or an angle, not %q":
		return i18n.T("a hue takes degrees or an angle, not %q"), true
	}
	return "", false
}

// parseMessage is the parser’s reason in the user’s language, English when the format is new.
func parseMessage(pe *color.ParseError) string {
	if f, ok := parseFormats(pe.Format); ok {
		return fmt.Sprintf(f, pe.Args...)
	}
	return pe.Msg
}
