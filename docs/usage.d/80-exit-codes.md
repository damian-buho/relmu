<!--
SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
SPDX-License-Identifier: MIT OR Apache-2.0
-->

# Exit codes

| Code | Meaning | Fix |
|---|---|---|
| 0 | success | — |
| 1 | unexpected error, a bug in relmu | open the pre-filled issue link it prints; after a crash, attach the file it names under `$XDG_STATE_HOME/relmu/` |
| 2 | wrong usage: an argument or flag missing, unknown or out of range | run the command with `--help` |
| 3 | a colour could not be read | the message names the position; write the colour as hex, a CSS name or a CSS function |
| 4 | the pair is below `--tier`, no lightness reaches a `--ratio`, `build` left a tag or pair below its tier, or a `convert` exporter refused a colour | pick another colour, or a lower tier or ratio; read the report’s `NO` rows |
| 5 | `check-updates` could not reach kiota.ch after 3 attempts | check the network, raise `--timeout` |
| 6 | a file is missing, unreadable or broken: palette, vocabulary, rule pack, pack, declared target or config | the message names the file and the fix |
| 7 | `build`, `apply` or `convert --output` would replace a file relmu did not write | move the file aside, or run the command again with `--force` |
| 8 | an `apply` hook failed or ran past `--hook-timeout` | run the hook by hand; the files were written, so fix it and run `relmu apply` again, or raise `--hook-timeout` |
| 130 | stopped by Ctrl-C | run the command again; a second Ctrl-C quits at once and may leave a `.<name>.*` temporary file beside a target |

From 0.3.0, a missing or broken file exits 6 instead of 2, `build` prints a summary instead of the full report and
nothing with `--quiet`, `completion` offers bash and zsh only, and `relmu packs` and `relmu packs --check` become
`relmu pack list` and `relmu pack check`.

relmu collects no telemetry: it sends nothing anywhere except the one request `check-updates` makes when you run it.
