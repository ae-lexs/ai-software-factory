#!/usr/bin/env bash
# Tests for scripts/run-attempt.sh, the wrapper of `factory run-attempt`
# (factory#137). The command itself is tested in Go (internal/runattempt);
# here, through the real binary, the one case Go's tests can't reach in the
# Linux container: on a case-insensitive file system (macOS's default APFS),
# a differently-cased path into the clone is still refused as the clone
# (review 2 F1). The workdir check runs before the clone checks, so this clone
# needs only bin/factory and its pin. On a case-sensitive file system the
# variant path does not exist; the case is reported as skipped there. The
# same holds for --sandbox's overlap check (factory#51), below.
# Usage: scripts/tests/run-attempt.test.sh
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
CLONE="$(cd "${HERE}/.." && pwd -P)"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir T
trap 'rm -rf "${T}"' EXIT
pass=0; fail=0
is() { # name got want
  if [[ "$2" == "$3" ]]; then pass=$((pass+1)); printf 'PASS %s\n' "$1"; else fail=$((fail+1)); printf 'FAIL %s (got %s, want %s)\n' "$1" "$2" "$3"; fi
}

# shellcheck disable=SC2016  # the backticks are the prompt's literal text
printf '**Ran in session:** `<session id>`\n' >"${T}/prompt.md"
printf '{"permissions":{"allow":["Read"]}}\n' >"${T}/overlay.json"
mkdir -p "${T}/out"

ra() { # workdir -> "<exit>\n<stderr>"
  local err rc
  err="$("${CLONE}/scripts/run-attempt.sh" --prompt "${T}/prompt.md" --overlay "${T}/overlay.json" --workdir "$1" --out "${T}/out" 2>&1 >/dev/null)"; rc=$?
  printf '%s\n%s' "${rc}" "${err}"
}

r="$(ra "${CLONE}/scripts")"
is "a folder inside the clone: refused (2)" "$(head -1 <<<"${r}")" 2
grep -q "is inside the factory clone" <<<"${r}"; is "a folder inside the clone: says it is inside the clone" "$?" 0

variant="$(dirname "${CLONE}")/$(basename "${CLONE}" | tr '[:lower:]' '[:upper:]')"
if [[ "${variant}" != "${CLONE}" && -d "${variant}/scripts" ]]; then
  r="$(ra "${variant}/scripts")"
  is "a case-variant path into the clone: refused (2)" "$(head -1 <<<"${r}")" 2
  grep -q "is inside the factory clone" <<<"${r}"; is "a case-variant path into the clone: says it is inside the clone" "$?" 0
else
  echo "SKIP a case-variant path into the clone: case-sensitive file system (${variant} does not exist)"
fi

# --sandbox reviewer (factory#51): a working folder that is a case-variant
# spelling of the notes repo is still refused as overlapping it. The roots come
# from the config file; Claude Code's /tmp/claude-<uid> must exist (it does
# wherever Claude Code has run; made here when it is missing).
mkdir -p "${T}/notes" "${T}/scratch" "/tmp/claude-$(id -u)"
: >"${T}/deny.txt"
printf 'FACTORY_REPOS=()\nPUBLIC_ARTIFACT_DENY_FILE="%s"\nFACTORY_NOTES_REPO="%s"\nFACTORY_SCRATCH_ROOT="%s"\n' "${T}/deny.txt" "${T}/notes" "${T}/scratch" >"${T}/config"
nvariant="${T}/NOTES"
if [[ -d "${nvariant}" ]]; then
  err="$(FACTORY_CONFIG="${T}/config" "${CLONE}/scripts/run-attempt.sh" --prompt "${T}/prompt.md" --overlay "${T}/overlay.json" --workdir "${nvariant}" --out "${T}/out" --sandbox reviewer 2>&1 >/dev/null)"; rc=$?
  is "--sandbox: a case-variant spelling of the notes repo as the working folder: refused (3)" "${rc}" 3
  grep -q "overlaps the denied root the notes repo" <<<"${err}"; is "--sandbox: the case-variant refusal names the notes repo" "$?" 0
else
  echo "SKIP --sandbox case-variant notes repo: case-sensitive file system"
fi

# shellcheck disable=SC2016  # a literal backticked placeholder
grep -qF '`<session id>`' "${T}/prompt.md"; is "the refused runs left the prompt unfilled" "$?" 0

echo "run-attempt: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
