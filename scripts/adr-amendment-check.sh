#!/usr/bin/env bash
# ADR amendment check (standards/adr-amendments.md). Fails when a change edits
# an ADR's decision text without a dated, versioned amendment entry that states
# its reason, evidence and security flag, and keeps the original text visible.
#
# Usage: scripts/adr-amendment-check.sh [BASE] [HEAD]
#   BASE defaults to origin/main, HEAD to HEAD. The diff is BASE...HEAD (from
#   the merge base), as a pull request sees it.
#   ADR_DIR selects the ADR folder (default docs/adr).
#
# git runs on the host; the rules run in a pinned uv container
# (scripts/adr_amendment_check.py, standard library only).
set -euo pipefail
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/lib/tmp.sh" || exit 2

UV_IMAGE="ghcr.io/astral-sh/uv:0.9.5-python3.12-alpine"
BASE="${1:-origin/main}"
HEAD="${2:-HEAD}"
ADR_DIR="${ADR_DIR:-docs/adr}"

ROOT="$(cd "$(git rev-parse --show-toplevel)" && pwd -P)"
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
cd "${ROOT}"

MB="$(git merge-base "${BASE}" "${HEAD}")"
work=""
tmp_dir work   # resolved, so Docker can mount it (macOS /var -> /private/var)
trap 'rm -rf "${work}"' EXIT
# -z: git quotes a name with an accent or a quote, and such an ADR was skipped (factory#295).
git diff -z --name-only --no-renames --no-relative --ignore-submodules=none "${MB}" "${HEAD}" -- "${ADR_DIR}" >"${work}/names" \
  || { echo "adr-amendment-check: the changes between ${BASE} and ${HEAD} can't be listed" >&2; exit 2; }
files=()
while IFS= read -r -d '' f; do if [[ "${f}" == *.md ]]; then files+=("${f}"); fi; done <"${work}/names"
if [[ ${#files[@]} -eq 0 ]]; then
  echo "adr-amendment-check: no ADR changed between ${BASE} and ${HEAD}"
  exit 0
fi

for f in "${files[@]}"; do
  mkdir -p "${work}/base/$(dirname "$f")" "${work}/head/$(dirname "$f")"
  if git cat-file -e "${MB}:${f}" 2>/dev/null; then git show "${MB}:${f}" >"${work}/base/${f}"; fi
  if git cat-file -e "${HEAD}:${f}" 2>/dev/null; then git show "${HEAD}:${f}" >"${work}/head/${f}"; fi
done

docker run --rm \
  -v "${work}:/snap:ro" -v "${SCRIPT_DIR}/adr_amendment_check.py:/check.py:ro" \
  -e UV_NO_CACHE=1 "${UV_IMAGE}" \
  uv run --quiet --script /check.py /snap/base /snap/head "${files[@]}"
