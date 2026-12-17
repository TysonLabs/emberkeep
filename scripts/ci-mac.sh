#!/usr/bin/env bash
# The Mac check for a pull request, run on a Mac.
#
# GitHub has too few Apple Silicon Mac runners: in December 2026 about a
# third of the "game (Mac)" jobs waited 15 minutes for a Mac and were
# cancelled without running. So pull requests get their Mac check here, and
# GitHub runs its Mac job only on main (see .github/workflows/build.yml).
#
# Usage: make ci-mac, or bash scripts/ci-mac.sh [REF]
#        REF defaults to HEAD; it must be pushed.
#
# It checks REF out clean in a temporary worktree, so uncommitted changes
# never count, runs `make gate mac-min` (what the GitHub Mac job runs), and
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
post pending "make gate mac-min is running"
echo "checking ${sha:0:7} (log: $log)"

if (cd "$work" && make gate mac-min) >"$log" 2>&1; then
	post success "make gate mac-min passed"
	echo "PASS ${sha:0:7}: posted \"$context\" = success"
else
	post failure "make gate mac-min failed; see the log on the Mac that ran it"
	tail -30 "$log"
	echo "FAIL ${sha:0:7}: posted \"$context\" = failure (full log: $log)"
	exit 1
fi
