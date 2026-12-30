// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package base16

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"maps"
	"path/filepath"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"

	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/app/template"
)

// Templates renders a Tinted Theming template repository (builder 0.11.2): `templates/config.yaml` and each entry’s
// `templates/<entry>.mustache`, for every base16 or base24 system the entry supports and every variant.
type Templates struct {
	Repo fs.FS
	// Root is the repository as the user named it, so a missing file names a path they know; empty keeps the inner one.
	Root string
	Log  *slog.Logger
}

// named words a repository error with the path the user knows: Root joined with the file inside it.
func (e Templates) named(file string, err error) error {
	path := filepath.Join(e.Root, filepath.FromSlash(file))
	if errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%s: does not exist", path)
	}
	if pe, ok := errors.AsType[*fs.PathError](err); ok {
		err = pe.Err
	}
	return fmt.Errorf("%s: %w", path, err)
}

// entry is one template of config.yaml; Extension and Output are the legacy path form.
type entry struct {
	Filename         string            `yaml:"filename"`
	Extension        string            `yaml:"extension"`
	Output           string            `yaml:"output"`
	SupportedSystems []string          `yaml:"supported-systems"`
	Supports         map[string]string `yaml:"supports"`
}

// Name is the format name.
func (Templates) Name() string { return "tinted" }

// Export renders every entry; output paths are relative to the repository root, and two renders writing one path fail.
func (e Templates) Export(t *palette.Theme) (map[string][]byte, error) {
	log := e.Log
	if log == nil {
		log = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	data, err := fs.ReadFile(e.Repo, "templates/config.yaml")
	if err != nil {
		return nil, fmt.Errorf("tinted: %w", e.named("templates/config.yaml", err))
	}
	var config map[string]entry
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	if err := dec.Decode(&config); err != nil {
		return nil, fmt.Errorf("tinted: templates/config.yaml: %w", err)
	}
	schemes := map[string][]Scheme{}
	out, writer := map[string][]byte{}, map[string]string{}
	for _, name := range slices.Sorted(maps.Keys(config)) {
		en := config[name]
		systems := en.SupportedSystems
		if systems == nil {
			systems = []string{systemBase16}
		}
		var body []byte
		for _, system := range systems {
			if system != systemBase16 && system != systemBase24 {
				log.Debug("tinted template skipped", "template", name, "system", system)
				continue
			}
			var err error
			if body == nil {
				if body, err = fs.ReadFile(e.Repo, "templates/"+name+".mustache"); err != nil {
					return nil, fmt.Errorf("tinted: %w", e.named("templates/"+name+".mustache", err))
				}
			}
			if schemes[system] == nil {
				if schemes[system], err = Schemes(t, system); err != nil {
					return nil, err
				}
			}
			for _, s := range schemes[system] {
				ctx := s.Context()
				path, err := e.path(name, en, s, ctx)
				if err != nil {
					return nil, err
				}
				if by, dup := writer[path]; dup {
					return nil, fmt.Errorf("tinted: templates %s and %s both write %s", by, name, path)
				}
				text, err := template.Mustache(string(body), ctx)
				if err != nil {
					return nil, fmt.Errorf("tinted: %s: %w", name, err)
				}
				writer[path], out[path] = name, []byte(text)
				log.Debug("tinted template rendered", "template", name, "system", system, "variant", s.Variant, "path", path)
			}
		}
	}
	return out, nil
}

// path renders the entry’s filename, else `<output>/<system>-<slug>.<extension>`; it must stay inside the repository.
func (Templates) path(name string, en entry, s Scheme, ctx map[string]any) (string, error) {
	path := en.Output + "/" + s.System + "-" + s.Slug() + "." + strings.TrimPrefix(en.Extension, ".")
	if en.Filename != "" {
		var err error
		if path, err = template.Mustache(en.Filename, ctx); err != nil {
			return "", fmt.Errorf("tinted: %s filename: %w", name, err)
		}
	}
	path = filepath.Clean(filepath.FromSlash(path))
	if !filepath.IsLocal(path) {
		return "", fmt.Errorf("tinted: %s writes %q, outside the output directory", name, path)
	}
	return filepath.ToSlash(path), nil
}
