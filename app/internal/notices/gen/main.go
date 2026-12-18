// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

// Command gen writes the licence and NOTICE files of every module a package links, plus embedded data attributions.
package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// legal matches the top-level files a module ships its terms in.
var legal = regexp.MustCompile(`(?i)^(licen[cs]e|copying|notice)([.-].*)?$`)

// library is relmu’s own library module, never a third party.
const library = "kiota.ch/damian-buho/relmu"

// mainPkg is the binary whose linked modules the notices cover.
const mainPkg = "kiota.ch/damian-buho/relmu/app/cmd/relmu"

// embedded are the third-party data files: a .license sidecar, or a glob of files whose leading # lines carry their SPDX tags.
var embedded = []string{
	"spectral/cie-xyz-1931-2deg.csv.license",
	"spectral/pointer-1980.csv.license",
	"contrast/machado-2009.csv.license",
	"app/format/jetbrains/parents/DefaultColorSchemesManager.xml.license",
	"names/sets/*.tsv",
}

// spdxID reads the licence a data header declares.
var spdxID = regexp.MustCompile(`(?m)^SPDX-License-` + `Identifier: (\S+)$`)

// ownCopyright is a dated holder line of a LICENSES/ text, which names relmu’s author, not the data’s.
var ownCopyright = regexp.MustCompile(`(?m)^Copyright (\(c\) )?[0-9].*\n\n?`)

func main() {
	if err := run(".", "../../.."); err != nil {
		fmt.Fprintln(os.Stderr, "gen:", err)
		os.Exit(1)
	}
}

// run writes third-party-notices.txt into outDir, reading attributions under the module root moduleDir.
func run(outDir, moduleDir string) error {
	cmd := exec.Command("go", "list", "-deps", "-json=Module", mainPkg)
	cmd.Stderr = os.Stderr
	data, err := cmd.Output()
	if err != nil {
		return fmt.Errorf("go list: %w", err)
	}
	type module struct{ Path, Version, Dir string }
	seen := map[string]module{}
	dec := json.NewDecoder(bytes.NewReader(data))
	for {
		var p struct{ Module *module }
		if err := dec.Decode(&p); err == io.EOF {
			break
		} else if err != nil {
			return err
		}
		if p.Module != nil && p.Module.Version != "" && p.Module.Path != library {
			seen[p.Module.Path] = *p.Module
		}
	}
	paths := make([]string, 0, len(seen))
	for path := range seen {
		paths = append(paths, path)
	}
	slices.Sort(paths)
	var b strings.Builder
	b.WriteString("relmu links these modules and embeds this data; each keeps its own licence, quoted in full.\n")
	for _, path := range paths {
		m := seen[path]
		fmt.Fprintf(&b, "\n== module %s %s ==\n", m.Path, m.Version)
		entries, err := os.ReadDir(m.Dir)
		if err != nil {
			return err
		}
		found := 0
		for _, e := range entries {
			if e.IsDir() || !legal.MatchString(e.Name()) {
				continue
			}
			text, err := os.ReadFile(filepath.Join(m.Dir, e.Name()))
			if err != nil {
				return err
			}
			fmt.Fprintf(&b, "\n-- %s --\n%s\n", e.Name(), strings.TrimRight(strings.ReplaceAll(string(text), "\r\n", "\n"), "\n"))
			found++
		}
		slog.Info("module", "path", m.Path, "version", m.Version, "files", found)
		if found == 0 {
			return fmt.Errorf("%s %s ships no licence file", m.Path, m.Version)
		}
	}
	src, err := os.OpenRoot(moduleDir)
	if err != nil {
		return err
	}
	defer src.Close()
	licences := map[string]bool{}
	for _, pattern := range embedded {
		files, err := fs.Glob(src.FS(), pattern)
		if err != nil || len(files) == 0 {
			return fmt.Errorf("data %s matches no file: %v", pattern, err)
		}
		for _, file := range files {
			header, err := dataHeader(src, file)
			if err != nil {
				return err
			}
			id := spdxID.FindStringSubmatch(header)
			if id == nil {
				return fmt.Errorf("%s declares no SPDX-License-Identifier", file)
			}
			licences[id[1]] = true
			slog.Info("data", "file", file, "licence", id[1])
			fmt.Fprintf(&b, "\n== data %s ==\n\n%s\n", strings.TrimSuffix(file, ".license"), header)
		}
	}
	for _, id := range slices.Sorted(maps.Keys(licences)) {
		text, err := src.ReadFile(filepath.Join("LICENSES", id+".txt"))
		if err != nil {
			return err
		}
		fmt.Fprintf(&b, "\n== licence %s ==\n\n%s\n", id, strings.TrimRight(ownCopyright.ReplaceAllString(string(text), ""), "\n"))
	}
	dst, err := os.OpenRoot(outDir)
	if err != nil {
		return err
	}
	defer dst.Close()
	return dst.WriteFile("third-party-notices.txt", []byte(b.String()), 0o600)
}

// dataHeader is a sidecar’s whole text, or the leading # lines of a data file without their # prefix.
func dataHeader(src *os.Root, file string) (string, error) {
	text, err := src.ReadFile(file)
	if err != nil || strings.HasSuffix(file, ".license") {
		return strings.TrimRight(string(text), "\n"), err
	}
	var lines []string
	for line := range strings.Lines(string(text)) {
		rest, ok := strings.CutPrefix(line, "# ")
		if !ok {
			break
		}
		lines = append(lines, strings.TrimRight(rest, "\n"))
	}
	return strings.Join(lines, "\n"), nil
}
