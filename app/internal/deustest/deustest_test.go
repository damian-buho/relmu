// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package deustest

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

type fakeTB struct {
	testing.TB
	errors []string
}

func (f *fakeTB) Helper() {}
func (f *fakeTB) Errorf(format string, args ...any) {
	f.errors = append(f.errors, fmt.Sprintf(format, args...))
}

func (f *fakeTB) Fatal(args ...any) {
	f.errors = append(f.errors, fmt.Sprint(args...))
}

func TestTheme_ResolvesDeus(t *testing.T) {
	th := Theme(t)
	if len(th.Variants) == 0 {
		t.Fatal("Theme returned no variants")
	}
}

func TestGolden_MatchesUpdatesAndReports(t *testing.T) {
	dirName := "golden-test-" + strconv.FormatInt(time.Now().UnixNano(), 10)
	dir := filepath.Join(Testdata(), dirName)
	if err := os.MkdirAll(dir, 0o750); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })

	files := map[string][]byte{"a.txt": []byte("one\ntwo\n")}
	Golden(t, dirName, files, true)
	if got, err := os.ReadFile(filepath.Join(dir, "a.txt")); err != nil || string(got) != "one\ntwo\n" {
		t.Fatalf("updated file = %q, %v", got, err)
	}
	Golden(t, dirName, files, false)

	bad := &fakeTB{}
	Golden(bad, dirName, map[string][]byte{"a.txt": []byte("one\nthree\n")}, false)
	if len(bad.errors) != 1 || !strings.Contains(bad.errors[0], "line 2") {
		t.Errorf("mismatch errors = %v", bad.errors)
	}
	Golden(t, dirName, map[string][]byte{"b.txt": []byte("one")}, true)
	short := &fakeTB{}
	Golden(short, dirName, map[string][]byte{"b.txt": []byte("one\nextra\n")}, false)
	if len(short.errors) != 1 || !strings.Contains(short.errors[0], "<none>") {
		t.Errorf("extra line errors = %v", short.errors)
	}
	missing := &fakeTB{}
	Golden(missing, dirName, map[string][]byte{"missing.txt": []byte("x")}, false)
	if len(missing.errors) != 1 {
		t.Errorf("missing file errors = %v", missing.errors)
	}
	empty := &fakeTB{}
	Golden(empty, dirName, nil, false)
	if len(empty.errors) != 1 || !strings.Contains(empty.errors[0], "wrote no files") {
		t.Errorf("empty errors = %v", empty.errors)
	}
	unwritable := &fakeTB{}
	Golden(unwritable, dirName, map[string][]byte{"missing-dir/a.txt": []byte("x")}, true)
	if len(unwritable.errors) != 1 {
		t.Errorf("unwritable errors = %v", unwritable.errors)
	}
}
