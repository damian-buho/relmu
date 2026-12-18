// SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
//
// SPDX-License-Identifier: MIT OR Apache-2.0

package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/spf13/cobra"

	"kiota.ch/damian-buho/relmu/app/internal/i18n"
)

// entry is one glossary entry: its name, other spellings it is found by, and a plain-words definition.
type entry struct {
	Name       string   `json:"name"`
	Aliases    []string `json:"aliases,omitempty"`
	Definition string   `json:"definition"`
}

// glossary is every word relmu uses that a reader may not know, in the user’s language, sorted by name.
func glossary() []entry {
	terms := []entry{
		{"accent", nil, i18n.T("The palette’s signature colour: links, highlights, the cursor. A tag like any other.")},
		{"ANSI colours", []string{"ansi", "ansi16", "ansi256"}, i18n.T("The 16 colours terminals name black, red, green, yellow, blue, magenta, cyan and white, each with a bright twin. Programs like ls and git colour their output with them; ansi256 adds a fixed 240-colour grid.")},
		{apcaWord, []string{"lc", "apca lc"}, i18n.T("Accessible Perceptual Contrast Algorithm, a newer contrast measure tuned to how people read. Its score is Lc, from 0 to about 108; relmu prints its size, and --format json keeps the sign (negative for light text on dark). Lc 75 suits body text, 60 other text, 45 large or faint text.")},
		{"base16", []string{"base24", "tinted theming"}, i18n.T("A theme standard of 16 numbered colours (base00 … base0F) that hundreds of app templates read; base24 adds eight. relmu exports it and renders Tinted Theming template repositories.")},
		{"chroma", []string{"c", "colourfulness", "colorfulness", "saturation"}, i18n.T("How colourful a colour is: 0 is grey, higher is more vivid. The C of OKLCH; about 0.37 is the most a screen shows.")},
		{"colour model", []string{"color model", "model", "notation"}, i18n.T("A way to write a colour as numbers: hex, rgb(), hsl(), oklch() and many more. relmu color prints a colour in every model it knows, and reads each back.")},
		{"colour-vision deficiency", []string{"cvd", "colour blindness", "color blindness", "protan", "deutan", "tritan", "protanopia", "deuteranopia", "tritanopia"}, i18n.T("Seeing fewer colour differences than most people. Protan (red-weak), deutan (green-weak, the most common) and tritan (blue-weak). relmu simulates each (Machado 2009) and keeps status colours apart for all three.")},
		{"contrast ratio", []string{"wcag", "wcag 2", "ratio", "aa", "aaa"}, i18n.T("WCAG 2’s contrast measure, from 1:1 (same colour) to 21:1 (black on white). 4.5 is the usual floor for text (level AA), 7 the stricter one (AAA), 3 for large text and icons.")},
		{"ΔE", []string{"delta e", "de", "deltae", "δe", "ΔE00", "de00", "ciede2000", "distance"}, i18n.T("How different two colours look. relmu gives two: OKLab ΔE, where about 0.02 is just noticeable, and ΔE00 (CIEDE2000), where about 1 is just noticeable.")},
		{"Display P3", []string{"p3", "display-p3"}, i18n.T("A gamut about a quarter wider than sRGB, shown by most phones and recent laptops; its greens and reds go further.")},
		{"fallback", []string{"fallbacks"}, i18n.T("Where a tag no colour serves borrows its colour: info falls back to blue, then cyan, then accent. The vocabulary holds the chains.")},
		{"floor", []string{"floors"}, i18n.T("The two numbers that make a tier: a WCAG ratio and an APCA Lc. A variant may raise them (floors: in the palette) for higher contrast.")},
		{"gamut", []string{"in gamut", "out of gamut", "gamut mapping", "srgb gamut"}, i18n.T("The range of colours a screen or file format can show. A colour outside it is out of gamut; gamut mapping moves it to the nearest colour inside that looks alike (CSS Color 4’s method).")},
		{"gate", []string{"gates", "hard gate", "soft gate"}, i18n.T("A check build runs before it writes anything. A hard gate failing stops the build (exit 4); a soft gate is only reported.")},
		{"Hald CLUT", []string{"hald", "clut", "lut"}, i18n.T("An image that encodes a colour mapping. Photo and video tools (GIMP, darktable, ImageMagick, ffmpeg) apply it to recolour anything the same way.")},
		{"hex", []string{"hex colour", "hex color"}, i18n.T("A colour as #rrggbb: red, green and blue from 00 to ff. The most common way apps store colours.")},
		{"host config", []string{"config", "config.yaml"}, i18n.T("$XDG_CONFIG_HOME/relmu/config.yaml: which palette goes to which app file on this machine. It stays out of the palette, so palettes can be shared.")},
		{"hook", []string{"hooks"}, i18n.T("A command the host config runs after relmu apply changed a target’s file, such as one that tells the app to reload its theme. It sees every tag as RELMU_<TAG>_HEX.")},
		{"hue", []string{"h", "hue name", "hue names"}, i18n.T("Which colour family a colour is: red, orange, yellow, green … The H of OKLCH, an angle from 0 to 360. relmu names twelve hues.")},
		{"hue wheel", []string{"wheel", "wheel step", "h000"}, i18n.T("The 360° circle of hues cut into 24 steps of 15°, tagged h000, h015 … h345, for apps that ask for a hue by angle.")},
		{"kind", nil, i18n.T("Whether a variant is dark (light text on a dark background) or light. Apps that switch with the system read it.")},
		{"lightness", []string{"l", "luminance"}, i18n.T("How light a colour looks, from 0 % (black) to 100 % (white). The L of OKLCH; relmu fixes contrast by moving lightness only.")},
		{"Material", []string{"material you", "dynamic colour", "dynamic color"}, i18n.T("Google’s Material Design 3 colour system, which derives a whole scheme from one seed colour. relmu generate runs it.")},
		{"mix", []string{"color-mix", "mix()"}, i18n.T("Blending two colours: mix(a, b, 20) is 20 % of b in a. In a palette or with relmu mix; OKLab by default, as CSS color-mix() offers.")},
		{"named set", []string{"named sets", "set", "colour names", "color names"}, i18n.T("A list of colour names with their colours (CSS, X11, xkcd, ISCC–NBS, Tailwind …). relmu name finds the nearest entry of each.")},
		{"adjustment", []string{"adjustments", "nudge", "nudges"}, i18n.T("A change build makes to a colour so text stays readable: lighter or darker until it reaches its tier, or a little more colourful so two hues stay apart. The hue stays, so the colour keeps its character.")},
		{"OKLCH", []string{"oklab", "lch", "perceptual"}, i18n.T("A colour space where equal number steps look like equal steps: L lightness, C chroma, H hue. OKLab is the same space in x/y form. relmu keeps every colour in it.")},
		{"pack", []string{"packs"}, i18n.T("A directory of add-ons relmu finds by itself: extra app formats (targets), rule packs, named sets and palettes. A pack.yaml names it; relmu pack list shows what is found.")},
		{"text on background", []string{"pair", "pairs", "text on backgrounds"}, i18n.T("A text tag and the background it sits on, which must reach a tier together, such as fg on bg-selection: selected text stays readable. The vocabulary declares many; a palette may add its own under pairs.")},
		{"palette", nil, i18n.T("A relmu YAML file: named colours, and per variant which colour serves which tag. Build turns it into every app’s theme. relmu example shows four.")},
		{"rule pack", []string{"rule packs", "rules", "cel"}, i18n.T("A file of rules (in CEL, a small expression language) holding the tiers, floors and gates. One of yours replaces the built-in one of the same name.")},
		{"seed colour", []string{"seed", "seed color"}, i18n.T("The one colour relmu generate builds a whole palette from.")},
		{"serves", []string{"serve", "served"}, i18n.T("In a palette, the tags a colour fills beyond the one it is listed under: accent: {value: amber, serves: [yellow]} makes amber the yellow too. A framework variable is written css--<property>, the CSS custom property --<property>: css--pico-primary is --pico-primary.")},
		{"tone", []string{"tones", "soul", "souls"}, i18n.T("Two palette colours, normal and bright, whose lightness and chroma every generated hue copies. Missing hues then match the palette’s character: a soft accent gives soft reds and greens. Palettes once called it soul; relmu still reads that key, with a warning.")},
		{"status colours", []string{"status colors", "status", "status pair", "status pairs"}, i18n.T("Tags that carry opposite meanings, such as error, warning and success, or added and removed lines. relmu checks that people with each kind of colour blindness can still tell them apart.")},
		{"sRGB", []string{"srgb", "rgb"}, i18n.T("The standard colour space of screens and the web. Every hex colour is sRGB; most terminal and editor themes can hold nothing else.")},
		{"tag", []string{"tags", "role"}, i18n.T("A role a colour plays: bg (background), fg (text), accent, error, comment, red … Apps ask for tags, never for fixed colours, so one palette themes every app.")},
		{"target", []string{"targets", "format", "exporter"}, i18n.T("An app file relmu writes from a palette, such as a Konsole colour scheme or a VS Code theme. relmu convert --help lists every format.")},
		{"tier", []string{"tiers", tierBody, tierText, tierDim, tierLegible, tierCritical, tierStructural, tierSemantic, tierContextual, tierAmbient}, i18n.T("The least contrast a tag must keep on every background it sits on, as a WCAG ratio and an APCA score. For text: body 7:1 and Lc 75 (body text), text 4.5:1 and Lc 60, dim 3:1 and Lc 45 (faint text), legible 3:1 and Lc 30 (just legible). For code: critical 7:1 and Lc 75 (code that must stand out), structural 5.5:1 and Lc 65 (code structure), semantic 4.5:1 and Lc 60 (code meaning), contextual 3.5:1 and Lc 50 (code context), ambient 3:1 and Lc 38 (background detail), so comments may be fainter than keywords.")},
		{"variant", []string{"variants"}, i18n.T("One complete theme inside a palette, named freely: dark, light, high-contrast … Its kind says whether it is dark or light.")},
		{"vocabulary", nil, i18n.T("Every tag relmu knows, with its fallbacks, tier and the names editors use for it. Built in; --vocabulary replaces it.")},
	}
	slices.SortFunc(terms, func(a, b entry) int { return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
	return terms
}

// fold is a word as lookup compares it: lower case, hyphens and underscores as spaces.
func fold(word string) string {
	return strings.Join(strings.Fields(strings.NewReplacer("-", " ", "_", " ").Replace(strings.ToLower(word))), " ")
}

// lookup finds an entry by name or alias, ignoring case, hyphens and underscores.
func lookup(word string) (entry, bool) {
	w := fold(word)
	for _, t := range glossary() {
		if fold(t.Name) == w || slices.ContainsFunc(t.Aliases, func(a string) bool { return fold(a) == w }) {
			return t, true
		}
	}
	return entry{}, false
}

// printTerms writes each entry as a heading and its definition.
func (a *app) printTerms(terms []entry) error {
	if a.structured() {
		return a.printData(terms)
	}
	for i, t := range terms {
		if a.tsv() {
			fmt.Fprintln(a.stdout, t.Name+"\t"+t.Definition)
			continue
		}
		if i > 0 {
			fmt.Fprintln(a.stdout)
		}
		fmt.Fprintln(a.stdout, styleLabel.Render(t.Name))
		fmt.Fprintln(a.stdout, "  "+t.Definition)
	}
	return nil
}

func (a *app) glossaryCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "glossary [term]...",
		Short: i18n.T("Explain the colour and relmu words the help and reports use"),
		Long: i18n.T("Explain the colour and relmu words the help and reports use.") + "\n\n" +
			i18n.T("With no term, every entry. A term matches its name or another spelling (lc finds APCA, cvd finds colour-vision deficiency); relmu help <term> does the same."),
		Example: exampleLines(
			i18n.T("every entry"), "relmu glossary",
			i18n.T("what tier and tone mean"), "relmu glossary tier tone",
			i18n.T("the same through help, by another spelling"), "relmu help lc",
			i18n.T("every entry as JSON, for other tools"), "relmu glossary --format json"),
		Args: cobra.ArbitraryArgs,
		RunE: func(_ *cobra.Command, args []string) error {
			if len(args) == 0 {
				return a.printTerms(glossary())
			}
			var found []entry
			for _, w := range args {
				t, ok := lookup(w)
				a.log.Debug("glossary lookup", "word", w, "found", t.Name)
				if !ok {
					return a.unknownTerm(w)
				}
				found = append(found, t)
			}
			return a.printTerms(found)
		},
	}
}

// unknownTerm names the entries whose name or definition mention word, or points to the whole list.
func (a *app) unknownTerm(word string) error {
	w := strings.ToLower(word)
	var near []string
	for _, t := range glossary() {
		if strings.Contains(strings.ToLower(t.Name+" "+t.Definition), w) {
			near = append(near, t.Name)
		}
	}
	var nearby []string
	for _, t := range glossary() {
		if editDistance(fold(word), fold(t.Name)) <= 2 {
			nearby = append(nearby, t.Name)
		}
	}
	a.log.Debug("unknown term", "word", word, "mentioned", len(near), "close", nearby)
	if len(nearby) > 0 {
		return usageErr("The glossary has no entry %q. Did you mean %s?", word, strings.Join(nearby, ", "))
	}
	if len(near) > 0 {
		return usageErr("The glossary has no entry %q; these mention it: %s.", word, strings.Join(near, ", "))
	}
	return usageErr("The glossary has no entry %q.\nRun relmu glossary to see every entry.", word)
}

// glossaryMarkdown is docs/how-to/glossary.md: every entry under its own heading, so docs link to #<term>.
func glossaryMarkdown() string {
	var b strings.Builder
	b.WriteString("<!--\nSPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>\n\nSPDX-License-Identifier: MIT OR Apache-2.0\n-->\n\n")
	b.WriteString("# Glossary\n\n")
	b.WriteString("Words the relmu help, reports and docs use, in plain terms. The CLI prints the same entries: `relmu glossary [term]` or `relmu help <term>`.\n")
	for _, t := range glossary() {
		b.WriteString("\n## " + t.Name + "\n\n" + t.Definition + "\n")
		if len(t.Aliases) > 0 {
			b.WriteString("\nAlso: " + strings.Join(t.Aliases, ", ") + ".\n")
		}
	}
	return b.String()
}

// editDistance is the Levenshtein distance between two words, by rune.
func editDistance(x, y string) int {
	a, b := []rune(x), []rune(y)
	row := make([]int, len(b)+1)
	for j := range row {
		row[j] = j
	}
	for i := 1; i <= len(a); i++ {
		prev := row[0]
		row[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			prev, row[j] = row[j], min(row[j]+1, row[j-1]+1, prev+cost)
		}
	}
	return row[len(b)]
}
