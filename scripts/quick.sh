#!/usr/bin/env bash
# The quick check before a merge: five minutes at most. GitHub runs no checks.
#
# Usage: make quick, or bash scripts/quick.sh [BASE]
#        BASE defaults to origin/main: what differs from it is tested.
#
# It runs the format check, the spoken lines (if lines or voices changed), vet
# and the build, then the tests of every package that changed, -short, and of
# what a tool may import. Two packages take many minutes. Of internal/server
# and cmd/emberkeep it runs the tests of the test files that changed, and
# always those that saved worlds carry forward and that a game joins. Tests
# that must run too:
# QUICK='TestName|TestOther' make quick.
#
# It says what it did not run. The full check is `make gate`, once per release.
set -euo pipefail

cd "$(git rev-parse --show-toplevel)"
base=$(git merge-base "${1:-origin/main}" HEAD)
limit=${QUICK_LIMIT:-240s}
start=$SECONDS
module=$(go list -m)

# What changed, committed or not.
changed=$( (git diff --name-only --diff-filter=d "$base"; git ls-files --others --exclude-standard) | sort -u)
[ -n "$changed" ] || { echo "nothing differs from ${1:-origin/main}"; exit 0; }

make -s fmt-check
if grep -qE '^(tools/speech/|data/)' <<<"$changed"; then make -s speech-check; fi
go vet ./...
go build ./...
echo "ok   format, vet and build ($((SECONDS - start)) s)"

always_server='^TestAWorldOf|Save|Saved|Upgrade'
always_game='Join|Leave|Clock|Loading'
slow=() light=(./internal/boundary) # what a tool may import, for every change
if grep -q '\.md$' <<<"$changed"; then light+=(./cmd/playground); fi # it tests the guides
while read -r dir; do
	[ -n "$dir" ] && ls "$dir"/*.go >/dev/null 2>&1 || continue
	case $dir in
	internal/server | cmd/emberkeep) ;;
	*) light+=("./$dir") ;;
	esac
done < <(grep '\.go$' <<<"$changed" | xargs -n1 dirname | sort -u)

# names gives the tests of the changed test files of a package.
names() {
	local files
	files=$(grep -E "^$1/[^/]*_test\.go$" <<<"$changed" || true)
	[ -n "$files" ] || return 0
	xargs grep -hoE '^func Test[A-Za-z0-9_]+' <<<"$files" | awk '{print $2}' | paste -sd'|' -
}
run() { # package, always, names
	local re=$2
	[ -n "$3" ] && re="$re|^($3)\$"
	[ -n "${QUICK:-}" ] && re="$re|^($QUICK)\$"
	go test -short -timeout "$limit" "./$1" -run "$re"
}

fail=0
run internal/server "$always_server" "$(names internal/server)" & slow+=($!)
run cmd/emberkeep "$always_game" "$(names cmd/emberkeep)" & slow+=($!)
go test -short -timeout "$limit" "${light[@]}" | grep -v 'no test files' || fail=1
for p in "${slow[@]}"; do wait "$p" || fail=1; done

took=$((SECONDS - start))
[ $fail = 0 ] || { echo "FAIL quick check ($took s)"; exit 1; }
echo "PASS quick check of $(git rev-parse --short HEAD) ($took s)"
echo "Not run: the other tests of internal/server and cmd/emberkeep, the packages of $module that did not change, and anything -short leaves out."
