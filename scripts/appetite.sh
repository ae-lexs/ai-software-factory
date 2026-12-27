#!/usr/bin/env bash
# Appetite against actual time (factory#11; contract: appetite.sh --help).
# item and report run <clone>/bin/factory (ADR-001 D2 as amended in v1.1); post
# puts item's text on the item's issue and pull request, through tracker-gh.sh.
set -uo pipefail
s="${BASH_SOURCE[0]}"
while [[ -L "${s}" ]]; do t="$(readlink "${s}")"; [[ "${t}" == /* ]] || t="$(dirname "${s}")/${t}"; s="${t}"; done
clone="$(cd "$(dirname "${s}")/.." && pwd -P)" || { echo "appetite: REFUSED can't find the factory clone from ${BASH_SOURCE[0]}" >&2; exit 3; }
[[ "${1:-}" == post ]] || exec env FACTORY_CLONE="${clone}" "${clone}/bin/factory" appetite "$@"

[[ $# -eq 2 ]] || { echo "usage: appetite.sh post MANIFEST" >&2; exit 2; }
f="$2"
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${clone}/scripts/lib/tmp.sh" || exit 2
tr="${FACTORY_TRACKER:-${clone}/scripts/tracker-gh.sh}"
get() { "${clone}/scripts/manifest.sh" get "${f}" "$1"; }
if ! repo="$(get repo)" || ! id="$(get id)" || ! pr="$(get pr)"; then echo "appetite: can't read ${f}; nothing posted" >&2; exit 1; fi
[[ -n "${repo}" && -n "${id}" ]] || { echo "appetite: ${f} has no repo or id; nothing posted" >&2; exit 1; }
n=""
if [[ -n "${pr}" ]]; then
  n="${pr#"https://github.com/${repo}/pull/"}"
  [[ "${n}" =~ ^[1-9][0-9]*$ ]] || { echo "appetite: the pull request ${pr} isn't one of ${repo}; nothing posted" >&2; exit 1; }
fi
body=""
tmp_file body
trap 'rm -f "${body}"' EXIT
env FACTORY_CLONE="${clone}" "${clone}/bin/factory" appetite item "${f}" >"${body}" || { rc=$?; echo "appetite: nothing posted" >&2; exit "${rc}"; }
"${tr}" comment "${repo}" "${id}" "${body}" || { rc=$?; echo "appetite: the comment on ${repo}#${id} failed (exit ${rc}); nothing posted" >&2; exit "${rc}"; }
[[ -n "${n}" ]] || exit 0
"${tr}" comment "${repo}" "${n}" "${body}" || { rc=$?; echo "appetite: the issue has the comment; the one on pull request ${n} failed (exit ${rc})" >&2; exit "${rc}"; }
