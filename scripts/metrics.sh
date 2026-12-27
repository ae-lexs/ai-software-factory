#!/usr/bin/env bash
# How each repo delivers: the four DORA keys, rework, gate precision, and the
# corrections its work received (factory#12; contract: metrics.sh --help). Runs
# <clone>/bin/factory (ADR-001 D2 as amended in v1.1).
set -uo pipefail
s="${BASH_SOURCE[0]}"
while [[ -L "${s}" ]]; do t="$(readlink "${s}")"; [[ "${t}" == /* ]] || t="$(dirname "${s}")/${t}"; s="${t}"; done
clone="$(cd "$(dirname "${s}")/.." && pwd -P)" || { echo "metrics: REFUSED can't find the factory clone from ${BASH_SOURCE[0]}" >&2; exit 3; }
exec env FACTORY_CLONE="${clone}" "${clone}/bin/factory" metrics "$@"
