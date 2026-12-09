// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

// Package jetbrains writes JetBrains editor schemes (`.icls`), one per variant, for Settings → Editor → Color Scheme → Import Scheme.
package jetbrains

import (
	"fmt"
	"strings"

	"kiota.ch/damian-buho/relmu/format"
	"kiota.ch/damian-buho/relmu/palette"
)

// Font types of an attribute.
const (
	bold   = 1
	italic = 2
)

// attribute is an editor attribute: foreground tag, background tag, font type.
type attribute struct {
	name, fg, bg string
	font         int
}

// colors maps each scheme colour option to its tag, in file order.
var colors = [][2]string{
	{"CARET_COLOR", "cursor"},
	{"CARET_ROW_COLOR", "bg-line"},
	{"CONSOLE_BACKGROUND_KEY", "bg"},
	{"GUTTER_BACKGROUND", "bg"},
	{"LINE_NUMBERS_COLOR", "fg-faint"},
	{"LINE_NUMBER_ON_CARET_ROW_COLOR", "accent"},
	{"SELECTION_BACKGROUND", "bg-selection"},
	{"INDENT_GUIDE", "border"},
	{"SELECTED_INDENT_GUIDE", "border-active"},
	{"RIGHT_MARGIN_COLOR", "border"},
	{"TEARLINE_COLOR", "border"},
	{"METHOD_SEPARATORS_COLOR", "border"},
	{"WHITESPACES", "border"},
	{"DOCUMENTATION_COLOR", "bg-panel"},
	{"NOTIFICATION_BACKGROUND", "bg-element"},
	{"ADDED_LINES_COLOR", "diff-added"},
	{"MODIFIED_LINES_COLOR", "info"},
	{"DELETED_LINES_COLOR", "diff-removed"},
}

var attributes = []attribute{
	{"TEXT", "fg", "bg", 0},
	{"DEFAULT_KEYWORD", "keyword", "", bold},
	{"DEFAULT_STRING", "string", "", 0},
	{"DEFAULT_NUMBER", "number", "", 0},
	{"DEFAULT_CONSTANT", "constant", "", italic},
	{"DEFAULT_LINE_COMMENT", "comment", "", italic},
	{"DEFAULT_BLOCK_COMMENT", "comment", "", italic},
	{"DEFAULT_DOC_COMMENT", "comment", "", italic},
	{"DEFAULT_DOC_COMMENT_TAG", "keyword", "", italic},
	{"DEFAULT_DOC_COMMENT_TAG_VALUE", "parameter", "", italic},
	{"DEFAULT_FUNCTION_DECLARATION", "function", "", 0},
	{"DEFAULT_FUNCTION_CALL", "function", "", 0},
	{"DEFAULT_INSTANCE_METHOD", "function", "", 0},
	{"DEFAULT_STATIC_METHOD", "function", "", italic},
	{"DEFAULT_CLASS_NAME", "type", "", 0},
	{"DEFAULT_CLASS_REFERENCE", "type", "", 0},
	{"DEFAULT_INTERFACE_NAME", "type", "", italic},
	{"DEFAULT_IDENTIFIER", "variable", "", 0},
	{"DEFAULT_LOCAL_VARIABLE", "variable", "", 0},
	{"DEFAULT_GLOBAL_VARIABLE", "field", "", italic},
	{"DEFAULT_PARAMETER", "parameter", "", 0},
	{"DEFAULT_INSTANCE_FIELD", "field", "", 0},
	{"DEFAULT_STATIC_FIELD", "field", "", italic},
	{"DEFAULT_OPERATION_SIGN", "operator", "", 0},
	{"DEFAULT_BRACES", "punctuation", "", 0},
	{"DEFAULT_BRACKETS", "punctuation", "", 0},
	{"DEFAULT_PARENTHS", "punctuation", "", 0},
	{"DEFAULT_COMMA", "punctuation", "", 0},
	{"DEFAULT_DOT", "punctuation", "", 0},
	{"DEFAULT_SEMICOLON", "punctuation", "", 0},
	{"DEFAULT_METADATA", "decorator", "", 0},
	{"DEFAULT_VALID_STRING_ESCAPE", "escape", "", 0},
	{"DEFAULT_INVALID_STRING_ESCAPE", "error", "", 0},
	{"DEFAULT_PREDEFINED_SYMBOL", "builtin", "", 0},
	{"DEFAULT_LABEL", "accent", "", 0},
	{"DEFAULT_TAG", "keyword", "", 0},
	{"DEFAULT_ATTRIBUTE", "field", "", 0},
	{"DEFAULT_ENTITY", "escape", "", 0},
	{"PY.SELF_PARAMETER", "keyword", "", italic},
	{"PY.KEYWORD_ARGUMENT", "parameter", "", 0},
	{"PY.BUILTIN_NAME", "builtin", "", 0},
	{"PY.DECORATOR", "decorator", "", 0},
	{"PY.ANNOTATION", "type", "", 0},
	{"IDENTIFIER_UNDER_CARET_ATTRIBUTES", "", "bg-element", 0},
	{"SEARCH_RESULT_ATTRIBUTES", "", "search-bg", 0},
	{"TEXT_SEARCH_RESULT_ATTRIBUTES", "", "search-bg", 0},
	{"MATCHED_BRACE_ATTRIBUTES", "accent-strong", "bg-element", bold},
	{"FOLDED_TEXT_ATTRIBUTES", "fg-muted", "bg-element", 0},
	{"CONSOLE_NORMAL_OUTPUT", "fg", "", 0},
	{"CONSOLE_ERROR_OUTPUT", "error", "", 0},
	{"CONSOLE_SYSTEM_OUTPUT", "fg-muted", "", 0},
	{"CONSOLE_USER_INPUT", "success", "", italic},
	{"CONSOLE_BLACK_OUTPUT", "ansi-black", "", 0},
	{"CONSOLE_RED_OUTPUT", "red", "", 0},
	{"CONSOLE_GREEN_OUTPUT", "green", "", 0},
	{"CONSOLE_YELLOW_OUTPUT", "yellow", "", 0},
	{"CONSOLE_BLUE_OUTPUT", "blue", "", 0},
	{"CONSOLE_MAGENTA_OUTPUT", "magenta", "", 0},
	{"CONSOLE_CYAN_OUTPUT", "cyan", "", 0},
	{"CONSOLE_GRAY_OUTPUT", "ansi-white", "", 0},
	{"CONSOLE_DARKGRAY_OUTPUT", "ansi-bright-black", "", 0},
	{"CONSOLE_RED_BRIGHT_OUTPUT", "bright-red", "", 0},
	{"CONSOLE_GREEN_BRIGHT_OUTPUT", "bright-green", "", 0},
	{"CONSOLE_YELLOW_BRIGHT_OUTPUT", "bright-yellow", "", 0},
	{"CONSOLE_BLUE_BRIGHT_OUTPUT", "bright-blue", "", 0},
	{"CONSOLE_MAGENTA_BRIGHT_OUTPUT", "bright-magenta", "", 0},
	{"CONSOLE_CYAN_BRIGHT_OUTPUT", "bright-cyan", "", 0},
	{"CONSOLE_WHITE_OUTPUT", "ansi-bright-white", "", 0},
}

// Exporter is the JetBrains `.icls` format.
type Exporter struct{}

// Name is the format name.
func (Exporter) Name() string { return "jetbrains" }

// Export renders one scheme per variant; dark variants inherit Darcula, light ones Default.
func (Exporter) Export(t *palette.Theme) (map[string][]byte, error) {
	files := map[string][]byte{}
	for _, v := range t.Variants {
		p := &format.Picker{V: v}
		hx := func(tag string) string { return p.Hex(tag)[1:] }
		name := t.Name + " " + format.Title(v.Name)
		parent := "Default"
		if v.Kind == palette.KindDark {
			parent = "Darcula"
		}
		var b strings.Builder
		fmt.Fprintf(&b, "<scheme name=%s version=\"142\" parent_scheme=\"%s\">\n  <colors>\n", quoteAttr(name), parent)
		for _, c := range colors {
			fmt.Fprintf(&b, "    <option name=\"%s\" value=\"%s\" />\n", c[0], hx(c[1]))
		}
		b.WriteString("  </colors>\n  <attributes>\n")
		for _, a := range attributes {
			fmt.Fprintf(&b, "    <option name=\"%s\">\n      <value>\n", a.name)
			if a.fg != "" {
				fmt.Fprintf(&b, "        <option name=\"FOREGROUND\" value=\"%s\" />\n", hx(a.fg))
			}
			if a.bg != "" {
				fmt.Fprintf(&b, "        <option name=\"BACKGROUND\" value=\"%s\" />\n", hx(a.bg))
			}
			if a.font != 0 {
				fmt.Fprintf(&b, "        <option name=\"FONT_TYPE\" value=\"%d\" />\n", a.font)
			}
			b.WriteString("      </value>\n    </option>\n")
		}
		for _, e := range [][2]string{{"ERRORS_ATTRIBUTES", "error"}, {"WARNING_ATTRIBUTES", "warning"}} {
			fmt.Fprintf(&b, "    <option name=\"%s\">\n      <value>\n        <option name=\"EFFECT_COLOR\" value=\"%s\" />\n        <option name=\"EFFECT_TYPE\" value=\"2\" />\n      </value>\n    </option>\n", e[0], hx(e[1]))
		}
		b.WriteString("  </attributes>\n</scheme>\n")
		if p.Err != nil {
			return nil, p.Err
		}
		files[name+".icls"] = []byte(b.String())
	}
	return files, nil
}

// quoteAttr quotes an XML attribute value as Python’s xml.sax.saxutils.quoteattr does.
func quoteAttr(s string) string {
	s = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "\n", "&#10;", "\r", "&#13;", "\t", "&#9;").Replace(s)
	switch {
	case !strings.Contains(s, `"`):
		return `"` + s + `"`
	case !strings.Contains(s, "'"):
		return "'" + s + "'"
	}
	return `"` + strings.ReplaceAll(s, `"`, "&quot;") + `"`
}
