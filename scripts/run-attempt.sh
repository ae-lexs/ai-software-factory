#!/usr/bin/env bash
# One attempt as one headless child: `factory run-attempt` (factory#137, S1 of
# #82; contract: run-attempt.sh --help). Resolves its real path, then runs
# <clone>/bin/factory (ADR-001 D2 as amended in v1.1).
s="${BASH_SOURCE[0]}"
while [[ -L "${s}" ]]; do t="$(readlink "${s}")"; [[ "${t}" == /* ]] || t="$(dirname "${s}")/${t}"; s="${t}"; done
clone="$(cd "$(dirname "${s}")/.." && pwd -P)" || { echo "run-attempt: not ready: can't find the factory clone from ${BASH_SOURCE[0]}" >&2; exit 3; }
exec env FACTORY_CLONE="${clone}" "${clone}/bin/factory" run-attempt "$@"
