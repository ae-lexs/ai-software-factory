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
one "diff --name-only"                1 'git diff --no-renames --no-relative --ignore-submodules=none --name-only a b'
one "diff --name-status"              1 'git diff --no-renames --no-relative --ignore-submodules=none --name-status a b'
one "diff --numstat"                  1 'git diff --cached --no-renames --no-relative --ignore-submodules=none --numstat | awk 1'
one "log --name-only"                 1 'git log --no-show-signature --format=%H --no-renames --no-relative --ignore-submodules=none --name-only'
one "quotePath off is not -z"         1 'git -c core.quotePath=false ls-files'
one "-z after the pipe"               1 'git ls-files | sort -z'
one "status --porcelain"              1 'git status --porcelain --untracked-files=all --ignore-submodules=none'
# Settings that change the text.
one "status, untracked files unsaid"  1 'git status --porcelain -z'
one "status for people"               1 'git status -z --untracked-files=all --ignore-submodules=none'
one "diff, renames unsaid"            1 'git diff -z --name-only --no-relative --ignore-submodules=none a b'
one "diff, relative unsaid"           1 'git diff -z --name-only --no-renames --ignore-submodules=none a b'
one "diff --quiet, an outside diff"   1 'if git diff --quiet --ignore-submodules=none a b; then'
one "a patch, colour and textconv"    1 'git diff --no-ext-diff --no-renames --no-relative --ignore-submodules=none a b'
one "log, the signature"              1 'git log --format=%H a..b'
one "log, no format"                  1 'git log --no-show-signature a..b'
one "show of a commit"                1 'git show --format=%s HEAD'
one "a second read on the line"       1 'git ls-files -z; git ls-files'
one "a continued line"                1 'git diff \
  --name-only a b'
one "an option of git first"          1 'git --no-replace-objects -C "${r}" log --format=%H'
one "a hook"                          1 'git ls-files' hooks/h
one "a library with no shebang"       1 'git ls-files' scripts/lib/l.sh '# shellcheck shell=bash'
# Each option of a patch is asked for (review 1 F5), and of a status or a diff
# the submodules (F1).
patch="--no-ext-diff --no-textconv --no-color --no-relative --no-renames --ignore-submodules=none --src-prefix=a/ --dst-prefix=b/ -U3"
for o in ${patch}; do one "a patch without ${o}" 1 "git diff ${patch/"${o}"/} a b"; done
names="-z --no-relative --no-renames --ignore-submodules=none"
for o in ${names}; do one "names without ${o}" 1 "git diff --name-only ${names/"${o}"/} a b"; done
one "--raw is names"                  1 'git diff --raw a b'
one "--stat is names"                 1 'git diff --stat a b'
one "status, submodules unsaid"       1 'git status --porcelain -z --untracked-files=all'
one "diff --quiet, submodules unsaid" 1 'git diff --quiet --no-ext-diff a b'
last="git ls-files \\"; one "a continued last line" 1 "${last}"
# Review 1 F2: ordinary shell that hid the command or its options.
one "-C with a nested quote"          1 'git -C "$(dirname "$x")" ls-files'
one "-C with a folder change"         1 'n="$(git -C "$(cd "$x" && pwd)" status --porcelain)"'
one "show of a default value"         1 'git show "${1:-HEAD}"'
one "show of a default value, names"  1 'git show "${1:-HEAD}" --name-only'
one "a read inside -C"                1 'git -C "$(git ls-files)" rev-parse HEAD'
for c in diff-tree diff-index diff-files whatchanged "stash show"; do
  one "${c} --name-only"              1 "git ${c} --name-only a"
  one "${c}, by default"              1 "git ${c} a"
done
one "grep -l"                         1 'git grep -l x'
one "grep -l -z, colour"              1 'git grep -z -l x'
one "log -p"                          1 'git log --no-show-signature --format=%H -p'
one "log --stat"                      1 'git log --no-show-signature --format=%H --stat'
one "show, its patch"                 1 'git show --no-show-signature --format= HEAD'
one "log, a date in the person's form" 1 'git log --no-show-signature --format="%H %ad"'
one "git -P"                          1 'git -P log'
one "--git-dir with a space"          1 'git --git-dir "$d" log'
one "-c with a space in quotes"       1 "git -c user.name='A B' log"
one "git by its path"                 1 '/usr/bin/git ls-files'
one "a quoted command"                1 'git "ls-files"'
one "-z after --"                     1 'git ls-files -- -z'
one "a command in a quoted string"    1 "bash -c 'git ls-files'"
# The safe forms.
one "options after an argument"       0 'git diff --name-only "$(git merge-base "$a" "$b")" "$b" -z --no-renames --no-relative --ignore-submodules=none'
one "a file at a commit from git"     0 'git show "$(git rev-parse HEAD):x"'
one "a file at a default commit"      0 'git show "${1:-HEAD}:x"'
one "ls-tree -rz"                     0 'git ls-tree -rz HEAD'
one "a rename limit"                  0 'git diff -z --name-only -M90% --no-relative --ignore-submodules=none a b'
one "--raw, fixed"                    0 "git diff --raw ${names} a b"
one "--stat, fixed"                   0 "git diff --stat ${names} a b"
one "--find-renames"                  0 'git diff -z --name-only --find-renames --no-relative --ignore-submodules=none a b'
one "status -uno"                     0 'git status --porcelain -z -uno --ignore-submodules=none'
one "a comment at the end of a line"  0 'x=1 # not git ls-files'
one "show, no patch"                  0 'git show -s --no-show-signature --format=%s HEAD'
one "grep -lz"                        0 'git grep --no-color -lz x'
one "grep -q"                         0 'git grep -q x'
one "a redirect before the options"   0 'git ls-files 2>/dev/null -z'
one "log, a fixed date"               0 'git log --no-show-signature --date=short --format=%ad'
one "ls-files -z"                     0 'done < <(git -C "${root}" ls-files -z)'
one "ls-tree -z"                      0 'git ls-tree -r -z --name-only HEAD'
one "status, fixed"                   0 '[[ -z "$(git status --porcelain -z --untracked-files=all --ignore-submodules=none | tr "\0" "\n")" ]]'
one "diff names, fixed"               0 'git diff -z --name-only --no-renames --no-relative --ignore-submodules=none a b'
one "diff names, renames asked for"   0 'git diff -z --name-status -M --no-relative --ignore-submodules=none a b'
one "diff --quiet, fixed"             0 'git diff --quiet --no-ext-diff --ignore-submodules=none a b'
one "a patch, fixed"                  0 "git diff ${patch} a b"
one "log, fixed"                      0 'git log --no-show-signature --format=%H a..b'
one "a continued line, fixed"         0 'git diff -z \
  --name-only --no-renames --no-relative --ignore-submodules=none a b'
one "a file at a commit"              0 'git -C "${r}" show "${sha}:factory.yaml" 2>/dev/null'
one "rev-parse, rev-list, cat-file"   0 'git rev-parse HEAD; git rev-list --count HEAD; git cat-file -e x'
one "a comment"                       0 '  # git ls-files'
one "a test suite"                    0 'git ls-files' scripts/tests/a.test.sh
one "a file that isn't shell"         0 'git ls-files' notes.md 'text'
}
"${ROOT}/scripts/git-read-check.sh" --root "${T}" >/dev/null 2>&1; is "not a git work tree" "$?" 2
# Review 1 F6: the list of files can't be read.
cp "${R}/.git/index" "${T}/index"; printf x >"${R}/.git/index"
"${ROOT}/scripts/git-read-check.sh" --root "${R}" >/dev/null 2>&1; is "a damaged index" "$?" 2
cp "${T}/index" "${R}/.git/index"
"${ROOT}/scripts/git-read-check.sh" --root "${ROOT}" >"${T}/out" 2>&1; is "this repo is clean" "$?" 0

echo "git-read-check: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
