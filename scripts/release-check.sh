#!/usr/bin/env bash
# The check before a release: does every program a release has build? Run it on
# main, on a Mac, before the version is tagged. GitHub runs no checks.
#
# Usage: make release-check, or bash scripts/release-check.sh [REF]
#        REF defaults to HEAD.
#
# It checks REF out clean in a temporary worktree, so uncommitted files never
# count, and builds what .github/workflows/release.yml builds: the game, the
# launcher and the server for the Mac (they must run on macOS 12) and for
# Windows, and the server for Linux. It runs no tests: `make gate` does.
set -euo pipefail

ref=${1:-HEAD}
root=$(git rev-parse --show-toplevel)
sha=$(git -C "$root" rev-parse --verify "$ref^{commit}")

[ "$(uname -s)-$(uname -m)" = Darwin-arm64 ] || { echo "run this on an Apple Silicon Mac"; exit 1; }
mingw=x86_64-w64-mingw32-gcc
command -v "$mingw" >/dev/null || { echo "no Windows compiler: brew install mingw-w64"; exit 1; }

work=$(mktemp -d "${TMPDIR:-/tmp}/emberkeep-release-check.XXXXXX")
cleanup() { git -C "$root" worktree remove --force "$work" >/dev/null 2>&1 || true; }
trap cleanup EXIT
git -C "$root" worktree add --detach "$work" "$sha" >/dev/null 2>&1
cd "$work"
mkdir dist
echo "checking ${sha:0:7}"

for p in emberkeep launcher emberkeep-server; do
	MACOSX_DEPLOYMENT_TARGET=12.0 CGO_CFLAGS=-mmacosx-version-min=12.0 \
		CGO_LDFLAGS=-mmacosx-version-min=12.0 go build -trimpath -o "dist/$p-mac" "./cmd/$p"
	otool -l "dist/$p-mac" | grep -A4 LC_BUILD_VERSION | grep -q "minos 12.0" ||
		{ echo "FAIL $p does not run on macOS 12"; exit 1; }
	echo "ok   $p for the Mac"
done
for p in emberkeep launcher emberkeep-server; do
	flags=-H=windowsgui
	[ "$p" = emberkeep-server ] && flags=
	GOOS=windows GOARCH=amd64 CGO_ENABLED=1 CC=$mingw \
		go build -trimpath -ldflags "$flags" -o "dist/$p.exe" "./cmd/$p"
	echo "ok   $p for Windows"
done
for arch in amd64 arm64; do
	GOOS=linux GOARCH=$arch CGO_ENABLED=0 \
		go build -trimpath -o "dist/emberkeep-server-linux-$arch" ./cmd/emberkeep-server
	echo "ok   emberkeep-server for Linux ($arch)"
done
echo "PASS ${sha:0:7}: every program of a release builds"
