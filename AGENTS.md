<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>

SPDX-License-Identifier: MIT OR Apache-2.0
-->

# damian-buho/relmu

Go colour library and CLI. No container image: the `projectfile/core` library shape plus the Go binary trait.

## Key facts

- Two modules, one `go.work`: the library `kiota.ch/damian-buho/relmu` at the root (tags `vX.Y.Z`) holds only the
  pure packages `color`, `gamut`, `contrast`, `scale`, `harmony`, `spectral`, `names`, `recolor`, which import only the standard
  library and log nothing, so its `go.mod` has no `require`; everything else is `kiota.ch/damian-buho/relmu/app` in
  `app/` (tags `app/vX.Y.Z`, CLI in `app/cmd/relmu`, cobra for flags). Paths below outside those eight packages, `docs/`
  and `schema/` are under `app/`. Run Go over both with the `work` pattern (`go test work`): `./...` stops at `app/`
- Releasing: tag `vX.Y.Z`, then set `app/go.mod`’s `require kiota.ch/damian-buho/relmu` to it, commit, tag
  `app/vX.Y.Z` (by hand); `app/go.mod` never carries a `replace`, which would break `go install …@latest`
- Licence `MIT OR Apache-2.0` everywhere; no GPL, AGPL or otherwise restricted dependency or copied code
- `spectral` embeds the CIE 1931 2° CMFs unmodified (`cie-xyz-1931-2deg.csv`, CC BY-SA 4.0, sidecar holds DOI and
  sha256; code stays MIT OR Apache-2.0) and Pointer’s 1980 table (`pointer-1980.csv`, `LicenseRef-Facts`). Locus and
  purple line span 380–780 nm (CIE 015), `Display` 380–750 nm; goldens are colour-science 0.4.6 (Ohno 2013 CCT,
  dominant wavelength to its whole nanometre)
- Named sets (`names`) are TSV files `name<TAB>CSS colour` whose `#` header carries `title`, `source` and the SPDX
  tags REUSE reads, so the licence lives once; `names/sets/` is rewritten by `.scripts/build-named-sets.py` from the
  pinned upstream packages its `source` lines name. `iscc-nbs` is Kelly 1958’s centroid notations, hand-transcribed
  in `.scripts/iscc-nbs-kelly-1958.tsv` (`LicenseRef-Facts`), converted by `.scripts/build-iscc-nbs.py` (run with `uv run
  --isolated --with colour-science==0.4.6 --with scipy python -I`; below Munsell value 1 it keeps value 1’s
  chromaticity) into `lab()` D50. A set id found twice (built in, user, pack) is an error
- Colour-vision simulation is `contrast.Simulate` over Machado 2009’s published matrices (`machado-2009.csv`,
  `LicenseRef-Facts`) on linear sRGB, interpolated between tenths. colour-science 0.4.6 extrapolates from the next two
  tenths instead, so in-between goldens blend its table by hand. CEL `cvd(colour, type[, severity])`; the `vision`
  rule pack gates every two tags of each vocabulary `status` group (hard: OKLab 0.02 and ΔE00 1 for every type) and
  hue pairs (soft). The report’s vision section and `preview`’s simulated sections (after `SimulatedMarker`) show it
- `color.Color` stores OKLCH; OKLab → sRGB uses Ottosson’s published matrices and sRGB → OKLab their exact float64
  inverse, so a round trip holds to 1e-12 and halves round up (`byte255`)
- `harmony` builds 24-step OKLCH/RYB wheels and seven schemes; RYB rotates the six Sugita–Takahashi anchors
  (doi:10.11371/tievciieej.5.2_110), so red complements green. Munsell is available only from a user or pack named set
  `munsell` with at least two entries in hue order; it is never bundled
- APCA is clean-room from the published formula; `apca-w3` (W3-only licence) is a black-box reference for
  test values, never a source to copy
- Goldens name their source: palette-lab `13f5252` for the colour model, contrast and clip; colorjs.io 0.6.1 for
  `Mix` and `MapCSS` (its matrices differ by ~1e-9, hence looser tolerances); apca-w3 0.1.9 for APCA
- Colour models are one registry, `color.Models` (`models.go`): each declares family, components (precision, percent
  reference, hue) and `To`/`From`, so `relmu color`, `--to`, `--format json` and `color.Parse` all read it; every printed
  notation parses back (`TestModels_EveryNotationParsesBack`), RYB excepted (Sugita–Takahashi is not reversible).
  `color/testdata/model-refs.tsv` holds pasted outputs of culori 4.0.2, culors 1.7.0 (dlab, dlch, xyb), palette 0.7.7
  (okhwb), hsluv 1.0.1, material-color-utilities 0.3.0, color-convert 3.1.0, colorjs.io 0.6.1 and colour-science 0.4.6
  (sRGB matrix derived from primaries), with per-model tolerances and `skipRefs` reasons; RGB spaces derive their matrices
  from primaries and white (`rgbspace.go`).
  A model with `SRGB: true` clamps per sRGB channel (`TestModels_SRGBMarksTheClampingOnes`), so every printer goes
  through `gamut.ForModel`, which shows such a model the `MapCSS` colour outside sRGB (passport notation `mapped`).
  HCT is Material’s model, so it converts through Material’s sRGB matrix and D65 white, never CSS Color 4’s
- `gamut.Spaces` are the checked gamuts sorted by xy triangle area (`Smallest` returns the first holding a colour);
  the spaces do not nest (Display P3 red lies outside Rec.2020, A98 is smaller than P3 yet holds greens P3 lacks), so
  membership is always tested per space, never inferred from order. CEL `inGamut` takes any of their names
- `gamut.MapInto(c, space)` is CSS Color 4 gamut mapping into any space (goldens colorjs.io 0.6.1 `toGamut`);
  `MapCSS` is its sRGB case. `passport.For` describes one colour (`schema/passport-v1.json`, test keeps it equal to the
  Go structs); `relmu color --format json` prints it and `relmu inspect` gives one per declared palette colour. Perception
  is measured on the sRGB-mapped colour; photon units derive from the printed wavelength. Press-profile fit waits for
  M8’s ICC engine
- Exporters declare the gamut their files show (`format.Gamuted`; `css`, `dtcg` Display P3; declared targets `gamut:`,
  inherited through `extends`); every other is sRGB. `build` resolves once per gamut (`palette.Options.Gamut`), the
  engine maps an out-of-gamut colour with `gamut.MapInto` before the gate and records it in `Variant.Mappings`; solver
  candidates keep palette-lab’s `ClipChroma` in sRGB and use `MapInto` in wider gamuts. `convert` is faithful
  and maps nothing
- `generate` (`relmu generate`) runs `github.com/Nadim147c/material/v3` (Apache-2.0) dynamic schemes for dark and
  light and maps scheme roles to tags; tones are their own palette colours. Its Celebi quantizer merges distant
  clusters (black and white into grey), so `Seed` takes Wu clusters and counts each pixel towards its nearest in
  OKLab before Material’s scorer (with its chroma filter on, as upstream defaults; the port leaves it off). Warning and success are searched per variant against the `vision` status gates and
  the tiers (`Variant.Meets`), never with a threshold in Go
- `generate.FromColors` (`relmu generate --from-colors`) keeps a colour set exactly and tags it by lightness and hue;
  palette colour names are `<hue|grey>-<L%>`, since a name equal to a tag (`yellow`) is shadowed by the variant tag
- `recolor` maps colours to a palette variant’s resolved colours (Gaussian-weighted OKLab mean or nearest, optional
  kept lightness), written here from the idea, never from lutgen-rs code; `Hald` lays a CLUT out red fastest, then
  green, then blue, which ImageMagick’s `-hald-clut` reads (checked 2026-12-10: no pixel off by more than 2 %)
- `relmu notices` prints `internal/notices/third-party-notices.txt`: every linked module’s LICENSE/COPYING/NOTICE
  files, then each embedded third-party data file (`embedded` in `gen`: sidecars and `names/sets/*.tsv` headers) and the
  `LICENSES/` text of every licence they name, dated `Copyright` lines dropped (they name relmu’s
  author), written by `go generate ./internal/notices` (`gen` reads and writes through `os.Root`); `TestModules_MatchTheBuild`
  fails when `go list -deps` differs, so a dependency bump reruns it
- CLI messages: English msgids in `internal/i18n/locale/relmu.pot`, rewritten by
  `go test ./cmd/relmu -run TestCatalog_PotMatchesSource -update`; every message has an `es.po` and `uk.po` entry and
  `TestCatalog_EveryLanguageComplete` fails on a missing one, a stale one or differing placeholders. A counted message
  is `count(n, one, many)`, a gettext plural (`msgid_plural`, `msgstr[N]`) whose form `i18n.Tn` picks by `pluralForm`
  (CLDR: es one/other, uk one/few/many; a new language adds its rule), and the PO header mirrors it for PO tools
- Exit codes 0 ok, 1 internal (bug URL; a panic writes `$XDG_STATE_HOME/relmu/crash-*.txt`), 2 usage, 3 unreadable
  colour, 4 below tier or unreachable ratio, 5 network, 6 missing or broken file (`badInput`), 7 would replace a file
  relmu did not write, 8 an `apply` hook failed or timed out, 130 Ctrl-C
- Whole-file writes (`build` targets, `convert --output`) go through `guard` (`written.go`): a file is relmu’s when its
  sha256 matches `$XDG_STATE_HOME/relmu/written.json` or the new content; any other needs a terminal `yes` or `--force`,
  and the check repeats under the file lock. Tests get a fresh `XDG_STATE_HOME` per `runCLI` unless they pass one
- `relmu apply` builds every host-config palette with targets (`buildPalette`, shared with `build` and `env`) and
  writes nothing unless all pass; `writeTargets` refuses two targets on one path unless both hold different `markers`
  regions. Hooks run only for targets whose files changed, in config order, each under `--hook-timeout`, with the
  target variant’s tags as `RELMU_<TAG>_HEX/_R/_G/_B` (`tagVars`, the same map `relmu env` prints)
- CLI output goes through `charm.land/lipgloss/v2` and one `colorprofile.Writer` per stream (`style.go`): labels use
  only the 16 ANSI colours, swatches are the one literal colour; `rawOut` carries JSON and exported files untouched.
  cobra prints nothing of its own: `help.go` owns help, flag, arity and unknown-command text, and `guard` wraps every
  command’s `Args` so a missing argument prompts on a terminal (bubbletea) or prints the concise help
- Help, colour and build output per colour profile and every usage error per language are goldens in
  `testdata/cli/goldens.txtar` (`go test ./cmd/relmu -run TestGoldens -update-golden`); every help `Example` runs as
  written (`TestHelpExamples_RunAsWritten`) on `testdata/ember.yaml` and `testdata/ember-dark.colorscheme`, never on the
  owner’s Deus palette
- Example palettes are `palette/examples/*.yaml` (embedded, `example:<name>` in every palette argument through
  `readInput`); `TestExamples_PassEveryGate` builds each and wants a dark and a light variant. Help words come from one
  table (`glossary.go`): `explains(cmd, terms…)` lists them under “Words used here”, `TestHelp_JargonIsExplained`
  fails when a command’s text uses a jargon word it does not explain, `docs/how-to/glossary.md` is generated
  (`TestGlossary_DocMatches -update`). Examples are `exampleLines(comment, command, …)`;
  `TestHelpExamples_CoverEveryFlag` wants every local flag in an example and a comment first
- Unset flags fill from `RELMU_<FLAG>` (`--verbose` also from a `DEBUG` list holding the word `relmu`), then `defaults:` of the project, user and `$XDG_CONFIG_DIRS` configs
  (`defaults.go`); a default naming no flag is an error
- `docs/USAGE.md` (and `docs/<lang>/USAGE.md`) is assembled from `docs/usage.d/`: `00-help.md` and `90-help-*.md` are
  `--help` captured from `dist/relmu` (`make build-binaries usage-capture pf-bridge-fragments-generate`; projectfile
  `subcommands` lists them, `usage-check` gates drift), `10`…`80` are hand-written with real output (rerun when output
  changes; `TestDocs_EmberExamples` pins the palette ones on `testdata/ember.yaml`). Only a fragment’s H1 is demoted,
  so its sections are `###`; help links `USAGE.md#relmu-<command>`, the hand-written section winning the anchor
- English prose spells `colour`, code `color` (`TestProse_SpellsColour` over `docs/how-to`, hand-written usage
  fragments, help msgids and projectfile `en:`; code, links, flags, `relmu color` and CSS/Adobe/Open Color pass)
- CEL is `cel.dev/cel-go` (the repo moved to `github.com/cel-expr/cel-go`; the old `github.com/google/cel-go` path is
  frozen); YAML is `go.yaml.in/yaml/v3`, strict (`KnownFields`) everywhere
- Generated hue pairs failing a `hues` gate marked `solve: chroma` (only `distinctness`: OKLab 0.02 and ΔE00 1) get
  the least chroma that parts them (`palette/spread.go`, 0.001 steps, after the contrast fix, refixed after); declared
  colours and `Faithful` never move. The `vision` hue gate stays report-only: chroma cannot part dichromat confusions
- Contrast floors, surfaces and distinctness are CEL rule packs in `rules/packs/`, never thresholds in Go; the gate
  reads metrics as `m.<name>` and the floor row as `floor.<column>`, declared per pack so typos fail at load.
  `relmu contrast` reads its tiers from the packs’ `floors`; `TestTiersPack_MatchesContrastTiers` keeps library
  `contrast.Tiers` equal to the pack
- `palette` is the engine palette-lab proved: explicit server, then fallback chain, raw value cached before solving,
  solver scanning L in 1/400 steps; pick order changes only the adjustment order, never a colour
  (`TestPick_PairOrderNeverChangesAColour`). Parity with palette-lab no longer matters: relmu’s own goldens pin output
- A text-on-background pair never moves a colour the palette declares (`Variant.declared`): a fallback or generated
  text moves; a declared text keeps its colour and a hard pair moves its background instead when that is a fallback
  (`fixBehind`); soft pairs never move a background. A pair still failing gets `fix` in the report: the side needing
  the smaller lightness move and a colour that passes (`TestPick_DeclaredTextNeverMovesForAPair`)
- Exporters live in `format/<name>`, registered in `format/builtin`; each pins Deus (`testdata/deus.yaml`, embedded
  vocabulary, `deustest.Theme`) in `testdata/<name>/` (`go test ./format/<name> -update`). dircolors reads its
  database through `Exporter.Database`; tests pin uutils 0.10.0’s (`testdata/dircolors/`)
- Hue names and wheel steps are carried tags (report, wheel resolution); generation fills every name not explicitly
  served, so `error` never silently becomes `red`
- A palette serves a framework variable as `css--<property>`, the CSS custom property `--<property>`
  (`css--pico-primary`); a serves name must be a vocabulary tag, a colour the variant declares, its `faint-` twin or
  such a variable, else it is an error. `Variant.Tags` is the theme’s tags plus what its colours serve, so `.colors`,
  reports, `env` and hooks see them; the `css` exporter writes a framework tag as its property, unprefixed
- `schema/*.json` are published; each has a test that its properties equal the Go struct’s `yaml` tags
- Importers live in `format/<name>` (in `import.go` beside an exporter), build through `format.NewPalette` from a
  slot table, claim suffixes (longest wins) and implement `Sniff` when they share one (`.json`). One with an exporter
  must round-trip byte for byte through `convert`, which resolves with `palette.Options.Faithful` (no adjustments).
  `NewPalette` stores hex only when hex holds the colour exactly, else canonical `oklch()`, so no import clips or rounds
- Exporter options: an exporter implementing `format.Configurable` takes host-config `options` and `convert --option`;
  `format.Configure` refuses any option for one that does not. `css` takes `prefix`
- `css` and `dtcg` print the canonical `oklch()` precision and derive every sRGB hex from that printed value, so a
  re-import re-exports byte for byte; their goldens (`testdata/css`, `testdata/dtcg`) are Deus under the embedded
  vocabulary (`deustest.Theme`), rewritten with `go test ./format/<name> -update`. CSS custom properties are not
  validated at parse, so the sRGB fallback lives in `@supports not (color: oklch(0% 0 0))`, never as a second declaration
- Third-party fixtures and bundled data record source and licence in a `.license` sidecar: Tinted Theming schemes
  (MIT), OpenCode themes (MIT), IntelliJ’s `DefaultColorSchemesManager.xml` (Apache-2.0, embedded as JetBrains parents)
- Colour filters (`hex`, `rgba`, `lighten`, …) are one table, `template.Filters`, shared by text/template and Mustache
  (parameterless ones as `{{tag.hex}}` fields); Mustache is `github.com/cbroglie/mustache` with partials refused, so a
  template never reads a file
- `base16.Templates` renders Tinted Theming template repositories (`convert --templates`); its golden is
  `testdata/tinted-terminal/catppuccin-mocha.txtar` (tinted-terminal `04fabf3`: templates plus the builder’s own
  renders), which every base16 and base24 template must match byte for byte
- Declared targets (`format/declarative`, `schema/target-v1.json`) load from `$XDG_CONFIG_HOME/relmu/targets/*.yaml` or
  `--targets` and join the registry as exporters; a name clashing with a built-in format is a usage error. Templates
  resolve beside the declaring file and must stay inside the directory; `.mustache` picks Mustache, else text/template.
  Declared Mustache is strict (`template.MustacheStrict` walks the tag tree; the Tinted runner keeps spec-empty misses);
  the name `relmu` is reserved. A host-config target rendering several files writes them under `output` as a directory
- Packs (`pack`, `schema/pack-v1.json`) are directories with a `pack.yaml` (`version: 1`, like every other file;
  a pack has no version of its own) under `$XDG_CONFIG_HOME/relmu/packs`, `$XDG_DATA_HOME/relmu/packs` and the project’s `.relmu/packs`; a pack
  name, declared target or user rule pack found in two places is an error naming both. The project root is the nearest
  ancestor holding `.relmu/`. `targets/` of every directory load as one set (`declarative.LoadDirs`, so `extends`
  crosses packs); `rules/` joins beside `--rules`; `palettes/` resolve as `pack:<pack>/<palette>` in `build` and
  host-config paths; `names/` holds named sets beside `$XDG_DATA_HOME/relmu/names`. `relmu pack check` loads all of
  it. `RELMU_NO_PACKS` turns packs off
- Terminals (`alacritty`, `foot`, `ghostty`, `kitty`, `warp`, `wezterm`, `windows-terminal`) share one package,
  `format/terminal`: `table.json` maps each terminal’s key paths to tags (third field `optional`: written only when the
  variant serves the tag; `import`: read, never written, as Warp gradient starts), one engine exports and imports, and each syntax adds only a writer and a reader. TOML is
  read with `github.com/pelletier/go-toml/v2` and written by hand. Goldens are Deus under the embedded vocabulary in
  `testdata/terminal/<format>/` (`go test ./format/terminal -update`); every format round-trips byte for byte.
  `base16` sniffs, so `.yaml` reaches `warp`; the declared-target example is `fuzzel`, as `kitty` is built in
- Swatches (`gpl`, `aco`) share `format/swatch`: one file per variant, one swatch per tag, 8-bit sRGB (ACO ×257 so a
  read-back is exact); a file with `bg` and `fg` swatches imports by name, any other through `generate.FromColors`
  with no rule packs (no status search), swatch names slugged into colour names unless one equals a tag. Goldens `testdata/swatch/` (`-update`); the `.gpl` loads in GIMP 3.2.2
- Desktop formats (`kde`, `gtk3`, `gtk4`, `qt`, `hyprland`, `waybar`) are declared targets embedded in
  `format/desktop/targets/` and loaded through `declarative.LoadDirs`, so a new text format needs a YAML and a template,
  no Go. Goldens `testdata/desktop/` (`-update`); checked 2026-12-10 with GTK 3 and GTK 4 CSS providers, Hyprland
  0.54.3 `--verify-config` and `kreadconfig6`; qt6ct only against upstream’s `darker.conf` layout
- `term-svg` (`format/termsvg`) replays the committed ANSI sessions in `format/termsvg/scenes/*.ansi` (recorded by
  `.scripts/capture-term-scenes.sh` from real uutils `ls` and git runs in a pinned throwaway repo, byte-reproducible)
  as one SVG window per variant; each space-free word is its own `<text>` at its column, since Chromium collapses
  spaces inside SVG text. Goldens `testdata/term-svg/` and the copies in `docs/images/` are Deus, rewritten together
  with `go test ./format/termsvg -update`
- `wallpaper` (`format/wallpaper`) draws SVG wallpapers (`ridges`, `bands`) seeded by FNV of palette and variant name
  (SplitMix64), so output is deterministic; hues are the theme vocabulary’s (`Theme.HueNames`); goldens `testdata/wallpaper/` are Deus at 1920×1080 per style (`-update`)
- Editors (`helix`, `neovim`, `sublime`, `vim`, `zed`) share `format/editor`: `table.json` holds each editor’s UI and
  classic groups, the ANSI order and the font style per tag (keyword bold; comment, doc-comment, constant italic);
  Neovim Tree-sitter and `@lsp.type.*` groups and Sublime/VS Code TextMate scopes come from the theme’s vocabulary roles
  (`Theme.Roles`), never from a copy. The `vscode` exporter sits beside its importer and round-trips byte for byte.
  Goldens are Deus in `testdata/editor/<format>/` and `testdata/vscode/` (`-update`); Zed keys follow
  `https://zed.dev/schema/themes/v0.2.0.json`, Helix keys `book/src/themes.md`
