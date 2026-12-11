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
