#!/usr/bin/env bash
# The fresh-session check: `factory session-check` (factory#102; contract: session-check.sh --help).
# Resolves its real path, then runs <clone>/bin/factory (ADR-001 D2 as amended in v1.1).
s="${BASH_SOURCE[0]}"
while [[ -L "${s}" ]]; do t="$(readlink "${s}")"; [[ "${t}" == /* ]] || t="$(dirname "${s}")/${t}"; s="${t}"; done
clone="$(cd "$(dirname "${s}")/.." && pwd -P)" || { echo "session-check: can't find the factory clone from ${BASH_SOURCE[0]}" >&2; exit 2; }
exec env FACTORY_CLONE="${clone}" "${clone}/bin/factory" session-check "$@"
