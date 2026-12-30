#!/usr/bin/env bash
# One-off migration to the artifact schemas (standards/artifacts.md, factory#21).
# Gives every existing artifact in the local config's locations the frontmatter
# its schema needs, so scripts/artifact-check.sh passes on all of them:
#   - every <work root>/<N>/manifest.md: type, schema_version, claimed_at,
#     blocked_by as OWNER/REPO#N, a value that is not valid YAML double-quoted,
#     and closed_as: completed on a done manifest that has none (#64);
#   - every other <work root>/<N>/*.md: type by file name (context.md,
#     spec.md, review.md or review-N.md, verify.md, prompt-*.md, gate-decision*.md),
#     work_item = <that manifest's repo>#<N>, created;
#   - FACTORY_PROMPTS/*.md: compiled-prompt with phase; FACTORY_REPORTS/*.md:
#     report with phase.
# `created` is the date git first added the file, else its modification date.
# A file whose name maps to no type stops the run before anything is written.
# Idempotent: a second run changes nothing. Run once, then commit the notes
# repo on its own.
#
# Usage: scripts/artifact-migrate.sh
# Exit 0: done (or nothing to do). Exit 1: a file can't be mapped; nothing
# written. Exit 2: no config, or the container failed.
set -euo pipefail
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/lib/tmp.sh" || exit 2

UV_IMAGE="ghcr.io/astral-sh/uv:0.9.5-python3.12-alpine"
UV_CACHE_VOLUME="ai-software-factory-uv-cache"
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
[[ $# -eq 0 ]] || { sed -n '/^# Usage:/,/^set -euo/p' "$0" | sed '$d; s/^# \{0,1\}//' >&2; exit 2; }
FACTORY_PROMPTS=""; FACTORY_REPORTS=""
cfg="$("${HERE}/factory-config.sh" env)" || exit 2
eval "${cfg}"

work=""
tmp_dir work
trap 'rm -rf "${work}"' EXIT
mkdir -p "${work}/snap" "${work}/out"; : >"${work}/index"
n=0
created() { # file -> YYYY-MM-DD
  local d="" dir; dir="$(dirname "$1")"
  if git -C "${dir}" rev-parse --is-inside-work-tree >/dev/null 2>&1; then
    d="$(git -C "${dir}" log --follow --no-show-signature --diff-filter=A --format=%as -- "$(basename "$1")" 2>/dev/null | tail -n 1)"
  fi
  [[ -n "${d}" ]] || d="$(date -u -r "$1" +%Y-%m-%d 2>/dev/null || true)"
  [[ -n "${d}" ]] || d="$(date -u +%Y-%m-%d)"
  printf '%s' "${d}"
}
add() { # file role arg
  n=$((n+1)); cp "$1" "${work}/snap/${n}.md"
  printf '/snap/%s.md\t%s\t%s\t%s\t%s\n' "${n}" "$1" "$2" "$3" "$(created "$1")" >>"${work}/index"
}

# The manifest's repo, read by line: the migration's input may not be YAML yet
# (a value it double-quotes), which `manifest.sh get` refuses since factory#168;
# null and ~ read as '', as the shell get read them.
legacy_repo() { # manifest -> repo, '' when absent
  awk 'NR==1 && $0!="---" { exit } NR>1 && $0=="---" { exit }
       NR>1 && index($0, "repo:")==1 { v=substr($0, 6); sub(/[ \t]+#.*$/, "", v); gsub(/^[ \t]+|[ \t]+$/, "", v); gsub(/^"|"$/, "", v); if (v=="null" || v=="~") v=""; print v; exit }' "$1"
}

while IFS= read -r root; do
  [[ -d "${root}" ]] || continue
  for d in "${root}"/*/; do
    d="${d%/}"; num="$(basename "${d}")"
    repo=""
    if [[ -f "${d}/manifest.md" ]]; then
      repo="$(legacy_repo "${d}/manifest.md")"
      add "${d}/manifest.md" manifest "${num}"
    fi
    for f in "${d}"/*.md; do
      [[ -f "${f}" && "$(basename "${f}")" != manifest.md ]] || continue
      add "${f}" work "${repo:+${repo}#${num}}"   # empty: no manifest, so no work item
    done
  done
done < <("${HERE}/factory-config.sh" roots)
for f in ${FACTORY_PROMPTS:+"${FACTORY_PROMPTS}"/*.md}; do [[ -f "${f}" ]] && add "${f}" prompt -; done
for f in ${FACTORY_REPORTS:+"${FACTORY_REPORTS}"/*.md}; do [[ -f "${f}" ]] && add "${f}" report -; done
[[ ${n} -gt 0 ]] || { echo "artifact-migrate: no artifacts found"; exit 0; }

rc=0
docker run --rm \
  -v "${work}/snap:/snap:ro" -v "${work}/index:/index:ro" -v "${work}/out:/out" \
  -v "${HERE}/artifact_migrate.py:/migrate.py:ro" -v "${UV_CACHE_VOLUME}:/root/.cache/uv" \
  "${UV_IMAGE}" uv run --quiet --script /migrate.py /index /out || rc=$?
[[ ${rc} -eq 0 ]] || { [[ ${rc} -eq 1 ]] && exit 1; echo "artifact-migrate: the container failed (exit ${rc})" >&2; exit 2; }

while IFS=$'\t' read -r snap orig _; do
  out="${work}/out/$(basename "${snap}")"
  [[ -f "${out}" ]] && cat "${out}" >"${orig}"
done <"${work}/index"
exit 0
