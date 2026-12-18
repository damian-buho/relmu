<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>

SPDX-License-Identifier: MIT OR Apache-2.0
-->

# Glossary

Words the relmu help, reports and docs use, in plain terms. The CLI prints the same entries: `relmu glossary [term]` or `relmu help <term>`.

## accent

The palette’s signature colour: links, highlights, the cursor. A tag like any other.

## adjustment

A change build makes to a colour so text stays readable: lighter or darker until it reaches its tier, or a little more colourful so two hues stay apart. The hue stays, so the colour keeps its character.

Also: adjustments, nudge, nudges.

## ANSI colours

The 16 colours terminals name black, red, green, yellow, blue, magenta, cyan and white, each with a bright twin. Programs like ls and git colour their output with them; ansi256 adds a fixed 240-colour grid.

Also: ansi, ansi16, ansi256.

## APCA

Accessible Perceptual Contrast Algorithm, a newer contrast measure tuned to how people read. Its score is Lc, from 0 to about 108; relmu prints its size, and --format json keeps the sign (negative for light text on dark). Lc 75 suits body text, 60 other text, 45 large or faint text.

Also: lc, apca lc.

## base16

A theme standard of 16 numbered colours (base00 … base0F) that hundreds of app templates read; base24 adds eight. relmu exports it and renders Tinted Theming template repositories.

Also: base24, tinted theming.

## chroma

How colourful a colour is: 0 is grey, higher is more vivid. The C of OKLCH; about 0.37 is the most a screen shows.

Also: c, colourfulness, colorfulness, saturation.

## colour model

A way to write a colour as numbers: hex, rgb(), hsl(), oklch() and many more. relmu color prints a colour in every model it knows, and reads each back.

Also: color model, model, notation.

## colour-vision deficiency

Seeing fewer colour differences than most people. Protan (red-weak), deutan (green-weak, the most common) and tritan (blue-weak). relmu simulates each (Machado 2009) and keeps status colours apart for all three.

Also: cvd, colour blindness, color blindness, protan, deutan, tritan, protanopia, deuteranopia, tritanopia.

## contrast ratio

WCAG 2’s contrast measure, from 1:1 (same colour) to 21:1 (black on white). 4.5 is the usual floor for text (level AA), 7 the stricter one (AAA), 3 for large text and icons.

Also: wcag, wcag 2, ratio, aa, aaa.

## Display P3

A gamut about a quarter wider than sRGB, shown by most phones and recent laptops; its greens and reds go further.

Also: p3, display-p3.

## fallback

Where a tag no colour serves borrows its colour: info falls back to blue, then cyan, then accent. The vocabulary holds the chains.

Also: fallbacks.

## floor

The two numbers that make a tier: a WCAG ratio and an APCA Lc. A variant may raise them (floors: in the palette) for higher contrast.

Also: floors.

## gamut

The range of colours a screen or file format can show. A colour outside it is out of gamut; gamut mapping moves it to the nearest colour inside that looks alike (CSS Color 4’s method).

Also: in gamut, out of gamut, gamut mapping, srgb gamut.

## gate

A check build runs before it writes anything. A hard gate failing stops the build (exit 4); a soft gate is only reported.

Also: gates, hard gate, soft gate.

## Hald CLUT

An image that encodes a colour mapping. Photo and video tools (GIMP, darktable, ImageMagick, ffmpeg) apply it to recolour anything the same way.

Also: hald, clut, lut.

## hex

A colour as #rrggbb: red, green and blue from 00 to ff. The most common way apps store colours.

Also: hex colour, hex color.

## hook

A command the host config runs after relmu apply changed a target’s file, such as one that tells the app to reload its theme. It sees every tag as RELMU_<TAG>_HEX.

Also: hooks.

## host config

$XDG_CONFIG_HOME/relmu/config.yaml: which palette goes to which app file on this machine. It stays out of the palette, so palettes can be shared.

Also: config, config.yaml.

## hue

Which colour family a colour is: red, orange, yellow, green … The H of OKLCH, an angle from 0 to 360. relmu names twelve hues.

Also: h, hue name, hue names.

## hue wheel

The 360° circle of hues cut into 24 steps of 15°, tagged h000, h015 … h345, for apps that ask for a hue by angle.

Also: wheel, wheel step, h000.

## kind

Whether a variant is dark (light text on a dark background) or light. Apps that switch with the system read it.

## lightness

How light a colour looks, from 0 % (black) to 100 % (white). The L of OKLCH; relmu fixes contrast by moving lightness only.

Also: l, luminance.

## Material

Google’s Material Design 3 colour system, which derives a whole scheme from one seed colour. relmu generate runs it.

Also: material you, dynamic colour, dynamic color.

## mix

Blending two colours: mix(a, b, 20) is 20 % of b in a. In a palette or with relmu mix; OKLab by default, as CSS color-mix() offers.

Also: color-mix, mix().

## named set

A list of colour names with their colours (CSS, X11, xkcd, ISCC–NBS, Tailwind …). relmu name finds the nearest entry of each.

Also: named sets, set, colour names, color names.

## OKLCH

A colour space where equal number steps look like equal steps: L lightness, C chroma, H hue. OKLab is the same space in x/y form. relmu keeps every colour in it.

Also: oklab, lch, perceptual.

## pack

A directory of add-ons relmu finds by itself: extra app formats (targets), rule packs, named sets and palettes. A pack.yaml names it; relmu pack list shows what is found.

Also: packs.

## palette

A relmu YAML file: named colours, and per variant which colour serves which tag. Build turns it into every app’s theme. relmu example shows four.

## rule pack

A file of rules (in CEL, a small expression language) holding the tiers, floors and gates. One of yours replaces the built-in one of the same name.

Also: rule packs, rules, cel.

## seed colour

The one colour relmu generate builds a whole palette from.

Also: seed, seed color.

## serves

In a palette, the tags a colour fills beyond the one it is listed under: accent: {value: amber, serves: [yellow]} makes amber the yellow too. A framework variable is written css--<property>, the CSS custom property --<property>: css--pico-primary is --pico-primary.

Also: serve, served.

## sRGB

The standard colour space of screens and the web. Every hex colour is sRGB; most terminal and editor themes can hold nothing else.

Also: srgb, rgb.

## status colours

Tags that carry opposite meanings, such as error, warning and success, or added and removed lines. relmu checks that people with each kind of colour blindness can still tell them apart.

Also: status colors, status, status pair, status pairs.

## tag

A role a colour plays: bg (background), fg (text), accent, error, comment, red … Apps ask for tags, never for fixed colours, so one palette themes every app.

Also: tags, role.

## target

An app file relmu writes from a palette, such as a Konsole colour scheme or a VS Code theme. relmu convert --help lists every format.

Also: targets, format, exporter.

## text on background

A text tag and the background it sits on, which must reach a tier together, such as fg on bg-selection: selected text stays readable. The vocabulary declares many; a palette may add its own under pairs.

Also: pair, pairs, text on backgrounds.

## tier

The least contrast a tag must keep on every background it sits on, as a WCAG ratio and an APCA score. For text: body 7:1 and Lc 75 (body text), text 4.5:1 and Lc 60, dim 3:1 and Lc 45 (faint text), legible 3:1 and Lc 30 (just legible). For code: critical 7:1 and Lc 75 (code that must stand out), structural 5.5:1 and Lc 65 (code structure), semantic 4.5:1 and Lc 60 (code meaning), contextual 3.5:1 and Lc 50 (code context), ambient 3:1 and Lc 38 (background detail), so comments may be fainter than keywords.

Also: tiers, body, text, dim, legible, critical, structural, semantic, contextual, ambient.

## tone

Two palette colours, normal and bright, whose lightness and chroma every generated hue copies. Missing hues then match the palette’s character: a soft accent gives soft reds and greens. Palettes once called it soul; relmu still reads that key, with a warning.

Also: tones, soul, souls.

## variant

One complete theme inside a palette, named freely: dark, light, high-contrast … Its kind says whether it is dark or light.

Also: variants.

## vocabulary

Every tag relmu knows, with its fallbacks, tier and the names editors use for it. Built in; --vocabulary replaces it.

## ΔE

How different two colours look. relmu gives two: OKLab ΔE, where about 0.02 is just noticeable, and ΔE00 (CIEDE2000), where about 1 is just noticeable.

Also: delta e, de, deltae, δe, ΔE00, de00, ciede2000, distance.
