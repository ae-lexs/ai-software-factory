#!/usr/bin/env bash
# The gate's Docker-down run (#103; `make test-docker-down`, in the factory's
# `gate` list). Runs scripts/run-tests.sh with a `docker` shim that always
# fails first on PATH, so run-tests sees Docker as down, and with the macOS CI
# job's expected skips (FACTORY_EXPECT_SKIPS in the CI workflow, the one list;
# scripts/tests/run-tests.test.sh checks that the marked suites equal it). A
# suite that needs Docker but isn't marked `# needs: docker` then fails here,
# in the gate, before the push, not in test-macos after it (#55, #41).
#
# The list is read fail-closed (K1): no readable workflow file, not exactly one
# `FACTORY_EXPECT_SKIPS: "..."` line, or an empty list or one holding anything
# but suite names refuses with exit 2 before any suite runs.
#
# Exit: run-tests.sh's (0 pass; 1 a suite failed or the skips differ; 2 the
# folder is refused), or 2 when the list can't be read.
#
# Usage: scripts/docker-down-tests.sh [DIR] [CI_FILE]
#   DIR defaults to scripts/tests, CI_FILE to .github/workflows/ci.yaml.
set -uo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${HERE}/lib/tmp.sh" || exit 2
DIR="${1:-${HERE}/tests}"
CI="${2:-${HERE}/../.github/workflows/ci.yaml}"

refuse() { echo "docker-down-tests: $1; nothing was run" >&2; exit 2; }
[[ -f "${CI}" && -r "${CI}" ]] || refuse "can't read the CI workflow ${CI}"
n="$(grep -c '^[[:space:]]*FACTORY_EXPECT_SKIPS:' "${CI}")" || n=0
[[ "${n}" -eq 1 ]] || refuse "${CI} has ${n} FACTORY_EXPECT_SKIPS lines, expected exactly one (the test-macos job's)"
skips="$(sed -n 's/^[[:space:]]*FACTORY_EXPECT_SKIPS:[[:space:]]*"\(.*\)"[[:space:]]*$/\1/p' "${CI}")"
[[ "${skips}" =~ ^[A-Za-z0-9_-]+([[:space:]]+[A-Za-z0-9_-]+)*$ ]] \
  || refuse "the FACTORY_EXPECT_SKIPS line in ${CI} is not a double-quoted, non-empty list of suite names"

SHIM=""
tmp_dir SHIM
[[ -n "${SHIM}" && -d "${SHIM}" ]] || refuse "no temp folder for the docker shim"
trap 'rm -rf "${SHIM}"' EXIT
if ! printf '#!/bin/sh\n# docker-down-tests.sh: Docker is down for this run (#103)\nexit 1\n' >"${SHIM}/docker"; then
  refuse "can't write the docker shim"
fi
chmod +x "${SHIM}/docker" || refuse "can't make the docker shim executable"

echo "docker-down-tests: Docker stubbed down; expected skips: ${skips}"
PATH="${SHIM}:${PATH}" FACTORY_EXPECT_SKIPS="${skips}" "${HERE}/run-tests.sh" "${DIR}"
