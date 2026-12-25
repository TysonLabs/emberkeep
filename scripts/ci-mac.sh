#!/usr/bin/env bash
# The Mac check before a release, run once on main, on a Mac.
#
# GitHub has too few Apple Silicon Mac runners: in December 2026 about a
# third of the "game (Mac)" jobs waited 15 minutes for a Mac and were
# cancelled without running. So GitHub runs its Mac job only on main (see
# .github/workflows/build.yml), and this check runs there before a release.
# A pull request does not need it: `make gate` runs before it is opened.
#
# Usage: make ci-mac, or bash scripts/ci-mac.sh [REF]
#        REF defaults to HEAD; it must be pushed.
#
# It checks REF out clean in a temporary worktree, so uncommitted changes
# never count, runs `make gate` and the macOS 12 build (what the GitHub Mac
# job runs), and
# posts the result on the commit as the "game (Mac, local)" status. It exits
# non-zero if the check fails.
set -euo pipefail

ref=${1:-HEAD}
root=$(git rev-parse --show-toplevel)
sha=$(git -C "$root" rev-parse --verify "$ref^{commit}")
slug=$(gh repo view --json nameWithOwner -q .nameWithOwner)
context="game (Mac, local)"
work=$(mktemp -d "${TMPDIR:-/tmp}/emberkeep-ci-mac.XXXXXX")
log="$work.log"

post() {
	gh api -X POST "repos/$slug/statuses/$sha" \
		-f state="$1" -f context="$context" -f description="$2" >/dev/null
}
cleanup() { git -C "$root" worktree remove --force "$work" >/dev/null 2>&1 || true; }
trap cleanup EXIT

git -C "$root" worktree add --detach "$work" "$sha" >/dev/null 2>&1
post pending "make gate and the macOS 12 build are running"
echo "checking ${sha:0:7} (log: $log)"

# The Mac build a release makes: the programs must run on macOS 12, not only
# on this Mac's macOS. The same check as the GitHub Mac job and the release.
# It is here, not in the Makefile, so it works on a branch of any age.
macos12() {
	mkdir -p bin/min
	for p in emberkeep launcher emberkeep-server; do
		MACOSX_DEPLOYMENT_TARGET=12.0 CGO_CFLAGS=-mmacosx-version-min=12.0 \
			CGO_LDFLAGS=-mmacosx-version-min=12.0 go build -o "bin/min/$p" "./cmd/$p" || return 1
		otool -l "bin/min/$p" | grep -A4 LC_BUILD_VERSION | grep -q "minos 12.0" ||
			{ echo "$p does not run on macOS 12"; return 1; }
	done
}

if (cd "$work" && make gate && macos12) >"$log" 2>&1; then
	post success "make gate and the macOS 12 build passed"
	echo "PASS ${sha:0:7}: posted \"$context\" = success"
else
	post failure "make gate or the macOS 12 build failed; see the log on the Mac that ran it"
	tail -30 "$log"
	echo "FAIL ${sha:0:7}: posted \"$context\" = failure (full log: $log)"
	exit 1
fi
