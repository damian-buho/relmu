#!/usr/bin/env python3
# SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
#
# SPDX-License-Identifier: MIT OR Apache-2.0
"""Rewrite names/sets/iscc-nbs.tsv from the Kelly 1958 transcription (needs colour-science 0.4.6 and scipy)."""

import re
import sys
import warnings
from pathlib import Path

import colour
import numpy as np

HERE = Path(__file__).resolve().parent
SRC = HERE / "iscc-nbs-kelly-1958.tsv"
OUT = HERE.parent / "names" / "sets" / "iscc-nbs.tsv"
C = colour.CCS_ILLUMINANTS["CIE 1931 2 Degree Standard Observer"]["C"]
D50 = colour.CCS_ILLUMINANTS["CIE 1931 2 Degree Standard Observer"]["D50"]
SPDX = "SPDX-"


def xyY(notation):
    spec = re.sub(r"(?<=\d)[+-]|\*", "", notation)
    neutral = re.fullmatch(r"N\s*([\d.]+)/", spec)
    if neutral:
        value = float(neutral.group(1))
        return np.array([*C, colour.colorimetry.luminance_ASTMD1535(value) / 100])
    hue, value, chroma = re.fullmatch(r"([\d.]+[A-Z]+)\s*([\d.]+)/([\d.]+)", spec).groups()
    if float(value) >= 1:
        return colour.munsell_colour_to_xyY(f"{hue} {value}/{chroma}")
    # Below value 1: chromaticity at value 1, luminance at the real value.
    x, y, _ = colour.munsell_colour_to_xyY(f"{hue} 1/{chroma}")
    return np.array([x, y, colour.colorimetry.luminance_ASTMD1535(float(value)) / 100])


def main():
    warnings.simplefilter("ignore")
    lines = [
        f"# {SPDX}FileCopyrightText: 1958 Kenneth L. Kelly, National Bureau of Standards",
        f"# {SPDX}License-Identifier: LicenseRef-Facts",
        "# title: ISCC–NBS centroids (Kelly 1958)",
        "# source: K. L. Kelly, J. Res. NBS 61(5), 427 (1958), table 1, via .scripts/iscc-nbs-kelly-1958.tsv; "
        "Munsell renotation (Newhall, Nickerson and Judd 1943) by colour-science 0.4.6, illuminant C, "
        "Bradford to D50",
    ]
    for row in SRC.read_text(encoding="utf-8").splitlines():
        if row.startswith("#") or not row:
            continue
        _, name, notation = row.split("\t")
        XYZ = colour.xyY_to_XYZ(xyY(notation))
        XYZ = colour.chromatic_adaptation(XYZ, colour.xy_to_XYZ(C), colour.xy_to_XYZ(D50), method="Von Kries",
                                          transform="Bradford")
        L, a, b = colour.XYZ_to_Lab(XYZ, D50)
        lines.append(f"{name}\tlab({L:.2f}% {a:.2f} {b:.2f})".replace("-0.00", "0.00"))
    OUT.write_text("\n".join(lines) + "\n", encoding="utf-8")
    print(f"iscc-nbs: {len(lines) - 4} entries", file=sys.stderr)


main()
