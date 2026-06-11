#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DIST_DIR="${ROOT_DIR}/dist"
OUTPUT="${DIST_DIR}/translator"
LINK_DIR="$(mktemp -d "${TMPDIR:-/tmp}/translator-link-libs.XXXXXX")"
trap 'rm -rf "${LINK_DIR}"' EXIT

mkdir -p "${DIST_DIR}"

if [ ! -e "/usr/lib/x86_64-linux-gnu/libXxf86vm.so" ] && [ -e "/usr/lib/x86_64-linux-gnu/libXxf86vm.so.1" ]; then
	ln -sf "/usr/lib/x86_64-linux-gnu/libXxf86vm.so.1" "${LINK_DIR}/libXxf86vm.so"
fi

cd "${ROOT_DIR}"
CGO_LDFLAGS="-L${LINK_DIR} ${CGO_LDFLAGS:-}" go build -trimpath -ldflags="-s -w" -o "${OUTPUT}" .

if command -v strip >/dev/null 2>&1; then
	strip "${OUTPUT}" || true
fi

printf '%s\n' "${OUTPUT}"
