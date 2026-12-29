#!/usr/bin/env bash
# Tests for scripts/heredoc-check.sh (#290): bash 3.2, the macOS version, writes a
# here-document's temp file outside TMPDIR, so no factory script uses one.
set -uo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
ROOT="$(cd "${HERE}/../.." && pwd -P)"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir T
trap 'rm -rf "${T}"' EXIT
pass=0; fail=0
is() { if [[ "$2" == "$3" ]]; then pass=$((pass+1)); else echo "FAIL $1 (got '$2', want '$3')"; fail=$((fail+1)); fi; }

R="${T}/r"; mkdir -p "${R}/scripts/tests" "${R}/scripts/lib"; git init -q "${R}"
check() { git -C "${R}" add -A; "${ROOT}/scripts/heredoc-check.sh" --root "${R}" >"${T}/out" 2>&1; }
one() { # NAME WANT LINE [FILE] [FIRST LINE]
  local f="${4:-scripts/a.sh}"
  printf '%s\n%s\n' "${5:-#!/usr/bin/env bash}" "$3" >"${R}/${f}"
  check; is "$1" "$?" "$2"
  if [[ "$2" == 1 ]]; then grep -q "^${f}:2: " "${T}/out"; is "$1: names the line" "$?" 0; fi
  rm -f "${R}/${f}"
}
# shellcheck disable=SC2016  # the fixtures are shell text, not expanded here
{
one "a here-string"                       1 'grep -q x <<<"${a}"'
one "a here-document"                     1 'cat <<EOF'
one "a quoted delimiter"                  1 "cat <<'EOF'"
one "a double-quoted delimiter"           1 'cat <<"EOF"'
one "an escaped delimiter"                1 'cat <<\EOF'
one "a tab-stripped here-document"        1 'cat <<-EOF'
one "a blank before the delimiter"        1 'cat << EOF'
one "a library with no shebang"           1 'cat <<EOF' scripts/lib/l.sh '# shellcheck shell=bash'
one "a comment"                           0 '  # cat <<EOF, or <<<"x"'
one "a process substitution"              0 'grep -q x < <(printf "%s\n" "${a}")'
one "the token in quotes"                 0 '[[ "${t}" == "<<" ]]'
one "a test suite"                        0 'cat <<EOF' scripts/tests/a.test.sh
one "a file that isn't shell"             0 'cat <<EOF' notes.md 'text'
}
"${ROOT}/scripts/heredoc-check.sh" --root "${T}" >/dev/null 2>&1; is "not a git work tree" "$?" 2
"${ROOT}/scripts/heredoc-check.sh" --root "${ROOT}" >"${T}/out" 2>&1; is "this repo is clean" "$?" 0

echo "heredoc-check: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
