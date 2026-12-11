#!/usr/bin/env bash
# Tests for scripts/pin-bump-check.sh (#167, M-1 of #145; ADR-001 D5, #134 Q5):
# a change to the Go code must bump the factory pin. Fixture repos only: each
# case builds a base commit and a head commit on a branch, then runs the check
# with BASE and HEAD as the CI job passes them. The pins are read by the real
# bin/factory (make install first, as CI does). Every refusal is its own case
# (standards/hooks-and-checks.md K1). Usage: scripts/tests/pin-bump-check.test.sh
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir T
trap 'rm -rf "${T}"' EXIT
# Clear the caller's git environment before any git runs (#167 review attempt 3
# F1): GIT_DIR, GIT_WORK_TREE, GIT_INDEX_FILE and every other GIT_* variable
# (GIT_CONFIG_COUNT and GIT_CONFIG_PARAMETERS included), so a hook's GIT_DIR
# can't point the fixtures' git at another repo. The suite then sets its own.
names="$(compgen -e)" || { echo "pin-bump-check: can't list the environment" >&2; exit 2; }
while IFS= read -r v; do
  if [[ "${v}" == GIT_* ]]; then unset "${v}" || exit 2; fi
done <<<"${names}"
export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
export GIT_AUTHOR_NAME=t GIT_AUTHOR_EMAIL=t@example.invalid GIT_COMMITTER_NAME=t GIT_COMMITTER_EMAIL=t@example.invalid
pass=0; fail=0
ok()  { pass=$((pass+1)); }
bad() { fail=$((fail+1)); echo "FAIL $*"; }

# shellcheck source=scripts/tests/lib/pin-bump-fixture.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/lib/pin-bump-fixture.sh" || exit 2
check() { # repo [base [head]]: run the check; output in ${T}/out
  "${HERE}/pin-bump-check.sh" --repo "$1" "${2-main}" "${3-work}" >"${T}/out" 2>&1
}
expect() { # name want-rc pattern
  local rc=$?
  if [[ ${rc} -eq $2 ]] && grep -q -e "$3" "${T}/out"; then ok; else bad "$1: rc=${rc}, want $2 and /$3/: $(cat "${T}/out")"; fi
}

# A Go change without a bump fails, naming both pins.
for p in cmd/factory/main.go internal/x/x.go go.mod go.sum; do
  repo "nobump-${p//\//-}"; printf '// changed\n' >>"${r}/${p}"; commit "${r}" change
  check "${r}"; expect "no bump after a change to ${p}" 1 'base 0.1.0, head 0.1.0'
done
# A new Go file counts too.
repo new-file; printf 'package y\n' >"${r}/internal/x/y.go"; commit "${r}" add
check "${r}"; expect "no bump after a new file under internal/" 1 'needs a pin bump'
# A deleted Go file counts too.
repo deleted-file; run git -C "${r}" rm -q internal/x/x.go; commit "${r}" rm
check "${r}"; expect "no bump after a deleted file under internal/" 1 'needs a pin bump'
# A Go path git would quote (core.quotePath: a non-ASCII byte, a `"`, a control
# character) counts too, and so does one with a space (#167 review F1, K1).
i=0
for p in 'internal/x/é.go' 'internal/x/a"b.go' $'internal/x/a\nb.go' 'internal/x/a b.go' 'cmd/é/main.go'; do
  i=$((i+1)); repo "odd-path-${i}"; mkdir -p "${r}/${p%/*}"; printf 'package x\n' >"${r}/${p}"; commit "${r}" add
  q="$(printf '%q' "${p}")"  # before check: a $() in expect's arguments would reset $?
  check "${r}"; expect "no bump after a new file at ${q}" 1 'needs a pin bump'
done
# A Go path in another case counts: a case-insensitive checkout (macOS) builds
# Internal/x/evil.go as internal/x (#167 review attempt 2 N1). The path is put in
# the index directly, so the case is git's, not the file system's.
for p in 'Internal/x/evil.go' 'CMD/factory/main.go' 'Go.mod' 'GO.SUM' 'iNtErNaL/a.go'; do
  repo "case-${p//\//-}"; stage_blob "${r}" "${p}"; commit_staged "${r}" add
  check "${r}"; expect "no bump after a new file at ${p}" 1 'needs a pin bump'
done
# A Go path with a byte that isn't valid UTF-8 counts, in any locale, and one
# where the byte comes before the Go folder doesn't (#167 attempt 4, bad input
# bytes). Index only: APFS refuses such a name on disk.
repo bad-byte; stage_blob "${r}" $'internal/x/\xff.go'; commit_staged "${r}" add
for loc in C en_US.UTF-8; do
  LC_ALL="${loc}" check "${r}"; expect "no bump after a path with byte 0xff, LC_ALL=${loc}" 1 'needs a pin bump'
done
repo bad-byte-lead; stage_blob "${r}" $'\xffinternal/x.go'; commit_staged "${r}" add
check "${r}"; expect "byte 0xff before internal/ is not a Go path" 0 'no Go change'
# diff.relative in the repo's config, run from a subfolder, still reads the
# whole tree (git diff --no-relative; #167 review attempt 2 N3).
repo relative; printf '// changed\n' >>"${r}/internal/x/x.go"; commit "${r}" change
run git -C "${r}" config diff.relative true
check "${r}/scripts"; expect "diff.relative, run from a subfolder" 1 'needs a pin bump'
# The check reads the repo it is given, whatever the caller's git environment
# says: GIT_DIR pointing at a repo with no Go change must not hide this one's
# (#167 attempt 4, environment leakage; K1).
repo env-other; printf 'x\n' >>"${r}/README.md"; commit "${r}" docs; other="${r}"
repo env-target; printf '// changed\n' >>"${r}/internal/x/x.go"; commit "${r}" change
GIT_DIR="${other}/.git" check "${r}"; expect "GIT_DIR pointing at another repo" 1 'needs a pin bump'
GIT_DIR="${other}/.git" GIT_WORK_TREE="${other}" check "${r}"; expect "GIT_DIR and GIT_WORK_TREE at another repo" 1 'needs a pin bump'
# A Go file moved out of the Go paths counts (renames are read as delete plus add).
repo renamed-out; mkdir -p "${r}/docs"; run git -C "${r}" mv internal/x/x.go docs/x.go; commit "${r}" mv
check "${r}"; expect "no bump after a Go file moved to docs/" 1 'changed: internal/x/x.go'

# A Go change with a bump passes.
repo bump; printf '// changed\n' >>"${r}/internal/x/x.go"; yaml 0.2.0 >"${r}/factory.yaml"; commit "${r}" change
check "${r}"; expect "a Go change with a bump" 0 'pin bumped 0.1.0 -> 0.2.0'

# A change outside the Go paths passes without one, and so does a path that
# only starts like one.
repo outside; printf 'x\n' >>"${r}/README.md"; printf '# x\n' >>"${r}/scripts/a.sh"
mkdir -p "${r}/docs/internal" "${r}/cmdx"; printf 'x\n' >"${r}/docs/internal/n.md"; printf 'x\n' >"${r}/cmdx/n"; printf 'x\n' >"${r}/go.mod.orig"
printf 'x\n' >"${r}/docs/é.md"; printf 'x\n' >"${r}/docs/a"$'\n'"internal.md"
commit "${r}" docs
check "${r}"; expect "no Go change" 0 'no Go change'

# The pin is compared with the base branch tip, not the merge base: a branch
# that only matches a bump made on main since it forked still needs its own.
repo base-moved; printf '// changed\n' >>"${r}/internal/x/x.go"; yaml 0.2.0 >"${r}/factory.yaml"; commit "${r}" change
run git -C "${r}" checkout -q main; printf '// main\n' >>"${r}/cmd/factory/main.go"; yaml 0.2.0 >"${r}/factory.yaml"; commit "${r}" main-bump
run git -C "${r}" checkout -q work
check "${r}"; expect "head equals the moved base" 1 'base 0.2.0, head 0.2.0'

# The CI job's refs: HEAD^1 and HEAD^2 of the PR's merge commit (base tip, head).
repo merge-commit; printf '// changed\n' >>"${r}/internal/x/x.go"; commit "${r}" change
run git -C "${r}" checkout -q main; printf 'x\n' >>"${r}/README.md"; commit "${r}" main-moves
run git -C "${r}" merge -q --no-ff --no-edit work
check "${r}" 'HEAD^1' 'HEAD^2'; expect "merge commit, Go change, no bump" 1 'base 0.1.0, head 0.1.0'
repo merge-commit-bump; printf '// changed\n' >>"${r}/internal/x/x.go"; yaml 0.2.0 >"${r}/factory.yaml"; commit "${r}" change
run git -C "${r}" checkout -q main; run git -C "${r}" merge -q --no-ff --no-edit work
check "${r}" 'HEAD^1' 'HEAD^2'; expect "merge commit, Go change, bump" 0 'pin bumped 0.1.0 -> 0.2.0'
repo not-a-merge; printf '// changed\n' >>"${r}/internal/x/x.go"; commit "${r}" change
check "${r}" 'HEAD^1' 'HEAD^2'; expect "a checkout that isn't a merge commit" 2 "'HEAD^2' is not a commit"

# Refusals (K1), exit 2, each with its own message.
repo bad-head-pin; printf '// c\n' >>"${r}/internal/x/x.go"; yaml v0.2.0 >"${r}/factory.yaml"; commit "${r}" c
check "${r}"; expect "an unreadable head pin" 2 "can't read the pin at work"
repo no-head-yaml; printf '// c\n' >>"${r}/internal/x/x.go"; run git -C "${r}" rm -q factory.yaml; commit "${r}" c
check "${r}"; expect "no factory.yaml at head" 2 "can't read factory.yaml at work"
repo bad-base-pin; run git -C "${r}" checkout -q main; yaml '""' >"${r}/factory.yaml"; commit "${r}" c
run git -C "${r}" checkout -q work; printf '// c\n' >>"${r}/internal/x/x.go"; yaml 0.2.0 >"${r}/factory.yaml"; commit "${r}" c
check "${r}"; expect "an unreadable base pin" 2 "can't read the pin at main"
repo unknown-base; check "${r}" nosuch work; expect "a base that doesn't resolve" 2 "'nosuch' is not a commit"
repo unknown-head; check "${r}" main nosuch; expect "a head that doesn't resolve" 2 "'nosuch' is not a commit"
repo empty-base; check "${r}" "" work; expect "an empty base" 2 'usage'
# No merge base: git can't produce the diff, and the pipeline that reads it fails (K3).
repo no-merge-base; run git -C "${r}" checkout -q --orphan lone; commit "${r}" lone
check "${r}" main lone; expect "an unreadable diff" 2 "can't read the diff main...lone"
check "${T}" main work; expect "not a git work tree" 2 'not a git work tree'
# A ref shaped like an option or a range is refused before git diff sees it
# (#167 attempt 4, argument shapes), and writes nothing.
repo arg-shapes; printf '// c\n' >>"${r}/internal/x/x.go"; commit "${r}" c
check "${r}" "--output=${T}/pwn" work; expect "a base shaped like an option" 2 'is not a commit'
if [[ -e "${T}/pwn" ]]; then bad "--output base wrote ${T}/pwn"; else ok; fi
check "${r}" main "--output=${T}/pwn"; expect "a head shaped like an option" 2 'is not a commit'
check "${r}" main..work work; expect "a base that is a range" 2 "'main..work' is not a commit"
# Run through a symlink from another folder, the check still finds this clone's
# bin/factory (#167 attempt 4, path resolution).
ln -s "${HERE}/pin-bump-check.sh" "${T}/pbc" || bad "symlink setup"
"${T}/pbc" --repo "${r}" main work >"${T}/out" 2>&1; expect "run through a symlink" 1 'needs a pin bump'
"${HERE}/pin-bump-check.sh" --repo "${r}" main >"${T}/out" 2>&1; expect "one argument" 2 'usage'
# A pin checked without a Go change is still read: an unreadable pin refuses.
repo outside-bad-pin; printf 'x\n' >>"${r}/README.md"; yaml v1 >"${r}/factory.yaml"; commit "${r}" c
check "${r}"; expect "no Go change, unreadable head pin" 2 "can't read the pin at work"
# No bin/factory next to the script: exit 127, naming make install (#167 review N1).
mkdir -p "${T}/nobin/scripts" && cp "${HERE}/pin-bump-check.sh" "${T}/nobin/scripts/"
"${T}/nobin/scripts/pin-bump-check.sh" --repo "${r}" main work >"${T}/out" 2>&1; expect "no bin/factory" 127 'run make install'

# make pin-bump (the CI job's entry, #77 D2) reads BASE and HEAD from the
# environment as shell variables (K5): a failing check fails the target, and a
# ref holding `$(...)` reaches the script unchanged.
repo make; printf '// c\n' >>"${r}/internal/x/x.go"; commit "${r}" c
( cd "${HERE}/.." && unset MAKEFLAGS MFLAGS GNUMAKEFLAGS && PIN_BUMP_REPO="${r}" PIN_BUMP_BASE=main PIN_BUMP_HEAD=work make --no-print-directory pin-bump ) >"${T}/out" 2>&1
expect "make pin-bump fails on a missing bump" 2 'needs a pin bump'
# shellcheck disable=SC2016  # the $(...) is the fixture value, passed literally
( cd "${HERE}/.." && unset MAKEFLAGS MFLAGS GNUMAKEFLAGS && PIN_BUMP_REPO="${r}" PIN_BUMP_BASE='$(echo main)' PIN_BUMP_HEAD=work make --no-print-directory pin-bump ) >"${T}/out" 2>&1
expect "make pin-bump passes a ref unchanged" 2 "'\$(echo main)' is not a commit"

echo "pin-bump-check: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
