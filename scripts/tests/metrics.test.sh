#!/usr/bin/env bash
# Tests for scripts/metrics.sh (#12): it runs its own clone's binary, from
# anywhere and through links, with FACTORY_CLONE set to that clone. What
# `factory metrics` does is tested in internal/metrics.
# Usage: scripts/tests/metrics.test.sh
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir T
trap 'rm -rf "${T}"' EXIT
T="$(cd "${T}" && pwd -P)" || exit 2
mkdir -p "${T}/clone/scripts" "${T}/clone/bin" "${T}/links" || exit 2
cp "${HERE}/metrics.sh" "${T}/clone/scripts/metrics.sh" || exit 2
cat >"${T}/clone/bin/factory" <<'STUB'
#!/usr/bin/env bash
printf '%s|' "${FACTORY_CLONE}" "$@"; exit 3
STUB
chmod +x "${T}/clone/bin/factory" "${T}/clone/scripts/metrics.sh"
ln -s ../clone/scripts/metrics.sh "${T}/links/one"
ln -s one "${T}/links/two"

pass=0; fail=0
is() { # name got want
  if [[ "$2" == "$3" ]]; then pass=$((pass + 1)); echo "PASS $1"; else fail=$((fail + 1)); printf 'FAIL %s\n  got  [%s]\n  want [%s]\n' "$1" "$2" "$3"; fi
}
want="${T}/clone|metrics|pending|o/a b||3"
out="$(cd / && FACTORY_CLONE=/elsewhere "${T}/clone/scripts/metrics.sh" pending "o/a b" "")"; rc=$?
is "its own clone's binary, arguments and exit code kept" "${out}${rc}" "${want}"
out="$(cd / && "${T}/links/two" pending "o/a b" "")"; rc=$?
is "through two relative links: the same clone" "${out}${rc}" "${want}"

echo "metrics: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
