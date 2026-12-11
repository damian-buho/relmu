#!/bin/sh

# SPDX-FileCopyrightText: 2026 Damián Búho <damian.buho@proton.me>
#
# SPDX-License-Identifier: MIT OR Apache-2.0

set -eu

# build-binaries.sh — cross-compile relmu for one GOOS/GOARCH, writing dist/relmu-<os>-<uname -m>.

version="${1:-${GITHUB_REF_NAME:-}}"
case "${version}" in
	'' | *['{}']*) version="$(git describe --tags --always --dirty 2>/dev/null || echo dev)" ;; # empty or an unexpanded template placeholder
esac

hostos="$(go env GOHOSTOS)"   # the real host even under a cross-compile
hostarch="$(go env GOHOSTARCH)"
goos="${GOOS:-${hostos}}"     # the matrix sets these per cell; unset means a host-native build
goarch="${GOARCH:-${hostarch}}"
out="$(GOOS="${goos}" GOARCH="${goarch}" .makefile/core/scripts/asset-name.sh dist/relmu)"

log() { printf '[build-binaries] %s\n' "$*" >&2; }
log "building relmu ${version} for ${goos}/${goarch}"

mkdir -p dist
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X main.version=${version}" -o "${out}" ./app/cmd/relmu

printf '%s\n' "${out}"
