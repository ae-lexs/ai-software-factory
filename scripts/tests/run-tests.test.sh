#!/usr/bin/env bash
# Tests for scripts/run-tests.sh (#57, spec B3), the runner behind `make test`.
# It runs every *.test.sh in a folder. A suite marked `# needs: docker` is
# skipped, with a SKIP line, when Docker isn't reachable, and the run passes
# only when the skipped set is exactly FACTORY_EXPECT_SKIPS (unset: no skip is
# allowed). Docker is stubbed on PATH (the tool the runner calls), never the runner.
# Usage: scripts/tests/run-tests.test.sh
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
RT="${HERE}/run-tests.sh"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir T
trap 'rm -rf "${T}"' EXIT

S="${T}/suites"; mkdir -p "${S}" "${T}/up" "${T}/down"
printf '#!/usr/bin/env bash\necho one; exit 0\n' >"${S}/one.test.sh"
printf '#!/usr/bin/env bash\n# needs: docker\ntouch "%s/dock-ran"; exit 0\n' "${T}" >"${S}/dock.test.sh"
printf '#!/usr/bin/env bash\necho two; exit 0\n' >"${S}/two.test.sh"
chmod +x "${S}"/*.test.sh
printf '#!/usr/bin/env bash\nexit 0\n' >"${T}/up/docker"; printf '#!/usr/bin/env bash\nexit 1\n' >"${T}/down/docker"
chmod +x "${T}/up/docker" "${T}/down/docker"

pass=0; fail=0
rc() { "$@"; local r=$?; echo "${r}"; }   # the exit code of a command, for is()
is() { if [[ "$2" == "$3" ]]; then pass=$((pass+1)); echo "PASS $1"; else fail=$((fail+1)); echo "FAIL $1 (got '$2', want '$3')"; fi; }
run() { # docker-dir [expect-skips|-unset-]
  rm -f "${T}/dock-ran"
  if [[ "${2-}" == "-unset-" || $# -lt 2 ]]; then env -u FACTORY_EXPECT_SKIPS PATH="${T}/$1:${PATH}" "${RT}" "${S}" >"${T}/out" 2>&1
  else FACTORY_EXPECT_SKIPS="$2" PATH="${T}/$1:${PATH}" "${RT}" "${S}" >"${T}/out" 2>&1; fi
  echo $?
}

is "Docker up: every suite runs, exit 0" "$(run up)" 0
is "Docker up: the Docker suite ran" "$(rc test -f "${T}/dock-ran")" 0
is "Docker down, the skip expected: exit 0" "$(run down dock)" 0
is "Docker down: the Docker suite didn't run" "$(rc test -f "${T}/dock-ran")" 1
grep -q '^SKIP dock: needs Docker' "${T}/out"; is "Docker down: a SKIP line names the suite" "$?" 0
grep -q '^two$' "${T}/out"; is "Docker down: the other suites still run" "$?" 0
is "Docker down, no skip expected (unset): exit 1" "$(run down -unset-)" 1
is "Docker down, the expected set names a suite that ran: exit 1" "$(run down "dock two")" 1
is "Docker up, a skip expected that didn't happen: exit 1" "$(run up dock)" 1
printf '#!/usr/bin/env bash\necho bad; exit 1\n' >"${S}/bad.test.sh"; chmod +x "${S}/bad.test.sh"
is "a failing suite: exit 1" "$(run up)" 1
grep -q '^two$' "${T}/out"; is "a failing suite: the later suites still run" "$?" 0
rm -f "${S}/bad.test.sh"

# #113 (D1 a, D2 a): a folder that is missing, not a folder, unreadable or
# empty is refused with its own message and exit 2, never a pass on nothing.
bad_dir() { # name path message
  local r; env -u FACTORY_EXPECT_SKIPS PATH="${T}/up:${PATH}" "${RT}" "$2" >"${T}/out" 2>&1; r=$?
  is "#113 $1: exit 2" "${r}" 2
  grep -qF -- "$3" "${T}/out"; is "#113 $1: says '$3'" "$?" 0
}
bad_dir "a missing folder" "${T}/no-such-folder" "no such folder"
ln -s "${T}/gone" "${T}/dangling"
bad_dir "a dangling link" "${T}/dangling" "no such folder"
printf 'x\n' >"${T}/a-file"
bad_dir "a file" "${T}/a-file" "not a folder"
mkdir -p "${T}/empty"
bad_dir "an empty folder" "${T}/empty" "no test suites"
mkdir -p "${T}/other"; printf 'x\n' >"${T}/other/notes.txt"
bad_dir "a folder with no *.test.sh" "${T}/other" "no test suites"
mkdir -p "${T}/locked"; cp "${S}/one.test.sh" "${T}/locked/"; chmod 000 "${T}/locked"
bad_dir "an unreadable folder" "${T}/locked" "can't be read"
chmod 755 "${T}/locked"

# The markers in this repo match the macOS job's expected skips (D1: exactly the known set).
marked="$(grep -l '^# needs: docker$' "${HERE}/tests/"*.test.sh | sed 's#.*/##; s#\.test\.sh$##' | sort | tr '\n' ' ')"
want="$(sed -n 's/^ *FACTORY_EXPECT_SKIPS: *"\(.*\)"$/\1/p' "${HERE}/../.github/workflows/ci.yaml" | tr ' ' '\n' | sort | tr '\n' ' ')"
is "the suites marked needs-docker are the macOS job's expected skips" "${marked}" "${want}"
is "they are the eight known today (gate-check-advance added by #71, manifest-mirror by #55, factory-new-prompts by #41, manifest-rules by #177, mutation-report by #83)" "${marked}" "adr-amendment-check artifact-check claim factory-new-prompts gate-check-advance manifest-mirror manifest-rules mutation-report "

echo "run-tests: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
