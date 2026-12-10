#!/usr/bin/env python3
# SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
#
# SPDX-License-Identifier: MIT OR Apache-2.0
"""Rewrite names/sets/*.tsv from unpacked upstream sources: build-named-sets.py <source dir> <output dir>."""

import json
import re
import sys
from pathlib import Path

SPDX = "SPDX-"


def write(out, set_id, holder, licence, title, source, entries):
    lines = [
        f"# {SPDX}FileCopyrightText: {holder}",
        f"# {SPDX}License-Identifier: {licence}",
        f"# title: {title}",
        f"# source: {source}",
    ]
    seen = set()
    for name, value in entries:
        name = " ".join(name.split())
        if (name, value) in seen:
            continue
        seen.add((name, value))
        lines.append(f"{name}\t{value}")
    (out / f"{set_id}.tsv").write_text("\n".join(lines) + "\n", encoding="utf-8")
    print(f"{set_id}: {len(seen)} entries", file=sys.stderr)


def css_vars(text, prefix):
    block = text.split("@supports", 1)[0]
    return re.findall(r"--" + prefix + r"([a-z0-9-]+):\s*([^;]+);", block)


def main(src, out):
    out.mkdir(parents=True, exist_ok=True)
    xkcd = [line.split("\t")[:2] for line in (src / "xkcd.txt").read_text().splitlines() if not line.startswith("#")]
    write(out, "xkcd", "2010 Randall Munroe", "CC0-1.0", "xkcd colour survey",
          "https://xkcd.com/color/rgb.txt (fetched 2026-12-10)", xkcd)
    x11 = []
    for line in (src / "x11-rgb.txt").read_text().splitlines():
        r, g, b, name = line.split(None, 3)
        x11.append((name, "#%02x%02x%02x" % (int(r), int(g), int(b))))
    write(out, "x11", "1985, 1989, 1998 The Open Group", "MIT-open-group", "X11 rgb.txt",
          "https://gitlab.freedesktop.org/xorg/app/rgb/-/raw/rgb-1.1.0/rgb.txt", x11)
    meodai = src / "color-name-list-14.86.0/package/dist/colornames.csv"
    rows = [line.rsplit(",", 1) for line in meodai.read_text(encoding="utf-8").splitlines()[1:]]
    write(out, "meodai", "2017 David Aerne", "MIT", "meodai/color-names (color-name-list)",
          "https://registry.npmjs.org/color-name-list/-/color-name-list-14.86.0.tgz", rows)
    tw = css_vars((src / "tailwindcss-4.3.5/package/theme.css").read_text(), "color-")
    write(out, "tailwind", "Tailwind Labs, Inc.", "MIT", "Tailwind CSS 4.3.5 colours",
          "https://registry.npmjs.org/tailwindcss/-/tailwindcss-4.3.5.tgz (theme.css)", tw)
    radix = []
    pkg = src / "colors-3.0.0/package"
    for scale in sorted(p.stem for p in pkg.glob("*.css") if "alpha" not in p.stem and "-dark" not in p.stem):
        for suffix in ("", "-dark"):
            for step, value in css_vars((pkg / f"{scale}{suffix}.css").read_text(), scale + "-"):
                radix.append((f"{scale}{suffix}-{step}", value))
    write(out, "radix", "2021 Radix", "MIT", "Radix Colors 3.0.0",
          "https://registry.npmjs.org/@radix-ui/colors/-/colors-3.0.0.tgz (solid scales, sRGB)", radix)
    oc = json.loads((src / "open-color-1.9.1/package/open-color.json").read_text())
    rows = []
    for hue, v in oc.items():
        rows += [(hue, v)] if isinstance(v, str) else [(f"{hue}-{i}", c) for i, c in enumerate(v)]
    write(out, "open-color", "2016 heeyeun", "MIT", "Open Color 1.9.1",
          "https://registry.npmjs.org/open-color/-/open-color-1.9.1.tgz", rows)
    mc = json.loads((src / "material-colors-1.2.6/package/dist/colors.json").read_text())
    rows = []
    for hue, v in mc.items():
        if isinstance(v, str):
            rows.append((hue, v))
            continue
        rows += [(f"{hue}-{k}", c) for k, c in v.items() if isinstance(c, str) and c.startswith("#")]
    write(out, "material", "2014 Shuhei Kagawa", "ISC", "Material Design 2014 palette (material-colors 1.2.6)",
          "https://registry.npmjs.org/material-colors/-/material-colors-1.2.6.tgz", rows)


main(Path(sys.argv[1]), Path(sys.argv[2]))
