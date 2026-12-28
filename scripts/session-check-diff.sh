#!/usr/bin/env bash
# The differential for factory#102 (ADR-001 D3): run the shell reader
# (scripts/session-check.sh as it is at BASE) and `factory session-check` on
# every stored execute prompt under the local config's work roots, twice each: with a probe session id no prompt holds, and with
# the id the shell reader read (when it read one). Compares exit codes and
# output. Prints counts only, never an id or a path, so the result can be
# posted on the issue. A prompt where the two differ is counted as "Q1" when
# its Ran in session line holds another **Label:** after the label (the case
# #102 changes on purpose), else as unexpected.
# Then the --attempt mode (review attempt 1 I2): every <work root>/<N>/manifest.md,
# twice each: with the probe session id, and with the id the newest
# prompt-execute-<n>.md beside it records (when the shell reader reads one).
# Manifests are counted separately; any difference there is unexpected.
# Usage: scripts/session-check-diff.sh FACTORY_BINARY [BASE]   (BASE defaults to origin/main)
# Exit 0: no unexpected difference. Exit 1: an unexpected difference. Exit 2: usage or setup.
set -uo pipefail
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
bin="${1:-}"; base="${2:-origin/main}"
[[ -n "${bin}" && -x "${bin}" ]] || { echo "usage: session-check-diff.sh FACTORY_BINARY [BASE]" >&2; exit 2; }
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${here}/lib/tmp.sh" || exit 2
tmp_dir T
trap 'rm -rf "${T}"' EXIT
mkdir -p "${T}/old/scripts/lib" || exit 2
git -C "${here}/.." show "${base}:scripts/session-check.sh" >"${T}/old/scripts/session-check.sh" || { echo "session-check-diff: can't read scripts/session-check.sh at ${base}" >&2; exit 2; }
git -C "${here}/.." show "${base}:scripts/lib/prompts.sh" >"${T}/old/scripts/lib/prompts.sh" || { echo "session-check-diff: can't read scripts/lib/prompts.sh at ${base}" >&2; exit 2; }
# The inputs: every <work root>/<N>/prompt-execute-<n>.md, the work roots from
# the local config (factory-config.sh roots), never a committed path.
roots=()
while IFS= read -r r; do [[ -n "${r}" ]] && roots+=("${r}"); done < <("${here}/factory-config.sh" roots) || true
[[ ${#roots[@]} -gt 0 ]] || { echo "session-check-diff: no work roots in the local config (factory-config.sh roots)" >&2; exit 2; }
prompts=(); manifests=()
for r in "${roots[@]}"; do
  [[ -d "${r}" ]] || { echo "session-check-diff: a work root is not a folder" >&2; exit 2; }
  # N11: a find error stops the run, so no input is dropped silently.
  list="$(find "${r}" -mindepth 2 -maxdepth 2 -type f -name 'prompt-execute-*.md' -print0 | tr '\0' '\n'; exit "${PIPESTATUS[0]}")" \
    || { echo "session-check-diff: can't list the prompts under a work root" >&2; exit 2; }
  while IFS= read -r p; do [[ -n "${p}" ]] && prompts+=("${p}"); done < <(printf '%s\n' "${list}")
  mlist="$(find "${r}" -mindepth 2 -maxdepth 2 -type f -name 'manifest.md' -print0 | tr '\0' '\n'; exit "${PIPESTATUS[0]}")" \
    || { echo "session-check-diff: can't list the manifests under a work root" >&2; exit 2; }
  while IFS= read -r m; do [[ -n "${m}" ]] && manifests+=("${m}"); done < <(printf '%s\n' "${mlist}")
done
[[ ${#prompts[@]} -gt 0 ]] || { echo "session-check-diff: no prompt-execute-*.md under the work roots" >&2; exit 2; }
probe="session-check-diff-probe-0000"
runs=0; same=0; q1=0; unexpected=0; readable=0
cmp_one() { # prompt session
  runs=$((runs+1))
  env -u FACTORY_SESSION_ID -u CLAUDE_CODE_SESSION_ID bash "${T}/old/scripts/session-check.sh" "$1" "$2" >"${T}/a.out" 2>&1; local ra=$?
  env -u FACTORY_SESSION_ID -u CLAUDE_CODE_SESSION_ID "${bin}" session-check "$1" "$2" >"${T}/b.out" 2>&1; local rb=$?
  if [[ ${ra} -eq ${rb} ]] && cmp -s "${T}/a.out" "${T}/b.out"; then same=$((same+1)); return 0; fi
  local line
  line="$(grep -m1 -F '**Ran in session:**' "$1")"
  if [[ "${line#*"**Ran in session:**"}" == *'**'*':**'* ]]; then q1=$((q1+1)); else unexpected=$((unexpected+1)); fi
}
for p in "${prompts[@]}"; do
  cmp_one "${p}" "${probe}"
  rec="$(env -u FACTORY_SESSION_ID -u CLAUDE_CODE_SESSION_ID bash "${T}/old/scripts/session-check.sh" "${p}" "${probe}" 2>/dev/null | sed -nE 's/^session-check: fresh \(previous (.*), current .*\)$/\1/p')"
  if [[ -n "${rec}" ]]; then readable=$((readable+1)); cmp_one "${p}" "${rec}"; fi
done
mruns=0; msame=0; munexpected=0; mreadable=0
cmp_att() { # manifest session
  mruns=$((mruns+1))
  env -u FACTORY_SESSION_ID -u CLAUDE_CODE_SESSION_ID bash "${T}/old/scripts/session-check.sh" --attempt "$1" "$2" >"${T}/a.out" 2>&1; local ra=$?
  env -u FACTORY_SESSION_ID -u CLAUDE_CODE_SESSION_ID "${bin}" session-check --attempt "$1" "$2" >"${T}/b.out" 2>&1; local rb=$?
  if [[ ${ra} -eq ${rb} ]] && cmp -s "${T}/a.out" "${T}/b.out"; then msame=$((msame+1)); else munexpected=$((munexpected+1)); fi
}
for m in "${manifests[@]}"; do
  cmp_att "${m}" "${probe}"
  newest="$(find "${m%/*}" -mindepth 1 -maxdepth 1 -type f -name 'prompt-execute-*.md' | sed -nE 's/.*prompt-execute-([0-9]+)\.md$/\1 &/p' | sort -n | tail -n 1 | cut -d' ' -f2-)"
  [[ -n "${newest}" ]] || continue
  rec="$(env -u FACTORY_SESSION_ID -u CLAUDE_CODE_SESSION_ID bash "${T}/old/scripts/session-check.sh" "${newest}" "${probe}" 2>/dev/null | sed -nE 's/^session-check: fresh \(previous (.*), current .*\)$/\1/p')"
  if [[ -n "${rec}" ]]; then mreadable=$((mreadable+1)); cmp_att "${m}" "${rec}"; fi
done
echo "session-check-diff --attempt: ${#manifests[@]} manifests, ${mreadable} with a newest-prompt id the shell reader reads; ${mruns} runs compared: ${msame} identical, ${munexpected} differ (base ${base})"
echo "session-check-diff: ${#prompts[@]} prompts, ${readable} with an id the shell reader reads; ${runs} runs compared: ${same} identical, ${q1} differ on the Q1 case (a field after the label on the id's line), ${unexpected} differ otherwise (base ${base})"
[[ ${unexpected} -eq 0 && ${munexpected} -eq 0 ]]
