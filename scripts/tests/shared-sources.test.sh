#!/usr/bin/env bash
# Shared sources read correctly in any repo (factory#108; the "Shared scripts"
# section of standards/hooks-and-checks.md). The table is read from that section:
#   every line of the section that starts with '|' is a table line. The first is
#   the header (File | Used by), the second the separator; every other one is a
#   row whose File cell is one or more backticked relative paths, comma-separated,
#   and whose Used by cell is not empty. A line in any other shape FAILS, naming
#   its line number and text (factory#108 review I1, K1: never skipped).
# For every listed file:
#   (a) the file exists and can be read;
#   (b) it carries no bare issue reference: a '#' and digits not preceded by a
#       letter, digit, '_', '/', '#' or '-' (write factory#68, not #68: copied
#       into another repo, #68 names that repo's issue). '${#1}' or '#336699'
#       also match: the check fails safe, so reword such a line.
# The test checks the table and the bare-reference pattern only. Whether a
# shared script loads a file that is not in the table is not checked here
# (factory#108 fallback landing; the load check is follow-up work).
# An unreadable standard, a missing section or a table with no rows fails (K1).
# Fixtures pin the pattern and the table reader.
# Usage: scripts/tests/shared-sources.test.sh
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
ROOT="${HERE}/.."
STD_REL="standards/hooks-and-checks.md"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
pass=0; fail=0
result() { # ok name
  if [[ "$1" -eq 1 ]]; then pass=$((pass+1)); printf 'PASS %s\n' "$2"; else fail=$((fail+1)); printf 'FAIL %s\n' "$2"; fi
}
# The pattern, as an ERE for grep -E.
BARE='(^|[^A-Za-z0-9_/#-])#[0-9]+'
is_bare() { printf '%s\n' "$1" | grep -qE -- "${BARE}"; }

# --- The table reader --------------------------------------------------------
BT='`'
CELL_PATH="${BT}[A-Za-z0-9._/-]+${BT}"
ROW_RE="^[[:space:]]*\\|[[:space:]]*(${CELL_PATH}([[:space:]]*,[[:space:]]*${CELL_PATH})*)[[:space:]]*\\|([^|]*[^|[:space:]][^|]*)\\|[[:space:]]*\$"
HEAD_RE='^[[:space:]]*\|[[:space:]]*File[[:space:]]*\|[[:space:]]*Used by[[:space:]]*\|[[:space:]]*$'
SEP_RE='^[[:space:]]*\|[[:space:]]*:?-+:?[[:space:]]*\|[[:space:]]*:?-+:?[[:space:]]*\|[[:space:]]*$'

# read_table STD: prints "OK<TAB>path" per listed path, "BAD<TAB>message" per line
# it can't parse.
read_table() {
  local std="$1" n line i=0 cell p
  while IFS=$'\t' read -r n line; do
    i=$((i+1))
    if [[ "${i}" -eq 1 ]]; then
      [[ "${line}" =~ ${HEAD_RE} ]] || printf 'BAD\tline %s is not the header "| File | Used by |": %s\n' "${n}" "${line}"
      continue
    fi
    if [[ "${i}" -eq 2 ]]; then
      [[ "${line}" =~ ${SEP_RE} ]] || printf 'BAD\tline %s is not the separator row: %s\n' "${n}" "${line}"
      continue
    fi
    if [[ ! "${line}" =~ ${ROW_RE} ]]; then
      printf 'BAD\tline %s: cannot read the row (File cell must be backticked relative paths, comma-separated; two cells): %s\n' "${n}" "${line}"
      continue
    fi
    cell="${BASH_REMATCH[1]}"
    while IFS= read -r p; do
      p="${p//${BT}/}"
      if [[ "${p}" == /* || "/${p}/" == */../* || "/${p}/" == */./* ]]; then
        printf 'BAD\tline %s: path %s is not a plain repo-relative path: %s\n' "${n}" "${p}" "${line}"
      else
        printf 'OK\t%s\n' "${p}"
      fi
    done < <(printf '%s\n' "${cell}" | grep -oE "${CELL_PATH}")
  done < <(awk '/^## Shared scripts[[:space:]]*$/ {s=1; next} s && /^## / {s=0} s && /^[[:space:]]*\|/ {print NR "\t" $0}' "${std}")
}

# check_tree ROOT: (a) and (b) for the table in ROOT/STD_REL, through result().
check_tree() {
  local root="$1" kind msg f p hits r rows=() files=()
  if ! [[ -f "${root}/${STD_REL}" && -r "${root}/${STD_REL}" ]]; then
    result 0 "the standard ${STD_REL} can be read"; return
  fi
  while IFS= read -r msg; do rows+=("${msg}"); done < <(read_table "${root}/${STD_REL}")
  for msg in "${rows[@]+"${rows[@]}"}"; do
    kind="${msg%%$'\t'*}"; msg="${msg#*$'\t'}"
    if [[ "${kind}" == OK ]]; then files+=("${msg}"); else result 0 "table: ${msg}"; fi
  done
  result "$(( ${#files[@]} > 0 ))" "the shared-scripts table lists files (${#files[@]})"
  [[ ${#files[@]} -gt 0 ]] || return
  for f in "${files[@]}"; do
    p="${root}/${f}"
    if [[ -f "${p}" && -r "${p}" ]]; then r=1; else r=0; fi
    result "${r}" "(a) ${f} exists and is readable"
    [[ "${r}" -eq 1 ]] || continue
    hits="$(grep -nE -- "${BARE}" "${p}")"
    case $? in
      0) r=0; printf '%s\n' "${hits}" | sed "s|^|  ${f}:|" ;;
      1) r=1 ;;
      *) r=0; echo "  grep failed on ${f}" ;;
    esac
    result "${r}" "(b) ${f} has no bare issue reference"
  done
}

# --- The pattern itself ------------------------------------------------------
for line in '# cites #68 here' '(#77 review F1)' '#12 at the start'; do
  if is_bare "${line}"; then r=1; else r=0; fi
  result "${r}" "pattern: '${line}' is a bare reference"
done
for line in '# cites factory#68' 'see RMP#105' 'issues/68#issuecomment-1' 'file.sh#L12' 'a-#3' '#!/usr/bin/env bash' '# no ref'; do
  if is_bare "${line}"; then r=0; else r=1; fi
  result "${r}" "pattern: '${line}' is not a bare reference"
done

# --- Fixtures: the table reader, (a) and (b) ---------------------------------
tmp_dir FX
trap 'rm -rf "${FX}"' EXIT
GOOD_HEAD=$'## Shared scripts\n\n| File | Used by |\n|---|---|\n'
# run_fixture DIR NAME EXPECT: runs check_tree on DIR in a subshell; EXPECT is
# "pass", or a fixed string one FAIL line must contain.
run_fixture() {
  local d="$1" name="$2" expect="$3" out rc
  # A fixture fails when any check in it printed FAIL (counters stay this run's).
  out="$(check_tree "${d}")"
  if grep -q '^FAIL' <<<"${out}"; then rc=1; else rc=0; fi
  if [[ "${expect}" == pass ]]; then
    if [[ ${rc} -eq 0 ]]; then r=1; else r=0; printf '%s\n' "${out}" | grep '^FAIL' | sed 's/^/  /'; fi
    result "${r}" "fixture ${name}: passes"
  else
    if [[ ${rc} -ne 0 ]] && printf '%s\n' "${out}" | grep '^FAIL' | grep -qF -- "${expect}"; then r=1; else r=0; printf '%s\n' "${out}" | sed 's/^/  /'; fi
    result "${r}" "fixture ${name}: fails with '${expect}'"
  fi
}
# fixture NAME EXPECT TABLE_ROWS [path content]...: builds a tree and runs it.
fixture() {
  local name="$1" expect="$2" table="$3" d
  shift 3
  d="${FX}/${name}"
  mkdir -p "${d}/standards" || { result 0 "fixture ${name}: setup"; return; }
  printf '%s%s\n\n## Next\n' "${GOOD_HEAD}" "${table}" > "${d}/${STD_REL}" || { result 0 "fixture ${name}: setup"; return; }
  while [[ $# -ge 2 ]]; do
    { mkdir -p "$(dirname "${d}/$1")" && printf '%s\n' "$2" > "${d}/$1"; } || { result 0 "fixture ${name}: setup"; return; }
    shift 2
  done
  run_fixture "${d}" "${name}" "${expect}"
}
# The fixture bodies are shell text, not expansions.
# shellcheck disable=SC2016
{
fixture good pass $'| `scripts/a.sh`, `scripts/tests/b.sh` | x |' \
  scripts/a.sh $'#!/usr/bin/env bash\n# cites factory#68' \
  scripts/tests/b.sh $'#!/usr/bin/env bash\necho ok'
fixture missing-file '(a) scripts/a.sh exists and is readable' '| `scripts/a.sh` | x |'
fixture bare-ref '(b) scripts/a.sh has no bare issue reference' '| `scripts/a.sh` | x |' scripts/a.sh '# see #5'
# I1: a row the reader can't parse fails, naming the row.
fixture row-no-backticks 'table: line 5: cannot read the row' '| scripts/new.sh | x |' scripts/new.sh '# see #5'
fixture row-no-space-after-pipe 'table: line 6: cannot read the row' $'|`scripts/a.sh`| x |\n| scripts/new.sh | x |' scripts/a.sh 'ok' scripts/new.sh '# see #5'
fixture row-empty-file-cell 'cannot read the row' $'|  | x |\n| `scripts/a.sh` | x |' scripts/a.sh 'ok'
fixture row-empty-used-by 'cannot read the row' '| `scripts/a.sh` |  |' scripts/a.sh 'ok'
fixture row-three-cells 'cannot read the row' '| `scripts/a.sh` | x | y |' scripts/a.sh 'ok'
fixture row-text-beside-path 'cannot read the row' '| `scripts/a.sh` (and more) | x |' scripts/a.sh 'ok'
fixture row-absolute-path 'not a plain repo-relative path' '| `/etc/a.sh` | x |'
fixture row-dotdot-path 'not a plain repo-relative path' '| `scripts/../a.sh` | x |'
}
# K1: no standard, and a table with no rows.
mkdir -p "${FX}/no-standard" && run_fixture "${FX}/no-standard" no-standard 'can be read'
fixture no-rows 'lists files (0)' ''

# --- The real table ----------------------------------------------------------
check_tree "${ROOT}"

printf 'shared-sources: %d passed, %d failed\n' "${pass}" "${fail}"
[[ "${fail}" -eq 0 ]]
