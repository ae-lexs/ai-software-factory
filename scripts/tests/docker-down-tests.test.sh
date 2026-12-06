#!/usr/bin/env bash
# Tests for scripts/docker-down-tests.sh (#103), the gate's Docker-down run
# (`make test-docker-down`): the suites run with a `docker` shim that always
# fails first on PATH, and with the macOS job's expected skips read from the CI
# workflow, so a suite that needs Docker but isn't marked `# needs: docker`
# fails the gate before the push, not test-macos after it. Fixture folders and
# fixture workflow files only; the real suites are never run from here.
# Usage: scripts/tests/docker-down-tests.test.sh
set -uo pipefail

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd -P)"
DD="${HERE}/docker-down-tests.sh"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/../lib/tmp.sh" || exit 2
tmp_dir T
trap 'rm -rf "${T}"' EXIT

pass=0; fail=0
is() { if [[ "$2" == "$3" ]]; then pass=$((pass+1)); echo "PASS $1"; else fail=$((fail+1)); echo "FAIL $1 (got '$2', want '$3')"; fi; }
ci() { # file skips-line...: a workflow fixture with a test-macos job
  local f="$1"; shift
  { printf 'jobs:\n  test-macos:\n    name: test-macos\n    steps:\n      - name: make test\n        env:\n'
    for l in "$@"; do printf '          %s\n' "${l}"; done
    printf '        run: make test\n'; } >"${f}"
}
suite() { # dir name marked(0|1) body
  { printf '#!/usr/bin/env bash\n'; [[ "$3" -eq 1 ]] && printf '# needs: docker\n'; printf '%s\n' "$4"; } >"$1/$2.test.sh"
  chmod +x "$1/$2.test.sh"
}
# A docker that answers, ahead of the real one: the shim must still win.
mkdir -p "${T}/up"; printf '#!/usr/bin/env bash\nexit 0\n' >"${T}/up/docker"; chmod +x "${T}/up/docker"
run() { # dir ci-file
  PATH="${T}/up:${PATH}" "${DD}" "$1" "$2" >"${T}/out" 2>&1; echo $?
}

# An unmarked suite that needs Docker fails the run (P1 flipped).
A="${T}/a"; mkdir -p "${A}"
suite "${A}" plain 0 'echo plain ok'
suite "${A}" needsdocker 0 'docker info >/dev/null 2>&1 || { echo "docker is down"; exit 1; }'
ci "${T}/ci-none.yaml" 'FACTORY_EXPECT_SKIPS: "unused"'
suite "${A}" unused 1 'exit 0'
is "an unmarked suite that needs Docker: exit 1" "$(run "${A}" "${T}/ci-none.yaml")" 1
grep -q 'docker is down' "${T}/out"; is "an unmarked suite that needs Docker: it ran with Docker down" "$?" 0

# A marked suite is skipped, and the run passes when the list names exactly it.
B="${T}/b"; mkdir -p "${B}"
suite "${B}" plain 0 'echo plain ok'
suite "${B}" dock 1 'docker info >/dev/null 2>&1 || exit 1'
ci "${T}/ci-dock.yaml" 'FACTORY_EXPECT_SKIPS: "dock"'
is "a marked suite named in the list: exit 0" "$(run "${B}" "${T}/ci-dock.yaml")" 0
grep -q '^SKIP dock: needs Docker' "${T}/out"; is "a marked suite named in the list: skipped" "$?" 0
grep -q '^plain ok$' "${T}/out"; is "a marked suite named in the list: the others ran" "$?" 0

# The list and the marks disagree: the run fails.
ci "${T}/ci-other.yaml" 'FACTORY_EXPECT_SKIPS: "dock plain"'
is "the list names a suite that isn't marked: exit 1" "$(run "${B}" "${T}/ci-other.yaml")" 1

# K1: the list can't be read: refused with exit 2, nothing run.
is "no workflow file: exit 2" "$(run "${B}" "${T}/no-such.yaml")" 2
grep -q 'nothing was run' "${T}/out"; is "no workflow file: says nothing was run" "$?" 0
ci "${T}/ci-noline.yaml" 'OTHER: "x"'
is "no FACTORY_EXPECT_SKIPS line: exit 2" "$(run "${B}" "${T}/ci-noline.yaml")" 2
ci "${T}/ci-empty.yaml" 'FACTORY_EXPECT_SKIPS: ""'
is "an empty list: exit 2" "$(run "${B}" "${T}/ci-empty.yaml")" 2
ci "${T}/ci-two.yaml" 'FACTORY_EXPECT_SKIPS: "dock"' 'FACTORY_EXPECT_SKIPS: "dock"'
is "two FACTORY_EXPECT_SKIPS lines: exit 2" "$(run "${B}" "${T}/ci-two.yaml")" 2

# The real workflow holds exactly one list, so the gate target can read it.
n="$(grep -c '^ *FACTORY_EXPECT_SKIPS: *"' "${HERE}/../.github/workflows/ci.yaml")"
is "the CI workflow holds one FACTORY_EXPECT_SKIPS line" "${n}" 1

echo "docker-down-tests: ${pass} passed, ${fail} failed"
[[ ${fail} -eq 0 ]]
