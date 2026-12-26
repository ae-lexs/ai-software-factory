#!/usr/bin/env bash
# Tests for scripts/train.sh (#266): it runs its own clone's binary, from
# anywhere and through links, with FACTORY_CLONE set to that clone. What
# `factory train` does is tested in internal/train.
# Usage: scripts/tests/train.test.sh
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir T
trap 'rm -rf "${T}"' EXIT
T="$(cd "${T}" && pwd -P)" || exit 2
mkdir -p "${T}/clone/scripts" "${T}/clone/bin" "${T}/links" || exit 2
cp "${HERE}/train.sh" "${T}/clone/scripts/train.sh" || exit 2
cat >"${T}/clone/bin/factory" <<'STUB'
#!/usr/bin/env bash
printf '%s|' "${FACTORY_CLONE}" "$@"; exit 3
STUB
chmod +x "${T}/clone/bin/factory" "${T}/clone/scripts/train.sh"
ln -s ../clone/scripts/train.sh "${T}/links/one"
ln -s one "${T}/links/two"

pass=0; fail=0
is() { # name got want
  if [[ "$2" == "$3" ]]; then pass=$((pass + 1)); echo "PASS $1"; else fail=$((fail + 1)); printf 'FAIL %s\n  got  [%s]\n  want [%s]\n' "$1" "$2" "$3"; fi
}
want="${T}/clone|train|pending|o/a b||3"
out="$(cd / && FACTORY_CLONE=/elsewhere "${T}/clone/scripts/train.sh" pending "o/a b" "")"; rc=$?
is "its own clone's binary, arguments and exit code kept" "${out}${rc}" "${want}"
out="$(cd / && "${T}/links/two" pending "o/a b" "")"; rc=$?
is "through two relative links: the same clone" "${out}${rc}" "${want}"

echo "train: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
