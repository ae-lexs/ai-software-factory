#!/usr/bin/env bash
# The mutation report of one merge: `factory mutation-report` (factory#83;
# contract: mutation-report.sh --help), a section of the verify report. Resolves
# its real path, then runs <clone>/bin/factory (ADR-001 D2 as amended in v1.1).
s="${BASH_SOURCE[0]}"
while [[ -L "${s}" ]]; do t="$(readlink "${s}")"; [[ "${t}" == /* ]] || t="$(dirname "${s}")/${t}"; s="${t}"; done
clone="$(cd "$(dirname "${s}")/.." && pwd -P)" || { echo "mutation-report: REFUSED can't find the factory clone from ${BASH_SOURCE[0]}" >&2; exit 3; }
exec env FACTORY_CLONE="${clone}" "${clone}/bin/factory" mutation-report "$@"
