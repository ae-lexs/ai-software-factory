#!/usr/bin/env bash
# The runner behind `make test` (#57): runs every *.test.sh in a folder and
# exits 1 if any fails, after running them all.
#
# A suite that needs Docker carries the line `# needs: docker`. When Docker
# isn't reachable (`docker info` fails, or there is no docker), that suite is
# skipped with `SKIP <suite>: needs Docker`. A skip is never silent: the run
# passes only when the set of skipped suites is exactly FACTORY_EXPECT_SKIPS
# (space-separated suite names). Unset, no skip is allowed, so a machine
# without Docker fails `make test` instead of passing on less. The macOS CI job
# sets it, because GitHub's macOS runners have no Docker (Alexis, 2026-11-29, #57 D1).
#
# Usage: scripts/run-tests.sh [DIR]   (default: scripts/tests)
set -uo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
DIR="${1:-${HERE}/tests}"

docker_up=0
docker info >/dev/null 2>&1 && docker_up=1

rc=0; skipped=()
for t in "${DIR}"/*.test.sh; do
  [[ -e "${t}" ]] || continue
  name="$(basename "${t}" .test.sh)"
  if [[ ${docker_up} -eq 0 ]] && grep -q -x '# needs: docker' "${t}"; then
    echo "SKIP ${name}: needs Docker"; skipped+=("${name}"); continue
  fi
  echo "== ${t}"
  "${t}" || rc=1
done

got="$(printf '%s\n' ${skipped[@]+"${skipped[@]}"} | sed '/^$/d' | sort | tr '\n' ' ')"
if [[ -n "${FACTORY_EXPECT_SKIPS+x}" ]]; then
  read -r -a exp <<<"${FACTORY_EXPECT_SKIPS}"
  want="$(printf '%s\n' ${exp[@]+"${exp[@]}"} | sed '/^$/d' | sort | tr '\n' ' ')"
  if [[ "${got}" != "${want}" ]]; then
    echo "run-tests: skipped [${got% }], expected exactly [${want% }] (FACTORY_EXPECT_SKIPS)" >&2; rc=1
  fi
elif [[ -n "${got}" ]]; then
  echo "run-tests: skipped [${got% }] without Docker, and no skip is expected here; start Docker (or set FACTORY_EXPECT_SKIPS, as the macOS CI job does)" >&2; rc=1
fi
exit ${rc}
