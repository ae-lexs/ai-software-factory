#!/usr/bin/env bash
# ShellCheck with a baseline (#57, standards/hooks-and-checks.md). ShellCheck
# has no baseline of its own, so this compares its findings, counted per
# (file, code), with the committed `.shellcheck-baseline`, one `<count> SC<code>
# <file>` line each (Alexis, 2026-11-29, #57 D3).
#   check   exit 1 when any (file, code) has more findings than the baseline, or
#           is new, naming each finding with its line; a lower count passes and
#           says the baseline can shrink (run `update`).
#   update  rewrite the baseline from today's findings; review its diff like code.
# The shell files are the tracked files whose first line is a sh or bash
# shebang. ShellCheck is the pinned image koalaman/shellcheck:v0.11.0 in Docker
# (D2), or the command in SHELLCHECK (tests stub it there), run with -f json1.
# Exit 0: clean against the baseline. Exit 1: new findings. Exit 2: usage, or
# ShellCheck couldn't check (its exit 2-4, or a report that isn't JSON).
#
# Usage: scripts/shellcheck-baseline.sh check|update [--root DIR]
set -uo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
IMAGE="koalaman/shellcheck:v0.11.0"
usage() { sed -n '/^# Usage:/,/^set -uo/p' "$0" | sed '$d; s/^# \{0,1\}//' >&2; exit 2; }

mode="${1:-}"; shift || true
ROOT="$(cd "${HERE}/.." && pwd -P)"
if [[ "${1:-}" == --root ]]; then ROOT="$(cd "${2:?}" && pwd -P)"; shift 2; fi
[[ $# -eq 0 && ( "${mode}" == check || "${mode}" == update ) ]] || usage
BASE="${ROOT}/.shellcheck-baseline"

cd "${ROOT}" || exit 2
files=()
while IFS= read -r f; do
  [[ -f "${f}" ]] || continue
  head -n 1 "${f}" 2>/dev/null | grep -qE '^#!.*[/ ](ba)?sh([[:space:]]|$)' && files+=("${f}")
done < <(git ls-files)

if [[ ${#files[@]} -eq 0 ]]; then report='{"comments":[]}'; src=0
elif [[ -n "${SHELLCHECK:-}" ]]; then report="$("${SHELLCHECK}" -f json1 "${files[@]}")"; src=$?
else report="$(docker run --rm -v "${ROOT}":/mnt:ro -w /mnt "${IMAGE}" -f json1 "${files[@]}")"; src=$?
fi
[[ ${src} -le 1 ]] || { echo "shellcheck-baseline: ShellCheck couldn't check (exit ${src})" >&2; exit 2; }
jq -e '.comments | type == "array"' <<<"${report}" >/dev/null 2>&1 || { echo "shellcheck-baseline: ShellCheck's report isn't JSON" >&2; exit 2; }

counts="$(jq -r '.comments | group_by([.file, .code]) | map("\(length) SC\(.[0].code) \(.[0].file)") | .[]' <<<"${report}" | LC_ALL=C sort -k3,3 -k2,2)"

if [[ "${mode}" == update ]]; then
  { echo "# ShellCheck findings that existed when the baseline was taken: <count> <code> <file>."
    echo "# Rewritten by: make lint-baseline (scripts/shellcheck-baseline.sh update). Only shrink it."
    [[ -n "${counts}" ]] && printf '%s\n' "${counts}"; } >"${BASE}"
  echo "shellcheck-baseline: wrote ${BASE#"${ROOT}"/} ($(jq '.comments | length' <<<"${report}") findings)"
  exit 0
fi

baseline="$( [[ -f "${BASE}" ]] && grep -v '^#' "${BASE}" | sed '/^$/d' )"
rc=0; shrink=0
while read -r n code file; do
  [[ -n "${n}" ]] || continue
  b="$(awk -v c="${code}" -v f="${file}" '$2 == c && $3 == f { print $1 }' <<<"${baseline}")"
  b="${b:-0}"
  if (( n > b )); then
    rc=1
    echo "shellcheck-baseline: ${file}: ${code} found ${n}, baseline ${b}:"
    jq -r --arg f "${file}" --arg c "${code#SC}" '.comments[] | select(.file == $f and (.code | tostring) == $c) | "  \(.file):\(.line):\(.column): \(.level): \(.message) [SC\(.code)]"' <<<"${report}"
  fi
done <<<"${counts}"
while read -r b code file; do
  [[ -n "${b}" ]] || continue
  n="$(awk -v c="${code}" -v f="${file}" '$2 == c && $3 == f { print $1 }' <<<"${counts}")"
  (( ${n:-0} < b )) && shrink=1
done <<<"${baseline}"
[[ ${shrink} -eq 1 ]] && echo "shellcheck-baseline: fewer findings than the baseline; it can shrink (make lint-baseline)"
[[ ${rc} -eq 0 ]] && echo "shellcheck-baseline: no findings beyond the baseline ($(jq '.comments | length' <<<"${report}") baselined)"
exit ${rc}
