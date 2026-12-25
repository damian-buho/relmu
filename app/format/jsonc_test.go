// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package format

import "testing"

// Comments and trailing commas go; the same characters inside strings stay.
func TestStripJSONC(t *testing.T) {
	in := `{"a": "// not a comment, /* nor this */", "b": [1, 2,], // gone
	"c": "x\"y", /* gone */ "d": {"e": 1,},}`
	want := `{"a": "// not a comment, /* nor this */", "b": [1, 2],` + " \n\t" + `"c": "x\"y",  "d": {"e": 1}}`
	if got := string(StripJSONC([]byte(in))); got != want {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

// SetJSONCKey replaces a top-level value or adds the key, keeping comments, nested keys and every other byte.
func TestSetJSONCKey(t *testing.T) {
	for _, c := range []struct{ in, want string }{
		{"", "{\n  \"theme\": \"x\"\n}\n"},
		{"{}", "{\n  \"theme\": \"x\"}"},
		{"{\n  \"a\": 1\n}", "{\n  \"theme\": \"x\",\n  \"a\": 1\n}"},
		{"{\n  // c\n  \"theme\": \"old\",\n  \"b\": 2\n}", "{\n  // c\n  \"theme\": \"x\",\n  \"b\": 2\n}"},
		{"{\"theme\": \"old\" // keep\n}", "{\"theme\": \"x\" // keep\n}"},
		{"{\"ui\": {\"theme\": \"n\"}, \"theme\": {\"a\": [1, 2]}}", "{\"ui\": {\"theme\": \"n\"}, \"theme\": \"x\"}"},
		{"{\"s\": \"\\\"theme\\\": 1\", /* \"theme\": 2 */ \"theme\": \"http://a\"}", "{\"s\": \"\\\"theme\\\": 1\", /* \"theme\": 2 */ \"theme\": \"x\"}"},
	} {
		got, err := SetJSONCKey([]byte(c.in), "theme", `"x"`)
		if err != nil || string(got) != c.want {
			t.Errorf("SetJSONCKey(%q) = %q, %v; want %q", c.in, got, err, c.want)
		}
	}
	for _, in := range []string{"[1]", "{/* open"} {
		if _, err := SetJSONCKey([]byte(in), "theme", `"x"`); err == nil {
			t.Errorf("SetJSONCKey(%q) took a broken document", in)
		}
	}
}

func TestStripJSONC_Edges(t *testing.T) {
	if got := string(StripJSONC([]byte("a /* open"))); got != "a " {
		t.Errorf("unterminated comment gave %q", got)
	}
	if got := string(StripJSONC([]byte("   }"))); got != "   }" {
		t.Errorf("whitespace before brace gave %q", got)
	}
	data := []byte(`"open`)
	if got := skipString(data, 0); got != len(data)-1 {
		t.Errorf("skipString unterminated = %d, want %d", got, len(data)-1)
	}
}
