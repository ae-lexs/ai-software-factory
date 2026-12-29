#!/usr/bin/env bash
# Tests for scripts/git-read-check.sh (#295): a script reads git's output in a
# form that neither a file's name nor a person's git settings can change.
set -uo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
ROOT="$(cd "${HERE}/../.." && pwd -P)"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir T
trap 'rm -rf "${T}"' EXIT
pass=0; fail=0
is() { if [[ "$2" == "$3" ]]; then pass=$((pass+1)); else echo "FAIL $1 (got '$2', want '$3')"; fail=$((fail+1)); fi; }

R="${T}/r"; mkdir -p "${R}/scripts/tests" "${R}/scripts/lib" "${R}/hooks"; git init -q "${R}"
one() { # NAME WANT LINE [FILE] [FIRST LINE]
  local f="${4:-scripts/a.sh}"
  printf '%s\n%s\n' "${5:-#!/usr/bin/env bash}" "$3" >"${R}/${f}"; git -C "${R}" add -A
  "${ROOT}/scripts/git-read-check.sh" --root "${R}" >"${T}/out" 2>&1; is "$1" "$?" "$2"
  if [[ "$2" == 1 ]]; then grep -q "^${f}:2: " "${T}/out"; is "$1: names the line" "$?" 0; fi
  rm -f "${R}/${f}"
}
# shellcheck disable=SC2016  # the fixtures are shell text, not expanded here
{
# File names without -z.
one "ls-files"                        1 'done < <(git ls-files)'
one "ls-files with a folder"          1 'git -C "${root}" ls-files -- "*.sh"'
one "ls-tree"                         1 'n="$(git -C "${d}" ls-tree --name-only "${h}" x/)"'
one "diff --name-only"                1 'git diff --no-renames --no-relative --name-only a b'
one "diff --name-status"              1 'git diff --no-renames --no-relative --name-status a b'
one "diff --numstat"                  1 'git diff --cached --no-renames --no-relative --numstat | awk 1'
one "log --name-only"                 1 'git log --no-show-signature --format=%H --no-renames --no-relative --name-only'
one "quotePath off is not -z"         1 'git -c core.quotePath=false ls-files'
one "-z after the pipe"               1 'git ls-files | sort -z'
one "status --porcelain"              1 'git status --porcelain --untracked-files=all'
# Settings that change the text.
one "status, untracked files unsaid"  1 'git status --porcelain -z'
one "status for people"               1 'git status -z --untracked-files=all'
one "diff, renames unsaid"            1 'git diff -z --name-only --no-relative a b'
one "diff, relative unsaid"           1 'git diff -z --name-only --no-renames a b'
one "diff --quiet, an outside diff"   1 'if git diff --quiet a b; then'
one "a patch, colour and textconv"    1 'git diff --no-ext-diff --no-renames --no-relative a b'
one "log, the signature"              1 'git log --format=%H a..b'
one "log, no format"                  1 'git log --no-show-signature a..b'
one "show of a commit"                1 'git show --format=%s HEAD'
one "a second read on the line"       1 'git ls-files -z; git ls-files'
one "a continued line"                1 'git diff \
  --name-only a b'
one "an option of git first"          1 'git --no-replace-objects -C "${r}" log --format=%H'
one "a hook"                          1 'git ls-files' hooks/h
one "a library with no shebang"       1 'git ls-files' scripts/lib/l.sh '# shellcheck shell=bash'
# The safe forms.
one "ls-files -z"                     0 'done < <(git -C "${root}" ls-files -z)'
one "ls-tree -z"                      0 'git ls-tree -r -z --name-only HEAD'
one "status, fixed"                   0 '[[ -z "$(git status --porcelain -z --untracked-files=all | tr "\0" "\n")" ]]'
one "diff names, fixed"               0 'git diff -z --name-only --no-renames --no-relative a b'
one "diff names, renames asked for"   0 'git diff -z --name-status -M --no-relative a b'
one "diff --quiet, fixed"             0 'git diff --quiet --no-ext-diff a b'
one "a patch, fixed"                  0 'git diff --no-ext-diff --no-textconv --no-color --no-renames --no-relative a b'
one "log, fixed"                      0 'git log --no-show-signature --format=%H a..b'
one "a continued line, fixed"         0 'git diff -z \
  --name-only --no-renames --no-relative a b'
one "a file at a commit"              0 'git -C "${r}" show "${sha}:factory.yaml" 2>/dev/null'
one "rev-parse, rev-list, cat-file"   0 'git rev-parse HEAD; git rev-list --count HEAD; git cat-file -e x'
one "a comment"                       0 '  # git ls-files'
one "a test suite"                    0 'git ls-files' scripts/tests/a.test.sh
one "a file that isn't shell"         0 'git ls-files' notes.md 'text'
}
"${ROOT}/scripts/git-read-check.sh" --root "${T}" >/dev/null 2>&1; is "not a git work tree" "$?" 2
"${ROOT}/scripts/git-read-check.sh" --root "${ROOT}" >"${T}/out" 2>&1; is "this repo is clean" "$?" 0

echo "git-read-check: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
