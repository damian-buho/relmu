// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/spf13/cobra"
	"go.yaml.in/yaml/v3"

	"kiota.ch/damian-buho/relmu/app/format"
	"kiota.ch/damian-buho/relmu/app/format/base16"
	"kiota.ch/damian-buho/relmu/app/format/builtin"
	"kiota.ch/damian-buho/relmu/app/internal/i18n"
	"kiota.ch/damian-buho/relmu/app/pack"
	"kiota.ch/damian-buho/relmu/app/palette"
	"kiota.ch/damian-buho/relmu/app/palette/examples"
	"kiota.ch/damian-buho/relmu/app/palette/vocabulary"
	"kiota.ch/damian-buho/relmu/app/template"
)

// relmuFormat is the --to name of relmu’s own palette YAML.
const relmuFormat = "relmu"

func (a *app) convertCmd() *cobra.Command {
	var from, to, templates, outDir, vocabPath, rulesDir, targetsDir string
	var options map[string]string
	var force bool
	cmd := &cobra.Command{
		Use:   "convert <theme-file>",
		Short: i18n.T("Convert an app’s theme to another format, colour for colour"),
		Long: i18n.T("Convert an app’s theme to another format, colour for colour.") + "\n\n" +
			i18n.T("A format is one app’s theme file (konsole, kitty, vscode …); the list below marks the ones relmu also reads. --to relmu turns any theme into a palette you can edit, check and build.") + "\n\n" +
			i18n.T("Imports the file in the format its suffix names (or --from), keeps every colour as declared and exports it with --to; --to relmu writes a relmu palette. One output file goes to stdout; a format writing several needs --output, else convert stops with a usage error naming them before it writes anything. Colours below their tier are counted on stderr and never change the exit code; an exporter that refuses a colour exits 4. Use - with --from to read stdin.") + "\n\n" +
			i18n.T("A relmu palette (a .yaml palette, example:<name>, pack:<pack>/<palette> or --from relmu) is resolved as build does, adjustments included, so the files equal what build writes.") + "\n\n" +
			i18n.T("--templates renders a Tinted Theming template repository instead of --to: every base16 and base24 template, each file at its own path under --output."),
		Example: exampleLines(
			i18n.T("a Konsole scheme as an OpenCode theme, on stdout"), "relmu convert ember-dark.colorscheme --to opencode",
			i18n.T("any theme as a relmu palette to edit and build"), "relmu convert ember-dark.colorscheme --to relmu > ember-copy.yaml",
			i18n.T("an example palette as kitty themes, one per variant"), "relmu convert example:dusk --to kitty --output out/",
			i18n.T("from a pipe, naming the input format"), "relmu convert --from konsole --to jetbrains --output out/ - < ember-dark.colorscheme",
			i18n.T("CSS custom properties with your own prefix"), "relmu convert ember-dark.colorscheme --to css --option prefix=ember",
			i18n.T("into a directory, replacing files from an earlier run"), "relmu convert ember-dark.colorscheme --to kitty --output out/ --force",
			i18n.T("every base16 template of a Tinted Theming checkout"), "relmu convert ember-dark.colorscheme --templates ~/src/tinted-terminal --output out/",
			i18n.T("with your own targets, rule packs and vocabulary"), "relmu convert ember-dark.colorscheme --to kitty --targets targets/ --rules rules/ --vocabulary vocabulary.yaml"),
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			reg, err := a.registry(targetsDir)
			if err != nil {
				return err
			}
			if (to == "") == (templates == "") {
				return usageErr("Name exactly one of --to and --templates.")
			}
			if templates != "" && toStdout(outDir) {
				return usageErr("--templates writes one file per template; name a directory with --output.")
			}
			source, p, origin, err := a.importFile(reg, args[0], from, vocabPath)
			if err != nil {
				return err
			}
			var theme *palette.Theme
			var files map[string][]byte
			err = a.work(cmd.Context(), i18n.Tf("converting %s…", origin), func() error {
				opt, err := a.engine(vocabPath, rulesDir)
				if err != nil {
					return err
				}
				opt.Faithful = source != relmuFormat
				if theme, err = palette.Resolve(p, opt); err != nil {
					return badInput(fmt.Errorf("%s: %w", origin, err))
				}
				files, err = a.convertTo(reg, to, templates, options, p, theme)
				return err
			})
			if err != nil {
				return a.belowTierReason(err)
			}
			a.log.Debug("converted", "input", origin, "from", source, "to", to, "templates", templates, "files", len(files), "output", outDir)
			if toStdout(outDir) && len(files) != 1 {
				return usageErr("%s writes %d files (%s); name a directory with --output.", to, len(files), strings.Join(slices.Sorted(maps.Keys(files)), ", "))
			}
			if err := a.writeConverted(files, outDir, force); err != nil {
				return err
			}
			return a.convertFailures(theme, p, args[0], source == relmuFormat)
		},
	}
	cmd.Flags().StringVar(&from, "from", "", i18n.T("input `format` (default: the one claiming the file suffix)"))
	cmd.Flags().Var(&onceString{value: &to}, "to", i18n.T("output `format`, or relmu for a palette"))
	cmd.Flags().StringToStringVar(&options, "option", nil, i18n.T("format option as `key=value`, such as prefix=ember for css (repeatable)"))
	cmd.Flags().StringVar(&templates, "templates", "", i18n.T("Tinted Theming template `directory` to render instead of --to (base16 and base24 templates)"))
	cmd.Flags().StringVarP(&outDir, "output", "o", "", i18n.T("`directory` to write the output files into, or the `file` (a path with a suffix) for a one-file format; - or none is stdout"))
	cmd.Flags().BoolVarP(&force, "force", "f", false, i18n.T("replace output files relmu did not write, without asking"))
	cmd.Flags().StringVar(&vocabPath, "vocabulary", "", i18n.T("vocabulary `file` instead of the embedded one"))
	cmd.Flags().StringVar(&rulesDir, "rules", "", i18n.T("rule pack `directory` (default $XDG_CONFIG_HOME/relmu/rules)"))
	cmd.Flags().StringVar(&targetsDir, "targets", "", i18n.T("declared target `directory` (default $XDG_CONFIG_HOME/relmu/targets)"))
	cmd.Long += "\n\n" + formatList(a)
	return explains(common(cmd, "from", "to", "output"), "tier", "target", "base16", "palette", "rule pack", "vocabulary", "pack", "adjustment")
}

// importFile reads a theme file (or stdin with --from) through its importer; a theme naming nothing is named after its file.
func (a *app) importFile(reg *format.Registry, input, from, vocabPath string) (string, *palette.Palette, string, error) {
	if input == "-" && from == "" {
		return "", nil, "", usageErr("Reading stdin needs --from <format>.")
	}
	file, err := a.palettePath(input)
	if err != nil {
		return "", nil, "", err
	}
	data, origin, err := a.readInput(file)
	if err != nil {
		return "", nil, "", err
	}
	if p, ok, err := a.relmuPalette(input, from, data, origin); ok {
		return relmuFormat, p, origin, err
	}
	im, err := a.importer(reg, input, from, data)
	if err != nil {
		return "", nil, "", err
	}
	if v, ok := im.(format.Vocabularied); ok && vocabPath != "" {
		vocab, err := vocabulary.Load(vocabPath)
		if err != nil {
			return "", nil, "", badInput(err)
		}
		im = v.WithVocabulary(vocab)
		a.log.Debug("importer vocabulary", "format", im.Name(), "vocabulary", vocabPath)
	}
	if l, ok := im.(format.Located); ok && input != "-" {
		im = l.WithDir(filepath.Dir(input))
		a.log.Debug("importer directory", "format", im.Name(), "dir", filepath.Dir(input))
	}
	p, err := im.Import(data)
	if err != nil {
		return "", nil, "", badInput(fmt.Errorf("%s: %w", origin, err))
	}
	if p.Name == "" {
		p.Name = strings.TrimSuffix(filepath.Base(origin), filepath.Ext(origin))
		a.log.Debug("theme names nothing, named after its file", "input", origin, "name", p.Name)
	}
	return im.Name(), p, origin, nil
}

// relmuPalette parses a relmu palette: --from relmu, an example: or pack: reference, or a .yaml file that is one.
func (a *app) relmuPalette(input, from string, data []byte, origin string) (*palette.Palette, bool, error) {
	ref := strings.HasPrefix(input, examples.Scheme) || strings.HasPrefix(input, pack.Scheme)
	yamlFile := from == "" && slices.Contains([]string{".yaml", ".yml"}, strings.ToLower(filepath.Ext(input)))
	if from != relmuFormat && !ref && !yamlFile {
		return nil, false, nil
	}
	p, err := a.parsePalette(data, origin)
	a.log.Debug("relmu palette", "input", input, "from", from, "ref", ref, "yaml", yamlFile, "error", err)
	if err != nil && yamlFile && !ref {
		return nil, false, nil
	}
	if err != nil {
		return nil, true, badInput(err)
	}
	return p, true, nil
}

// importer picks the --from format, else the one claiming the input’s suffix and content.
func (a *app) importer(reg *format.Registry, input, from string, data []byte) (format.Importer, error) {
	var im format.Importer
	var err error
	if from != "" {
		im, err = reg.Importer(from)
	} else {
		im, err = reg.ImporterFor(input, data)
	}
	if err != nil {
		a.log.Debug("no importer", "input", input, "from", from, "error", err)
		if from != "" {
			return nil, usageErr("relmu reads no format %q.\nRun relmu convert --help for every format.", from)
		}
		return nil, usageErr("No format claims %s; name it with --from <format>.\nRun relmu convert --help for every format.", input)
	}
	a.log.Debug("importer", "input", input, "from", from, "format", im.Name())
	return im, nil
}

// convertTo renders the palette as relmu YAML, the theme through a template repository or through an exporter.
func (a *app) convertTo(reg *format.Registry, to, templates string, options map[string]string, p *palette.Palette, theme *palette.Theme) (map[string][]byte, error) {
	if templates != "" {
		if len(options) > 0 {
			return nil, usageErr("--option applies to --to, not --templates.")
		}
		a.log.Debug("rendering template repository", "templates", templates)
		files, err := base16.Templates{Repo: os.DirFS(templates), Root: templates, Log: a.log}.Export(theme)
		if err != nil {
			return nil, badInput(err)
		}
		return files, nil
	}
	if to == relmuFormat {
		var out bytes.Buffer
		enc := yaml.NewEncoder(&out)
		enc.SetIndent(2)
		err := errors.Join(enc.Encode(p), enc.Close())
		return map[string][]byte{template.Slug(p.Name) + ".yaml": out.Bytes()}, err
	}
	e, err := reg.Exporter(to)
	if err != nil {
		return nil, usageErr("relmu writes no format %q.\nRun relmu convert --help for every format.", to)
	}
	if e, err = format.Configure(e, options); err != nil {
		return nil, &exitError{code: exitUsage, err: err}
	}
	files, err := e.Export(theme)
	if errors.Is(err, format.ErrBelowTier) {
		return nil, &exitError{code: exitBelowTier, err: err}
	}
	if ue, ok := errors.AsType[format.UsageError](err); ok {
		return nil, &exitError{code: exitUsage, err: ue}
	}
	return files, err
}

// belowTierReason prints an exporter refusal, which exitCode keeps silent, unless --quiet; it returns err unchanged.
func (a *app) belowTierReason(err error) error {
	if errors.Is(err, format.ErrBelowTier) && !a.quiet {
		a.diagnose(labelError(), err.Error())
	}
	return err
}

// convertFailures counts on stderr the colours below their tier and names the command that shows them; it never fails the run.
func (a *app) convertFailures(theme *palette.Theme, p *palette.Palette, input string, isPalette bool) error {
	for _, v := range theme.Variants {
		if err := v.PickAll(v.Tags()); err != nil {
			return err
		}
	}
	report, err := theme.Report()
	if err != nil {
		return err
	}
	a.log.Debug("convert check", "name", theme.Name, "failures", report.Failures)
	if a.quiet || report.Failures == 0 {
		return nil
	}
	if input == "-" {
		input = "<file>"
	}
	held := map[string]bool{}
	heldTags(held, p)
	if !isPalette && len(missed(held, report)) == 0 {
		fmt.Fprintln(a.stderr, count(report.Failures, "%d colour stays below its tier in this theme, on tags the file does not write.", "%d colours stay below their tier in this theme, on tags the file does not write."))
		return nil
	}
	show := "relmu fix " + input
	if isPalette {
		show = "relmu build " + input
	}
	fmt.Fprintln(a.stderr, count(report.Failures, "%d colour stays below its tier in this theme; ", "%d colours stay below their tier in this theme; ")+i18n.Tf("%s shows which.", show))
	return nil
}

// toStdout says whether the --output value means stdout.
func toStdout(dir string) bool { return dir == "" || dir == "-" || dir == "none" }

// isText says whether data prints safely on a terminal: valid UTF-8 with no NUL.
func isText(data []byte) bool {
	return utf8.Valid(data) && !bytes.ContainsRune(data, 0)
}

// writeConverted prints a single file to stdout, or writes every file into dir at its relative path.
func (a *app) writeConverted(files map[string][]byte, dir string, force bool) error {
	if toStdout(dir) {
		for name, data := range files {
			if a.terminal(a.stdout.Forward) && !isText(data) {
				return usageErr("Can’t print %s to a terminal: it is binary. Name a directory with --output, or redirect stdout to a file.", name)
			}
			_, err := a.rawOut.Write(data)
			return err
		}
	}
	paths := map[string][]byte{}
	// One file and a path with a suffix (or an existing file) writes exactly that path, as every user tries.
	if len(files) == 1 && !strings.HasSuffix(dir, string(filepath.Separator)) {
		st, statErr := os.Stat(dir)
		if (statErr == nil && !st.IsDir()) || (statErr != nil && filepath.Ext(dir) != "") {
			for _, data := range files {
				paths[dir] = data
			}
		}
	}
	if len(paths) == 0 {
		for name, data := range files {
			if !filepath.IsLocal(filepath.FromSlash(name)) {
				return usageErr("output %q leaves %s", name, dir)
			}
			paths[filepath.Join(dir, filepath.FromSlash(name))] = data
		}
	}
	g, err := a.loadGuard()
	if err != nil {
		return err
	}
	if err := a.approve(a.ctx, g, paths, force, false); err != nil {
		return err
	}
	for _, path := range slices.Sorted(maps.Keys(paths)) {
		if a.ctx.Err() != nil {
			return interrupted()
		}
		changed, err := updateFile(path, true, false, func(old []byte) ([]byte, error) { return g.replace(path, old, paths[path]) })
		if err != nil {
			return err
		}
		a.log.Debug("convert output", "file", path, "changed", changed)
		if !a.quiet {
			fmt.Fprintln(a.stderr, i18n.Tf("wrote %s", path))
		}
	}
	return a.record(paths)
}

// formatList names every built-in format, one per line, marking those relmu also reads and naming the apps each themes.
func formatList(a *app) string {
	reg, err := builtin.Registry(a.log)
	if err != nil {
		return ""
	}
	titles := map[string][]string{}
	for _, app := range format.AppsOf(reg) {
		titles[app.Format] = append(titles[app.Format], app.Title)
	}
	type row struct{ name, apps string }
	var rows []row
	for _, name := range reg.ExporterNames() {
		mark := ""
		if _, err := reg.Importer(name); err == nil {
			mark = " ←"
		}
		rows = append(rows, row{name + mark, strings.Join(titles[name], ", ")})
	}
	for _, name := range reg.ImporterNames() {
		if _, err := reg.Exporter(name); err != nil {
			rows = append(rows, row{name + " ←", i18n.T("(read only)")})
		}
	}
	width := 0
	for _, r := range rows {
		width = max(width, utf8.RuneCountInString(r.name))
	}
	lines := []string{i18n.T("Formats (← also read by --from), with the apps relmu use themes through them:")}
	for _, r := range rows {
		lines = append(lines, strings.TrimRight("  "+r.name+strings.Repeat(" ", width-utf8.RuneCountInString(r.name)+2)+r.apps, " "))
	}
	return strings.Join(lines, "\n")
}
