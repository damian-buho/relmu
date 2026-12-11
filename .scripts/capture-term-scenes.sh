#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
#
# SPDX-License-Identifier: MIT OR Apache-2.0

# Records the ANSI transcripts the term-svg exporter draws, from real ls and git runs in a throwaway repository.
set -euo pipefail

out="$(cd "$(dirname "${BASH_SOURCE[0]}")/../app/format/termsvg/scenes" && pwd)"
work="$(mktemp --directory)"
trap 'rm -rf -- "${work}"' EXIT

run() { env -i PATH="${PATH}" HOME="${work}/home" LC_ALL=C.UTF-8 TERM=xterm-256color GIT_CONFIG_NOSYSTEM=1 "$@"; }
prompt() { printf '\e[1;32mada@relmu\e[0m:\e[1;34m~/demo\e[0m \e[33m(main)\e[0m$ %s\n' "$1"; }

mkdir -p "${work}/home" "${work}/demo"
cd "${work}/demo"
run git init --quiet --initial-branch=main
run git config user.name "Ada Example"
run git config user.email ada@example.org
run git config color.ui always
commit() {
  run env GIT_AUTHOR_DATE="2026-12-0$1T10:00:00Z" GIT_COMMITTER_DATE="2026-12-0$1T10:00:00Z" git commit --quiet --message "$2"
}
mkdir src docs
printf 'package main\n\nfunc main() {\n\tprintln("hello")\n}\n' > src/main.go
printf '# demo\n' > README.md
printf '#!/bin/sh\nexec go run ./src\n' > run.sh
chmod +x run.sh
run git add .
commit 1 "feat: say hello"
run git switch --quiet --create theme
printf 'theme: deus\n' > docs/theme.yaml
run git add docs
commit 2 "docs: pick a theme"
run git switch --quiet main
printf '# demo\n\nA greeting.\n' > README.md
run git add README.md
commit 3 "docs: describe the demo"
run env GIT_AUTHOR_DATE=2026-12-04T10:00:00Z GIT_COMMITTER_DATE=2026-12-04T10:00:00Z git merge --quiet --no-ff --message "Merge branch 'theme'" theme
run git tag v0.1.0
printf 'package main\n\nimport "fmt"\n\nfunc main() {\n\tfmt.Println("hello, colour")\n}\n' > src/main.go
printf 'notes\n' > notes.txt
ln -s README.md readme
ln -s gone.txt stale
: > logo.png
: > release.tar.gz
run git add notes.txt

{ prompt "ls"; run sh -c 'eval "$(dircolors -b)"; ls --color=always -C --width=72'; } > "${out}/ls.ansi"
{ prompt "git status --short --branch"; run git status --short --branch; } > "${out}/git-status.ansi"
{ prompt "git diff"; run git diff; } > "${out}/git-diff.ansi"
{ prompt "git log --oneline --graph --decorate"; run git log --oneline --graph --decorate; } > "${out}/git-log.ansi"
{
  prompt "colors"
  for row in 0 1; do
    for i in 0 1 2 3 4 5 6 7; do
      printf '\e[%dm %-8s\e[0m' "$((40 + i + 60 * row))" "$((i + 8 * row))"
    done
    printf '\n'
  done
  for i in 0 1 2 3 4 5 6 7; do printf '\e[%dm%-9s\e[0m' "$((30 + i))" "$(printf 'normal%d' "${i}")"; done
  printf '\n'
  for i in 0 1 2 3 4 5 6 7; do printf '\e[%dm%-9s\e[0m' "$((90 + i))" "$(printf 'bright%d' "$((i + 8))")"; done
  printf '\n\e[1mbold\e[0m \e[2mdim\e[0m \e[3mitalic\e[0m \e[4munderline\e[0m \e[7mreverse\e[0m\n'
} > "${out}/colors.ansi"
