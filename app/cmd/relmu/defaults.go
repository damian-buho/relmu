// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"kiota.ch/damian-buho/relmu/app/hostconfig"
	"kiota.ch/damian-buho/relmu/app/internal/i18n"
	"kiota.ch/damian-buho/relmu/app/pack"
)

// defaultsSource is one place a flag default can come from, in precedence order.
type defaultsSource struct {
	name   string
	lookup func(flag string) (string, bool)
}

// configFiles are the project, user and system configs whose `defaults:` fill unset flags, in precedence order.
func (a *app) configFiles() []string {
	files := []string{}
	if wd, err := os.Getwd(); err == nil {
		if root := pack.Project(wd); root != wd || isDir(filepath.Join(wd, ".relmu")) {
			files = append(files, filepath.Join(root, ".relmu", "config.yaml"))
		}
	}
	files = append(files, hostconfig.DefaultPath(a.getenv))
	system := a.getenv("XDG_CONFIG_DIRS")
	if system == "" {
		system = "/etc/xdg"
	}
	for _, dir := range filepath.SplitList(system) {
		files = append(files, filepath.Join(dir, "relmu", "config.yaml"))
	}
	return files
}

func isDir(path string) bool {
	st, err := os.Stat(path)
	return err == nil && st.IsDir()
}

// envName is the RELMU_<FLAG> variable of a flag: dashes become underscores.
func envName(flag string) string {
	return "RELMU_" + strings.ToUpper(strings.ReplaceAll(flag, "-", "_"))
}

// debugNamesRelmu reports whether a comma- or space-separated DEBUG list holds the word relmu.
func debugNamesRelmu(v string) bool {
	return slices.Contains(strings.FieldsFunc(v, func(r rune) bool { return r == ',' || unicode.IsSpace(r) }), "relmu")
}

// applyDefaults fills every flag left unset on the command line from RELMU_<FLAG>, then the config files’ defaults.
func (a *app) applyDefaults(cmd *cobra.Command) error {
	sources := []defaultsSource{{"RELMU_<FLAG>", func(f string) (string, bool) {
		v := a.getenv(envName(f))
		return v, v != ""
	}}, {"DEBUG", func(f string) (string, bool) {
		return "true", f == "verbose" && debugNamesRelmu(a.getenv("DEBUG"))
	}}}
	for _, file := range a.configFiles() {
		cfg, err := hostconfig.Load(file, a.getenv)
		if err != nil {
			return badInput(err)
		}
		a.log.Debug("config read", "file", file, "defaults", len(cfg.Defaults))
		for name := range cfg.Defaults {
			if !hasFlag(cmd.Root(), name) {
				return badInput(fmt.Errorf("%s", i18n.Tf("%s: defaults names --%s, which no relmu command has.", file, name)))
			}
		}
		sources = append(sources, defaultsSource{file, func(f string) (string, bool) {
			v, ok := cfg.Defaults[f]
			return v, ok
		}})
	}
	var err error
	cmd.Flags().VisitAll(func(f *pflag.Flag) {
		if err != nil || f.Changed || f.Name == helpName || f.Name == "version" {
			return
		}
		for _, s := range sources {
			v, ok := s.lookup(f.Name)
			if !ok {
				continue
			}
			if setErr := cmd.Flags().Set(f.Name, v); setErr != nil {
				name := s.name
				if name == "RELMU_<FLAG>" {
					name = envName(f.Name)
				}
				err = usageErr("%s sets --%s to %q, which it can’t take.", name, f.Name, v)
				return
			}
			a.log.Debug("flag default", "flag", f.Name, "value", v, "source", s.name)
			return
		}
	})
	return err
}

// hasFlag reports whether c or any command under it has the long flag name.
func hasFlag(c *cobra.Command, name string) bool {
	if c.Flags().Lookup(name) != nil || c.PersistentFlags().Lookup(name) != nil {
		return true
	}
	for _, sub := range c.Commands() {
		if hasFlag(sub, name) {
			return true
		}
	}
	return false
}
