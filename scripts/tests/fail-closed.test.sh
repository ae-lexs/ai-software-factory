#!/usr/bin/env bash
# The fail-closed test table (factory#101; K1 in standards/hooks-and-checks.md).
# Reads scripts/tests/fail-closed.tsv and checks two things:
#
# 1. Registration (D1 a). Every tracked file under scripts/ (outside
#    scripts/tests/), hooks/ and .githooks/ is registered (has rows) or exempted
#    with a non-empty reason. One that is neither FAILS, naming it.
# 2. The rows. Each row's setup builds a bad input in a new temp folder, then its
#    command runs there. The row passes only when the command exits with the
#    row's (non-zero) code, its output matches the row's ERE, and no file in the
#    folder was added, removed or changed. For each script and input, every
#    case's output differs from the others' ("its own message"), except that
#    missing and unreadable may share one ("could not read"; the exit code is
#    still non-zero; factory#101 Q2).
#
# Table lines, tab-separated; nothing else is accepted (the three silent-pass
# patterns, applied to this reader: it never skips a line it can't parse, never
# stops at an unexpected line, and checks every case it documents):
#   # comment        (a '#' in column 1)       and blank lines
#   row <script> <input> <case> <setup> <command> <exit> <ERE> [known-failing factory#N]
#   exempt <script> <reason>
# <input> is file:<name>, arg:<name>, env:<name> or stdin.
# <case> is one of:
#   missing | unreadable | empty | unexpected      (K1; D2 b)
#   stops-early   a list or table with an unexpected line in the middle: the reader
#                 must refuse, not pass on what it read before it (factory#66)
#   skips-row     a row or entry the reader can't parse: refuse, naming it, never
#                 skip it (factory#108 review I1)
#   one-form      a form of the pattern other than the common one: the check must
#                 catch it, as its standard claims (factory#108 review I2)
# A file: input needs all four K1 cases; arg:, env: and stdin need missing,
# empty and unexpected (they can't be unreadable). In the real table every
# case above is used by at least one row, so no case is vocabulary only
# (factory#101 review F2). "Its own message" compares the K1 cases only: a
# silent-pass row, or a second row of the same case, may print the message
# another row prints, since what it proves is that the reader refuses.
# Unreadable rows SKIP, visibly, when run as root: chmod 000 doesn't stop root
# (D4 a). A row marked known-failing factory#N runs; if it fails it is reported
# KNOWN, not counted, and the issue must be open (read with
# FAIL_CLOSED_ISSUE_STATE, default scripts/tracker-gh.sh issue-state; an
# unreadable state FAILS); if it passes, the stale marker FAILS (D5 c).
#
# Usage: scripts/tests/fail-closed.test.sh            the real table
#        FAIL_CLOSED_ROOT=<repo> FAIL_CLOSED_TSV=<file> (fixtures)
# Some rows run scripts that use Docker (artifact-check.sh, and claim.sh through it),
# so the suite needs Docker; the macOS CI job expects it skipped (factory#101).
# needs: docker
set -uo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2

CASES=(missing unreadable empty unexpected stops-early skips-row one-form)
pass=0; fail=0; skip=0; known=0
result() { if [[ "$1" -eq 1 ]]; then pass=$((pass+1)); printf 'PASS %s\n' "$2"; else fail=$((fail+1)); printf 'FAIL %s\n' "$2"; fi; }

is_case() { local c; for c in "${CASES[@]}"; do [[ "$c" == "$1" ]] && return 0; done; return 1; }

# check_table ROOT TSV WORK [all-cases]: everything above, through result().
# WORK is a folder for the rows' temp folders; all-cases (the real table) also
# fails a case no row uses.
check_table() {
  local root="$1" tsv="$2" work="$3" all="${4:-}" n=0 lines line kind f1 f2 f3 f4 f5 f6 f7 extra
  local -a fields
  local registered="" exempted="" keys=""
  if ! [[ -f "${tsv}" && -r "${tsv}" ]]; then result 0 "the table ${tsv##*/} can be read"; return; fi
  lines="$(awk 'END{print NR}' "${tsv}")" || { result 0 "the table can be counted"; return; }
  local rows=()
  while IFS= read -r line || [[ -n "${line}" ]]; do
    n=$((n+1))
    [[ -z "${line}" || "${line}" == \#* ]] && continue
    IFS=$'\t' read -r -a fields <<<"${line}"
    kind="${fields[0]}"
    case "${kind}" in
      exempt)
        if [[ ${#fields[@]} -ne 3 || -z "${fields[1]}" || -z "${fields[2]// /}" ]]; then
          result 0 "table line ${n}: an exemption needs a script and a non-empty reason: ${line}"; continue
        fi
        exempted+="${fields[1]}"$'\n' ;;
      row)
        if [[ ${#fields[@]} -ne 8 && ${#fields[@]} -ne 9 ]]; then
          result 0 "table line ${n}: a row has 8 or 9 tab-separated fields, this has ${#fields[@]}: ${line}"; continue
        fi
        f1="${fields[1]}"; f2="${fields[2]}"; f3="${fields[3]}"; f6="${fields[6]}"; extra="${fields[8]:-}"
        if [[ -z "${f1}" || ! "${f2}" =~ ^(file|arg|env):[^[:space:]]+$|^stdin$ ]]; then
          result 0 "table line ${n}: bad script or input (file:|arg:|env:<name>|stdin): ${line}"; continue
        fi
        if ! is_case "${f3}"; then result 0 "table line ${n}: unknown case '${f3}' (not one of ${CASES[*]}): ${line}"; continue; fi
        if [[ ! "${f6}" =~ ^[1-9][0-9]*$ ]]; then result 0 "table line ${n}: the exit code must be non-zero: ${line}"; continue; fi
        if [[ -n "${extra}" && ! "${extra}" =~ ^known-failing\ factory#[0-9]+$ ]]; then
          result 0 "table line ${n}: the ninth field must be 'known-failing factory#N': ${line}"; continue
        fi
        if [[ -z "${fields[4]}" || -z "${fields[5]}" || -z "${fields[7]}" ]]; then
          result 0 "table line ${n}: setup, command and ERE must not be empty: ${line}"; continue
        fi
        registered+="${f1}"$'\n'; keys+="${f1}"$'\t'"${f2}"$'\t'"${f3}"$'\n'
        rows+=("${n}"$'\t'"${line}") ;;
      *) result 0 "table line ${n}: not a comment, a blank, a row or an exemption: ${line}" ;;
    esac
  done < "${tsv}"
  # stops-early, applied to this reader: every line was read.
  if [[ "${n}" -eq "${lines}" ]]; then r=1; else r=0; fi
  result "${r}" "the table was read to its end (${n} of ${lines} lines)"

  # 1. Registration.
  local pop
  pop="$(git -C "${root}" ls-files -- scripts hooks .githooks)" || { result 0 "the population can be listed (git ls-files)"; return; }
  [[ -n "${pop}" ]] || { result 0 "the population is not empty"; return; }
  while IFS= read -r f; do
    [[ "${f}" == scripts/tests/* ]] && continue
    if grep -qxF -- "${f}" <<<"${registered}${exempted}"; then r=1; else r=0; fi
    result "${r}" "registered or exempted: ${f}"
  done <<<"${pop}"
  while IFS= read -r f; do
    [[ -n "${f}" ]] || continue
    if grep -qxF -- "${f}" <<<"${pop}"; then r=1; else r=0; fi
    result "${r}" "listed in the table and tracked: ${f}"
  done < <(printf '%s' "${registered}${exempted}" | sort -u)
  # Every input has its K1 cases.
  local need c key
  while IFS=$'\t' read -r f1 f2; do
    [[ -n "${f1}" ]] || continue
    if [[ "${f2}" == file:* ]]; then need="missing unreadable empty unexpected"; else need="missing empty unexpected"; fi
    for c in ${need}; do
      key="${f1}"$'\t'"${f2}"$'\t'"${c}"
      if grep -qxF -- "${key}" <<<"${keys}"; then r=1; else r=0; fi
      result "${r}" "${f1} ${f2} has a ${c} row"
    done
  done < <(printf '%s' "${keys}" | cut -f1,2 | sort -u)
  # Every defined case is used by a row (review F2).
  if [[ "${all}" == all-cases ]]; then
    for c in "${CASES[@]}"; do
      if cut -f3 <<<"${keys}" | grep -qxF -- "${c}"; then r=1; else r=0; fi
      result "${r}" "the case '${c}' is used by at least one row"
    done
  fi

  # 2. The rows.
  local d out rc before after outs="" row ln state pending="" kfall=""
  for row in "${rows[@]+"${rows[@]}"}"; do
    ln="${row%%$'\t'*}"; IFS=$'\t' read -r -a fields <<<"${row#*$'\t'}"
    f1="${fields[1]}"; f2="${fields[2]}"; f3="${fields[3]}"; f4="${fields[4]}"; f5="${fields[5]}"; f6="${fields[6]}"; f7="${fields[7]}"; extra="${fields[8]:-}"
    if [[ "${f3}" == unreadable && "$(id -u)" -eq 0 ]]; then
      skip=$((skip+1)); printf 'SKIP line %s: %s %s unreadable (running as root)\n' "${ln}" "${f1}" "${f2}"; continue
    fi
    tmp_dir d "${work}"
    if ! ( cd "${d}" && ROOT="${root}" FX="${d}" bash -c "${f4}" ) >"${work}/setup.log" 2>&1; then
      result 0 "line ${ln}: ${f1} ${f2} ${f3}: setup failed: $(tail -n 2 "${work}/setup.log" | tr '\n' ' ')"; continue
    fi
    before="$(cd "${d}" && find . -print0 | sort -z | xargs -0 ls -ld 2>/dev/null; find . -type f -print0 | sort -z | xargs -0 cksum 2>/dev/null)"
    out="$(cd "${d}" && ROOT="${root}" FX="${d}" bash -c "${f5}" 2>&1 </dev/null)"; rc=$?
    after="$(cd "${d}" && find . -print0 | sort -z | xargs -0 ls -ld 2>/dev/null; find . -type f -print0 | sort -z | xargs -0 cksum 2>/dev/null)"
    local ok=1 why=""
    [[ ${rc} -eq ${f6} ]] || { ok=0; why="exit ${rc}, want ${f6}"; }
    [[ ${ok} -eq 1 ]] && ! grep -qE -- "${f7}" <<<"${out}" && { ok=0; why="output does not match /${f7}/"; }
    [[ ${ok} -eq 1 && "${before}" != "${after}" ]] && { ok=0; why="the command wrote in the fixture folder"; }
    outs+="${f1}"$'\t'"${f2}"$'\t'"${f3}"$'\t'"${out//${d}/FX}"$'\x1e'
    chmod -R u+rwX "${d}" 2>/dev/null
    if [[ -n "${extra}" ]]; then
      local issue="${extra##*#}"
      state="$(${FAIL_CLOSED_ISSUE_STATE:-"${HERE}/tracker-gh.sh" issue-state} ae-lexs/ai-software-factory "${issue}" 2>/dev/null)" || state=""
      [[ "${state}" == OPEN ]] && kfall+="${f1}"$'\t'"${f2}"$'\t'"${f3}"$'\n'
      if [[ ${ok} -eq 1 ]]; then
        # Refuses: stale, unless its message is shared with another case (checked below).
        if [[ "${state}" == OPEN ]]; then pending+="${ln}"$'\t'"${f1}"$'\t'"${f2}"$'\t'"${f3}"$'\t'"${extra}"$'\n'
        else result 0 "line ${ln}: '${extra}' names an issue that is ${state:-unreadable}, not open"; fi
      elif [[ "${state}" == OPEN ]]; then known=$((known+1)); printf 'KNOWN line %s: %s %s %s (%s): %s\n' "${ln}" "${f1}" "${f2}" "${f3}" "${extra}" "${why}"
      elif [[ -z "${state}" ]]; then result 0 "line ${ln}: cannot read the state of factory#${issue} for '${extra}'"
      else result 0 "line ${ln}: '${extra}' names an issue that is ${state}, not open"; fi
      continue
    fi
    if [[ ${ok} -eq 0 ]]; then printf '%s\n' "${out}" | head -n 5 | sed 's/^/  | /'; fi
    result "${ok}" "line ${ln}: ${f1} ${f2} ${f3} refuses${why:+ (${why})}"
  done
  # Its own message: per script and input, the K1 case outputs differ (two rows
  # of the same case, and the silent-pass cases, are not compared).
  local dup
  dup="$(printf '%s' "${outs}" | awk -v RS=$'\x1e' -F'\t' 'NF>=4 && $3 ~ /^(missing|unreadable|empty|unexpected)$/ { k=$1 FS $2 FS $4; if (k in seen && seen[k] != $3 && !((seen[k] == "missing" && $3 == "unreadable") || (seen[k] == "unreadable" && $3 == "missing"))) print $1 "\t" $2 "\t" seen[k] "\t" $3; else if (!(k in seen)) seen[k]=$3 }')"
  # A shared message is KNOWN when one of the two rows is marked known-failing
  # (an open issue); a known-failing row that refuses with its own message is stale.
  local ds di da db used="" rest_dup="" pl pk px
  while IFS=$'\t' read -r ds di da db; do
    [[ -n "${ds}" ]] || continue
    if grep -qxF -- "${ds}"$'\t'"${di}"$'\t'"${da}" <<<"${kfall}" \
      || grep -qxF -- "${ds}"$'\t'"${di}"$'\t'"${db}" <<<"${kfall}"; then
      known=$((known+1)); printf 'KNOWN %s %s: %s and %s print the same message\n' "${ds}" "${di}" "${da}" "${db}"
      used+="${ds}"$'\t'"${di}"$'\t'"${da}"$'\n'"${ds}"$'\t'"${di}"$'\t'"${db}"$'\n'
    else rest_dup+="${ds} ${di}: ${da} and ${db} print the same message"$'\n'; fi
  done <<<"${dup}"
  while IFS=$'\t' read -r pl ds di da px; do
    [[ -n "${pl}" ]] || continue
    pk="${ds}"$'\t'"${di}"$'\t'"${da}"
    grep -qxF -- "${pk}" <<<"${used}" || result 0 "line ${pl}: ${ds} ${di} ${da} passes: remove its stale '${px}'"
  done <<<"${pending}"
  dup="${rest_dup%$'\n'}"
  if [[ -z "${dup}" ]]; then r=1; else r=0; fi
  result "${r}" "every case of an input has its own message${dup:+: ${dup//$'\n'/; }}"
}

# --- Fixtures: the reader, the registration check and the row checks --------
tmp_dir W
trap 'chmod -R u+rwX "${W}" 2>/dev/null; rm -rf "${W}"' EXIT
T=$'\t'
# fx NAME EXPECT TSV FILE...: a git repo holding FILEs (empty scripts), the TSV;
# EXPECT is "pass" or a fixed string a FAIL line must contain.
fx() {
  local name="$1" expect="$2" tsv="$3" d out rc f; shift 3
  d="${W}/fx-${name}"; mkdir -p "${d}/repo" "${d}/work" || { result 0 "fixture ${name}: setup"; return; }
  git -C "${d}/repo" init -q || { result 0 "fixture ${name}: git init"; return; }
  for f in "$@"; do
    if ! { mkdir -p "${d}/repo/$(dirname "${f}")" && printf '#!/bin/sh\n' >"${d}/repo/${f}"; }; then result 0 "fixture ${name}: setup"; return; fi
  done
  [[ $# -eq 0 ]] || git -C "${d}/repo" add -- "$@" || { result 0 "fixture ${name}: git add"; return; }
  printf '%s' "${tsv}" >"${d}/t.tsv"
  out="$(check_table "${d}/repo" "${d}/t.tsv" "${d}/work" "${FX_ALL_CASES:+all-cases}")"
  if grep -q '^FAIL' <<<"${out}"; then rc=1; else rc=0; fi
  if [[ "${expect}" == pass ]]; then
    if [[ ${rc} -eq 0 ]]; then r=1; else r=0; grep '^FAIL' <<<"${out}" | sed 's/^/  /'; fi
    result "${r}" "fixture ${name}: passes"
  else
    if [[ ${rc} -ne 0 ]] && grep '^FAIL' <<<"${out}" | grep -qF -- "${expect}"; then r=1; else r=0; printf '  %s\n' "${out//$'\n'/$'\n'  }"; fi
    result "${r}" "fixture ${name}: fails with '${expect}'"
  fi
}
# A reader script for the row fixtures: refuses a missing, unreadable, empty or
# 'bad' file, each with its own message. GOODR rows for it pass.
# shellcheck disable=SC2016  # the fixture commands expand in the row's shell
{
R='f="$1"; [ -e "$f" ] || { echo "r: missing $f" >&2; exit 2; }; [ -r "$f" ] || { echo "r: unreadable $f" >&2; exit 2; }; [ -s "$f" ] || { echo "r: empty $f" >&2; exit 2; }; ! grep -vqx ok "$f" || { echo "r: unexpected $f" >&2; exit 2; }'
row() { printf 'row\t%s\t%s\t%s\t%s\t%s\t%s\t%s%s\n' "$1" "$2" "$3" "$4" "$5" "$6" "$7" "${8:+${T}$8}"; }
GOODR="$(row scripts/r.sh file:in missing ':' "sh -c '${R}' _ in" 2 'r: missing'
row scripts/r.sh file:in unreadable 'echo ok > in; chmod 000 in' "sh -c '${R}' _ in" 2 'r: unreadable'
row scripts/r.sh file:in empty ': > in' "sh -c '${R}' _ in" 2 'r: empty'
row scripts/r.sh file:in unexpected 'echo bad > in' "sh -c '${R}' _ in" 2 'r: unexpected')"
fx good pass "${GOODR}" scripts/r.sh
P=(scripts/a.sh hooks/h .githooks/g scripts/lib/l.sh)
EX="exempt${T}scripts/a.sh${T}reads nothing"$'\n'"exempt${T}hooks/h${T}x"$'\n'"exempt${T}.githooks/g${T}x"$'\n'"exempt${T}scripts/lib/l.sh${T}x"
fx population-all-exempt pass "${EX}" "${P[@]}" scripts/tests/t.test.sh
# Registration, each form of the population (one-form applied to the check).
for f in "${P[@]}"; do
  fx "unregistered-${f//\//_}" "registered or exempted: ${f}" "$(grep -vF "${T}${f}${T}" <<<"${EX}")" "${P[@]}"
done
fx exempt-empty-reason 'non-empty reason' "exempt${T}scripts/a.sh${T} " scripts/a.sh
fx listed-not-tracked 'listed in the table and tracked: scripts/gone.sh' "${EX}"$'\n'"exempt${T}scripts/gone.sh${T}x" "${P[@]}"
fx missing-k1-case 'file:in has a unexpected row' "$(head -n 3 <<<"${GOODR}")" scripts/r.sh
# The rows.
fx row-accepts-bad-input 'refuses (exit 0, want 2)' "$(sed '4s/echo bad/echo ok/' <<<"${GOODR}")" scripts/r.sh
fx row-wrong-message 'output does not match' "$(sed '3s/r: empty/r: nope/' <<<"${GOODR}")" scripts/r.sh
fx row-writes 'wrote in the fixture folder' "$(sed "4s|sh -c '|sh -c 'touch new; |" <<<"${GOODR}")" scripts/r.sh
fx same-message 'print the same message' "$(sed "3s|sh -c '.*' _ in|sh -c 'echo \"r: missing in\" >\&2; exit 2'|; 3s/r: empty/r: missing/" <<<"${GOODR}")" scripts/r.sh
# Q2: missing and unreadable may share a message; empty may not share it.
fx missing-unreadable-share pass "$(sed "2s|sh -c '.*' _ in|sh -c 'echo \"r: missing in\" >\&2; exit 2'|; 2s/r: unreadable/r: missing/" <<<"${GOODR}")" scripts/r.sh
# The three silent-pass patterns, applied to this reader.
fx skips-row 'table line 5: a row has 8 or 9' "${GOODR}"$'\n'"row${T}scripts/r.sh${T}file:in" scripts/r.sh
fx stops-early 'table line 2: not a comment, a blank, a row or an exemption' "$(head -n 1 <<<"${GOODR}")"$'\n'"garbage line"$'\n'"$(tail -n 3 <<<"${GOODR}")" scripts/r.sh
fx unknown-case "unknown case 'absent'" "${GOODR}"$'\n'"$(row scripts/r.sh file:in absent ':' 'false' 1 x)" scripts/r.sh
fx exit-zero 'exit code must be non-zero' "${GOODR}"$'\n'"$(row scripts/r.sh file:in missing ':' 'false' 0 x)" scripts/r.sh
# known-failing (D5 c).
printf '#!/bin/sh\necho OPEN\n' >"${W}/open"; printf '#!/bin/sh\necho CLOSED\n' >"${W}/closed"; printf '#!/bin/sh\nexit 1\n' >"${W}/broken"; chmod +x "${W}/open" "${W}/closed" "${W}/broken"
KF="$(sed '4s/echo bad/echo ok/' <<<"${GOODR}" | sed '4s/$/\tknown-failing factory#7/')"
FAIL_CLOSED_ISSUE_STATE="${W}/open" fx known-failing-open pass "${KF}" scripts/r.sh
FAIL_CLOSED_ISSUE_STATE="${W}/closed" fx known-failing-closed 'names an issue that is CLOSED' "${KF}" scripts/r.sh
FAIL_CLOSED_ISSUE_STATE="${W}/broken" fx known-failing-unreadable 'cannot read the state of factory#7' "${KF}" scripts/r.sh
FAIL_CLOSED_ISSUE_STATE="${W}/open" fx known-failing-shared-message pass "$(sed "3s|sh -c '.*' _ in|sh -c 'echo \"r: unexpected in\" >\&2; exit 2'|; 3s/r: empty/r: unexpected/; 3s/$/\tknown-failing factory#7/" <<<"${GOODR}")" scripts/r.sh
FAIL_CLOSED_ISSUE_STATE="${W}/open" fx known-failing-shared-and-failing pass "$(sed "3s|sh -c '.*' _ in|sh -c 'echo \"r: unexpected in\" >\&2; exit 2'|; 3s/r: empty/r: nope/; 3s/$/\tknown-failing factory#7/" <<<"${GOODR}")" scripts/r.sh
FAIL_CLOSED_ISSUE_STATE="${W}/open" fx known-failing-stale 'remove its stale' "$(sed '4s/$/\tknown-failing factory#7/' <<<"${GOODR}")" scripts/r.sh
# Every defined case is used by a row (review F2): the K1 rows alone leave the
# three silent-pass cases unused; one row for each of them passes.
FX_ALL_CASES=1 fx case-unused "the case 'stops-early' is used by at least one row" "${GOODR}" scripts/r.sh
SP="$(row scripts/r.sh file:in stops-early 'printf "ok\nbad\n" > in' "sh -c '${R}' _ in" 2 'r: unexpected'
row scripts/r.sh file:in skips-row 'echo bad > in' "sh -c '${R}' _ in" 2 'r: unexpected'
row scripts/r.sh file:in one-form ': > in' "sh -c '${R}' _ in" 2 'r: empty')"
FX_ALL_CASES=1 fx every-case-used pass "${GOODR}"$'\n'"${SP}" scripts/r.sh
}
fx no-table-rows 'population is not empty' ''
out="$(check_table "${W}" "${W}/absent.tsv" "${W}")"
grep -qF 'can be read' <<<"${out}" && r=1 || r=0
result "${r}" "fixture no-table: fails with 'can be read'"

# --- The real table -----------------------------------------------------------
ROOT_DIR="${FAIL_CLOSED_ROOT:-${HERE}/..}"
mkdir -p "${W}/real" || exit 2
check_table "${ROOT_DIR}" "${FAIL_CLOSED_TSV:-${HERE}/tests/fail-closed.tsv}" "${W}/real" all-cases

printf 'fail-closed: %d passed, %d failed, %d skipped (root), %d known-failing\n' "${pass}" "${fail}" "${skip}" "${known}"
[[ "${fail}" -eq 0 ]]
