// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package format

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

// StripJSONC drops // and /* */ comments and trailing commas outside strings, so encoding/json reads JSONC.
func StripJSONC(data []byte) []byte {
	out := make([]byte, 0, len(data))
	inString := false
	for i := 0; i < len(data); i++ {
		c := data[i]
		switch {
		case inString:
			out = append(out, c)
			if c == '\\' && i+1 < len(data) {
				i++
				out = append(out, data[i])
			} else if c == '"' {
				inString = false
			}
		case c == '"':
			inString = true
			out = append(out, c)
		case c == '/' && i+1 < len(data) && data[i+1] == '/':
			for i < len(data) && data[i] != '\n' {
				i++
			}
			i--
		case c == '/' && i+1 < len(data) && data[i+1] == '*':
			end := strings.Index(string(data[i+2:]), "*/")
			if end < 0 {
				return out
			}
			i += end + 3
		case c == ']' || c == '}':
			j := len(out) - 1
			for j >= 0 && strings.ContainsRune(" \t\r\n", rune(out[j])) {
				j--
			}
			if j >= 0 && out[j] == ',' {
				out = append(out[:j], out[j+1:]...)
			}
			out = append(out, c)
		default:
			out = append(out, c)
		}
	}
	return out
}

// SetJSONCKey sets a top-level key of a JSONC object to raw JSON value, keeping comments and every other byte; an empty document becomes an object holding the key.
func SetJSONCKey(data []byte, key, value string) ([]byte, error) {
	quoted, _ := json.Marshal(key)
	if len(bytes.TrimSpace(data)) == 0 {
		return []byte("{\n  " + string(quoted) + ": " + value + "\n}\n"), nil
	}
	depth, open, lastKey, start := 0, -1, "", -1
	for i := 0; i < len(data); i++ {
		c := data[i]
		switch {
		case c == '"':
			end := skipString(data, i)
			if depth == 1 && start < 0 {
				lastKey = string(data[i : end+1])
			}
			i = end
		case c == '/' && i+1 < len(data) && data[i+1] == '/':
			for i < len(data) && data[i] != '\n' {
				i++
			}
		case c == '/' && i+1 < len(data) && data[i+1] == '*':
			end := bytes.Index(data[i+2:], []byte("*/"))
			if end < 0 {
				return nil, fmt.Errorf("unterminated comment")
			}
			i += end + 3
		case c == ':' && depth == 1 && lastKey != "":
			var k string
			if json.Unmarshal([]byte(lastKey), &k) == nil && k == key {
				start = i + 1
			}
			lastKey = ""
		case c == '{' || c == '[':
			if depth == 0 && c == '{' {
				open = i
			}
			depth++
		case (c == ',' || c == '}' || c == ']') && depth == 1 && start >= 0:
			return slices.Concat(data[:start], []byte(" "+value), trailingSpace(data[start:i]), data[i:]), nil
		case c == '}' || c == ']':
			depth--
		}
	}
	if open < 0 {
		return nil, fmt.Errorf("not a JSON object")
	}
	rest := bytes.TrimLeft(data[open+1:], " \t\r\n")
	sep := ","
	if len(rest) > 0 && rest[0] == '}' {
		sep = ""
	}
	return slices.Concat(data[:open+1], []byte("\n  "+string(quoted)+": "+value+sep), data[open+1:]), nil
}

// skipString is the index of the quote closing the string opening at i.
func skipString(data []byte, i int) int {
	for i++; i < len(data); i++ {
		switch data[i] {
		case '\\':
			i++
		case '"':
			return i
		}
	}
	return len(data) - 1
}

// trailingSpace is the whitespace and comments ending old, kept after a replaced value.
func trailingSpace(old []byte) []byte {
	trimmed := bytes.TrimRight(old, " \t\r\n")
	if i := bytes.LastIndex(trimmed, []byte("//")); i >= 0 && !bytes.ContainsAny(trimmed[i:], "\"") {
		for i > 0 && (old[i-1] == ' ' || old[i-1] == '\t') {
			i--
		}
		return old[i:]
	}
	return old[len(trimmed):]
}
