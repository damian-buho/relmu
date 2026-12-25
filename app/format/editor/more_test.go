// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package editor

import (
	"strings"
	"testing"

	"kiota.ch/damian-buho/relmu/app/internal/deustest"
	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/app/palette/vocabulary"
	"kiota.ch/damian-buho/relmu/app/rules"
)

func TestMore(t *testing.T) {
	if apps := (Exporter{name: helixName}).Apps(); len(apps) != 1 || apps[0].Title != "Helix" {
		t.Errorf("helix apps = %+v", apps)
	}
	if apps := (Exporter{name: "unknown"}).Apps(); len(apps) != 0 {
		t.Errorf("unknown apps = %+v", apps)
	}
	th := *deustest.Theme(t)
	th.Author = "Someone"
	files, err := PerVariant("sublime", sublime)(&th)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, data := range files {
		if strings.Contains(string(data), `"author": "Someone"`) {
			found = true
		}
	}
	if !found {
		t.Error("sublime author omitted")
	}

	vocab, err := vocabulary.Default()
	if err != nil {
		t.Fatal(err)
	}
	delete(vocab.Fallback, "cursor")
	rs, err := rules.Load("")
	if err != nil {
		t.Fatal(err)
	}
	p, err := palette.Parse([]byte("version: 1\nname: T\ncolors: {s: '#808080'}\nvariants:\n  v:\n    kind: dark\n    tone: {normal: s, bright: s}\n    colors:\n      bg: {value: '#000000'}\n      fg: {value: '#ffffff'}\n"), "test")
	if err != nil {
		t.Fatal(err)
	}
	bad, err := palette.Resolve(p, palette.Options{Vocabulary: vocab, Rules: rs})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := zed(bad); err == nil || !strings.Contains(err.Error(), "cursor") {
		t.Errorf("zed picker error = %v", err)
	}
}
