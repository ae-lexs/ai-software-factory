#!/usr/bin/env bash
# Tests for scripts/public-artifact-check.sh, on fixture texts and deny files.
# The check fails closed: without its private-name deny file it can't tell a
# clean text from one naming a private note, so it refuses to run (factory#18).
# Usage: scripts/tests/public-artifact-check.test.sh
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
# shellcheck source=/dev/null  # scripts/lib/tmp.sh, a dynamic path (as in factory-config.sh)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2   # tmp_dir / tmp_file (#68)
tmp_dir T; trap 'rm -rf "${T}"' EXIT
printf 'See the design doc and PR #12.\n'            >"${T}/clean.txt"
printf 'Details are in the Secret Garden note.\n'   >"${T}/private.txt"
printf 'See [[Some Note]] for details.\n'           >"${T}/wiki.txt"
printf '# private names\nsecret garden\n'           >"${T}/deny.txt"
printf '# no private names in this project\n'       >"${T}/empty-deny.txt"
printf 'secret garden'                              >"${T}/deny-no-newline.txt"   # last line, no newline
mkdir "${T}/deny-dir"
printf 'secret garden\n(unclosed\n'               >"${T}/deny-bad-regex.txt"  # second line is an invalid ERE
mkdir "${T}/input-dir"

pass=0; fail=0
check() { # name want-exit deny-mode file
  local name="$1" want="$2" mode="$3" file="$4" rc out s
  case "${mode}" in
    unset) out="$(env -u PUBLIC_ARTIFACT_DENY_FILE "${HERE}/public-artifact-check.sh" "${file}" 2>&1)"; rc=$? ;;
    *)     out="$(PUBLIC_ARTIFACT_DENY_FILE="${mode}" "${HERE}/public-artifact-check.sh" "${file}" 2>&1)"; rc=$? ;;
  esac
  if [[ ${rc} -eq ${want} ]]; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi
  printf '%-4s %-46s want=%s got=%s\n' "${s}" "${name}" "${want}" "${rc}"
  [[ ${s} == PASS ]] || sed 's/^/       /' <<<"${out}"
}

# Fail closed: no deny file, no verdict.
check "deny file unset: refuses (private text)"   2 unset           "${T}/private.txt"
check "deny file unset: refuses (clean text)"     2 unset           "${T}/clean.txt"
check "deny file empty string: refuses"           2 ""              "${T}/private.txt"
check "deny file missing: refuses"                2 "${T}/nope.txt" "${T}/clean.txt"
check "deny file is a directory: refuses"         2 "${T}/deny-dir" "${T}/private.txt"
check "deny path whitespace only: refuses"        2 "   "           "${T}/private.txt"
check "deny file without final newline: name loads" 1 "${T}/deny-no-newline.txt" "${T}/private.txt"
# With the file, the check works as before.
check "private name found"                        1 "${T}/deny.txt" "${T}/private.txt"
check "clean text passes"                         0 "${T}/deny.txt" "${T}/clean.txt"
check "wiki-link found (built-in pattern)"        1 "${T}/deny.txt" "${T}/wiki.txt"
check "empty deny file (explicit): clean passes"  0 "${T}/empty-deny.txt" "${T}/clean.txt"

# Every input is checked, or the check refuses (factory#20). Stdin was read by
# the first pattern only; grep errors (missing input, invalid pattern) counted
# as "no match", so each of these passed as clean.
stdin_check() { # name want-exit text [args...]
  local name="$1" want="$2" text="$3" rc out s; shift 3
  out="$(printf '%s\n' "${text}" | PUBLIC_ARTIFACT_DENY_FILE="${T}/deny.txt" "${HERE}/public-artifact-check.sh" "$@" 2>&1)"; rc=$?
  if [[ ${rc} -eq ${want} ]]; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi
  printf '%-4s %-46s want=%s got=%s\n' "${s}" "${name}" "${want}" "${rc}"
  [[ ${s} == PASS ]] || sed 's/^/       /' <<<"${out}"
}
stdin_check "stdin: private name found"                  1 'Details are in the Secret Garden note.' -
stdin_check "stdin: clean text passes"                   0 'See the design doc and PR #12.' -
stdin_check "stdin given twice: refuses"                 2 'See the design doc and PR #12.' - -
check "input file missing: refuses"               2 "${T}/deny.txt" "${T}/no-such-input.txt"
check "input is a directory: refuses"             2 "${T}/deny.txt" "${T}/input-dir"
check "invalid deny pattern: refuses"             2 "${T}/deny-bad-regex.txt" "${T}/clean.txt"

# Review F1: a NUL byte made BSD grep print "Binary file <temp path> matches",
# so the message named the temporary copy instead of `-`. Output names `-`
# with a line number, never the temp path.
out="$(printf 'Details are in the Secret Garden note.\0bin\n' | PUBLIC_ARTIFACT_DENY_FILE="${T}/deny.txt" "${HERE}/public-artifact-check.sh" - 2>&1)"; rc=$?
if [[ ${rc} -eq 1 && "${out}" == *"-:1: matches"* && "${out}" != *tmp* && "${out}" != *Binary* ]]; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi
printf '%-4s %-46s want=%s got=%s\n' "${s}" "stdin with a NUL byte: names -, no temp path" 1 "${rc}"
[[ ${s} == PASS ]] || sed 's/^/       /' <<<"${out}"
# Review F2: stdin that can't be read is "cannot run" (2), not "found" (1).
out="$(PUBLIC_ARTIFACT_DENY_FILE="${T}/deny.txt" "${HERE}/public-artifact-check.sh" - <&- 2>&1)"; rc=$?
if [[ ${rc} -eq 2 ]]; then pass=$((pass+1)); s=PASS; else fail=$((fail+1)); s=FAIL; fi
printf '%-4s %-46s want=%s got=%s\n' "${s}" "stdin closed: refuses" 2 "${rc}"
[[ ${s} == PASS ]] || sed 's/^/       /' <<<"${out}"

echo "public-artifact-check: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
