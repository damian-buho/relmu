// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package declarative

import (
	"io"
	"log/slog"
	"strings"
	"testing"
	"testing/fstest"

	"kiota.ch/damian-buho/relmu/app/internal/deustest"
	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/app/palette/vocabulary"
	"kiota.ch/damian-buho/relmu/app/rules"
)

func TestMore_Errors(t *testing.T) {
	if _, err := parse(fstest.MapFS{}, "missing.yaml", "shown"); err == nil {
		t.Error("missing target file parsed")
	}
	dir := files("e.yaml", "version: 1\nname: e\nartifacts:\n  - {file: '{{', template: t.tmpl, kind: dark}\n", "t.tmpl", "x")
	if _, err := one(t, dir, "e").Export(deustest.Theme(t)); err == nil || !strings.Contains(err.Error(), "file name") {
		t.Errorf("file name render error = %v", err)
	}
}

func TestContext_SkipsUnresolvedTag(t *testing.T) {
	vocab, err := vocabulary.Default()
	if err != nil {
		t.Fatal(err)
	}
	vocab.Order = append(vocab.Order, "zzz")
	rs, err := rules.Load("")
	if err != nil {
		t.Fatal(err)
	}
	p, err := palette.Parse([]byte("version: 1\nname: T\ncolors: {s: '#808080'}\nvariants:\n  v:\n    kind: dark\n    tone: {normal: s, bright: s}\n    colors:\n      bg: {value: '#000000'}\n      fg: {value: '#ffffff'}\n"), "test")
	if err != nil {
		t.Fatal(err)
	}
	th, err := palette.Resolve(p, palette.Options{Vocabulary: vocab, Rules: rs})
	if err != nil {
		t.Fatal(err)
	}
	ctx, _ := context(th, th.Variants[0], slog.New(slog.NewTextHandler(io.Discard, nil)))
	colors := ctx["colors"].(map[string]any)
	if _, ok := colors["zzz"]; ok {
		t.Error("unresolved tag omitted?")
	}
}
