#!/usr/bin/env bash
# Tests for scripts/run-attempt.sh, the wrapper of `factory run-attempt`
# (factory#137). The command itself is tested in Go (internal/runattempt);
# here, through the real binary, the one case Go's tests can't reach in the
# Linux container: on a case-insensitive file system (macOS's default APFS),
# a differently-cased path into the clone is still refused as the clone
# (review 2 F1). The workdir check runs before the clone checks, so this clone
# needs only bin/factory and its pin. On a case-sensitive file system the
# variant path does not exist; the case is reported as skipped there.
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

# shellcheck disable=SC2016  # a literal backticked placeholder
grep -qF '`<session id>`' "${T}/prompt.md"; is "the refused runs left the prompt unfilled" "$?" 0

echo "run-attempt: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
