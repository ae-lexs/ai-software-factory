#!/usr/bin/env bash
# Tests for scripts/assignee-check.sh (#301): gh's "me" is the agent account, so
# no assign call uses it. The word is built, never written whole beside a flag,
# so this file passes the check it tests. Usage: scripts/tests/assignee-check.test.sh
set -uo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
ROOT="$(cd "${HERE}/../.." && pwd -P)"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir T
trap 'rm -rf "${T}"' EXIT
pass=0; fail=0
is() { if [[ "$2" == "$3" ]]; then pass=$((pass+1)); else echo "FAIL $1 (got '$2', want '$3')"; fail=$((fail+1)); fi; }

ME="@""me"
R="${T}/r"; mkdir -p "${R}/scripts" "${R}/docs/work/7" "${R}/third_party" "${R}/internal"; git init -q "${R}"; echo x >"${R}/README.md"
check() { git -C "${R}" add -A; "${ROOT}/scripts/assignee-check.sh" --root "${R}" >"${T}/out" 2>&1; }
one() { # NAME WANT TEXT [FILE] [LINE named]
  local f="${4:-scripts/a.sh}"
  printf 'first line\n%s\n' "$3" >"${R}/${f}"
  check; is "$1" "$?" "$2"
  if [[ "$2" == 1 ]]; then grep -qF "${f}:${5:-2}: " "${T}/out"; is "$1: names the line" "$?" 0; fi
  rm -f "${R}/${f}"
}
one "gh pr create"                    1 "gh pr create --assignee ${ME} --body-file b"
one "with an equals sign"             1 "gh pr create --assignee=${ME}"
one "in double quotes"                1 "gh pr create --assignee \"${ME}\""
one "in single quotes"                1 "gh pr create --assignee '${ME}'"
one "the short flag"                  1 "gh issue create -a ${ME}"
one "the short flag, joined"          1 "gh issue create -a${ME}"
one "an edit"                         1 "gh pr edit 7 --add-assignee ${ME}"
one "second in a list"                1 "gh pr edit 7 --add-assignee ae-lexs,${ME}"
one "in a contract"                   1 "Open it with \`gh pr create --assignee ${ME}\`." stages.md
one "in Go code"                      1 "x := \"gh pr create --assignee ${ME} --title\"" internal/p.go
one "Go arguments"                    1 "exec.Command(\"gh\", \"pr\", \"create\", \"--assignee\", \"${ME}\")" internal/p.go
one "a continued line"                1 "gh pr create --assignee \\
  ${ME}" scripts/a.sh 3
# Review 1 F2.
one "escaped quotes"                  1 "x := \"gh pr create --assignee \\\"${ME}\\\"\"" internal/p.go
one "short flags joined"              1 "gh pr create -fa ${ME}"
one "a list, each in quotes"          1 "\"--add-assignee\", \"ae-lexs\",\"${ME}\"" internal/p.go
one "a list with a blank"             1 "gh pr edit 7 --add-assignee \"ae-lexs, ${ME}\""
one "an ANSI-C quote"                 1 "gh pr create --assignee \$'${ME}'"
one "a last line with a backslash"    1 "gh pr create --assignee ${ME} \\"
one "a name with a space"             1 "gh pr create --assignee ${ME}" "scripts/a b=c.sh"
one "the owner by name"               0 "gh pr create --assignee ae-lexs"
one "a mention of the word alone"     0 "since #296 ${ME} is the agent account"
one "another login that starts so"    0 "gh pr create --assignee ${ME}lia"
one "taking the agent off"            0 "gh pr edit 7 --remove-assignee ${ME}"
one "an item's record"                0 "gh pr create --assignee ${ME}" docs/work/7/review.md
one "a vendored file"                 0 "gh pr create --assignee ${ME}" third_party/x.md
"${ROOT}/scripts/assignee-check.sh" --root "${T}" >/dev/null 2>&1; is "not a git work tree" "$?" 2
"${ROOT}/scripts/assignee-check.sh" --nope >/dev/null 2>&1; is "usage" "$?" 2
"${ROOT}/scripts/assignee-check.sh" --root "${ROOT}" >"${T}/out" 2>&1; is "this repo is clean" "$?" 0
grep -q 'scripts/assignee-check.sh' < <(MAKEFLAGS='' make -s -n -C "${ROOT}" lint); is "make lint runs it" "$?" 0

echo "assignee-check: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
