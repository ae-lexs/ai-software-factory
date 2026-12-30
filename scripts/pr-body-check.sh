#!/usr/bin/env bash
# Each claim in a pull request body links its evidence or says why not:
# `factory pr-body` (factory#294; contract: pr-body-check.sh --help). Run it on
# a body before review 1:
#   gh pr view N --json body -q .body | scripts/pr-body-check.sh -
# Resolves its real path, then runs <clone>/bin/factory (ADR-001 D2 as amended in v1.1).
s="${BASH_SOURCE[0]}"
while [[ -L "${s}" ]]; do t="$(readlink "${s}")"; [[ "${t}" == /* ]] || t="$(dirname "${s}")/${t}"; s="${t}"; done
clone="$(cd "$(dirname "${s}")/.." && pwd -P)" || { echo "pr-body: can't find the factory clone from ${BASH_SOURCE[0]}" >&2; exit 2; }
exec env FACTORY_CLONE="${clone}" "${clone}/bin/factory" pr-body "$@"
