#!/usr/bin/env bash
# May the agent merge this pull request: `factory merge-eligible` (factory#104;
# contract: merge-eligible.sh --help), the one check factory run --agent-merge
# needs. Resolves its real path, then runs <clone>/bin/factory (ADR-001 D2 as
# amended in v1.1).
s="${BASH_SOURCE[0]}"
while [[ -L "${s}" ]]; do t="$(readlink "${s}")"; [[ "${t}" == /* ]] || t="$(dirname "${s}")/${t}"; s="${t}"; done
clone="$(cd "$(dirname "${s}")/.." && pwd -P)" || { echo "merge-eligible: REFUSED can't find the factory clone from ${BASH_SOURCE[0]}" >&2; exit 3; }
exec env FACTORY_CLONE="${clone}" "${clone}/bin/factory" merge-eligible "$@"
