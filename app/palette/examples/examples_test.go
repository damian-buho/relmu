// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package examples

import (
	"bytes"
	"testing"
)

// Unlicensed drops only the leading SPDX block and the blank line after it.
func TestUnlicensed(t *testing.T) {
	for in, want := range map[string]string{
		"# SPDX-FileCopyrightText: x\n#\n# SPDX-License-Identifier: MIT\n\n---\nversion: 1\n": "---\nversion: 1\n",
		"# mine\nversion: 1\n":                       "# mine\nversion: 1\n",
		"version: 1\n# SPDX-License-Identifier: x\n": "version: 1\n# SPDX-License-Identifier: x\n",
		"": "",
	} {
		if got := string(Unlicensed([]byte(in))); got != want {
			t.Errorf("Unlicensed(%q) = %q, want %q", in, got, want)
		}
	}
	for _, n := range Names() {
		data, _ := Read(n)
		if out := Unlicensed(data); bytes.Contains(out, []byte("SPDX")) || !bytes.HasPrefix(out, []byte("---\n")) {
			t.Errorf("%s keeps its header: %.80q", n, out)
		}
	}
}
