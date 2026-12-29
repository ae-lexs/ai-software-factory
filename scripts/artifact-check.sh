#!/usr/bin/env bash
# Artifact validator (standards/artifacts.md). Checks each artifact's
# frontmatter against schemas/<type>.schema.yaml, the type named by its own
# `type:` field.
#
# Usage: scripts/artifact-check.sh [--require-type] PATH...
#   PATH: files or directories (searched for *.md, skipping dot-directories).
#   A Markdown file under a root must carry frontmatter with a `type`. The
#   roots are the work roots (scripts/factory-config.sh roots) and the
#   FACTORY_PROMPTS and FACTORY_REPORTS directories (scripts/factory-config.sh
#   env). Elsewhere a file without `type` is not an artifact and is skipped. --require-type applies that rule to every file
#   (manifest.sh advance uses it on the item's work directory).
#   ARTIFACT_SCHEMA_DIR overrides the schema directory (default: schemas/).
#
# Exit 0: every artifact valid. Exit 1: a violation, printed as
# "<file>: <field>: <rule>". Exit 2: usage, an unknown `type`, a missing or
# broken schema, or the container failed.
#
# Files are found on the host and copied into a snapshot; the rules run in a
# pinned uv container (scripts/artifact_check.py, PEP 723), with a named volume
# as uv's cache so a commit hook doesn't download on every run.
set -euo pipefail
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/lib/tmp.sh" || exit 2

UV_IMAGE="ghcr.io/astral-sh/uv:0.9.5-python3.12-alpine"
UV_CACHE_VOLUME="ai-software-factory-uv-cache"
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
SCHEMAS="${ARTIFACT_SCHEMA_DIR:-${HERE}/../schemas}"

usage() { sed -n '/^# Usage:/,/^# Exit 0/p' "$0" | sed '$d; s/^# \{0,1\}//' >&2; exit 2; }
require_all=0
if [[ "${1:-}" == "--require-type" ]]; then require_all=1; shift; fi
[[ $# -ge 1 ]] || usage
[[ -d "${SCHEMAS}" ]] || { echo "artifact-check: no schema directory at ${SCHEMAS}" >&2; exit 2; }
SCHEMAS="$(cd "${SCHEMAS}" && pwd -P)"

roots=()
# No local config (exit 2) means no roots, as in CI. Any other exit, a refused
# config (3) or a missing binary (127) above all, stops the run: read as "no
# roots" it would skip untyped files (factory#134, #114 D8, ADR-001 D2).
cfg_rc=0; cfg_roots="$("${HERE}/factory-config.sh" roots 2>/dev/null)" || cfg_rc=$?
cfg_env=""
[[ ${cfg_rc} -eq 0 ]] && { cfg_env="$("${HERE}/factory-config.sh" env 2>/dev/null)" || cfg_rc=$?; }
if [[ ${cfg_rc} -ne 0 && ${cfg_rc} -ne 2 ]]; then
  "${HERE}/factory-config.sh" env >/dev/null || true   # its own message, naming the line
  echo "artifact-check: REFUSED. The local config can't be read (factory-config.sh exit ${cfg_rc}); nothing checked" >&2; exit 2
fi
while IFS= read -r r; do
  [[ -n "${r}" && -d "${r}" ]] && roots+=("$(cd "${r}" && pwd -P)")
done < <(printf '%s\n' "${cfg_roots}")
for k in FACTORY_PROMPTS FACTORY_REPORTS; do
  r="$(sed -n "s/^${k}=//p" < <(printf '%s\n' "${cfg_env}"))"; eval "r=${r}"   # %q-quoted by factory-config.sh
  [[ -n "${r}" && -d "${r}" ]] && roots+=("$(cd "${r}" && pwd -P)")
done

resolve() { # path -> absolute path with the directory part resolved
  local d b; d="$(dirname "$1")"; b="$(basename "$1")"
  printf '%s/%s\n' "$(cd "${d}" && pwd -P)" "${b}"
}
under_root() { # absolute path
  local r
  for r in ${roots[@]+"${roots[@]}"}; do [[ "$1" == "${r}/"* ]] && return 0; done
  return 1
}

work=""
tmp_dir work   # resolved, so Docker can mount it (macOS /var -> /private/var)
trap 'rm -rf "${work}"' EXIT
mkdir -p "${work}/snap"; : >"${work}/index"
n=0
add() { # file
  local abs req=0
  abs="$(resolve "$1")"
  if [[ ${require_all} -eq 1 ]] || under_root "${abs}"; then req=1; fi
  case "${abs}" in *$'\t'*|*$'\n'*) echo "artifact-check: path holds a tab or newline: ${abs}" >&2; exit 2 ;; esac
  n=$((n+1)); cp "${abs}" "${work}/snap/${n}.md"
  printf '/snap/%s.md\t%s\t%s\n' "${n}" "${abs}" "${req}" >>"${work}/index"
}
for p in "$@"; do
  if [[ -d "${p}" ]]; then
    while IFS= read -r -d '' f; do add "${f}"; done \
      < <(find "${p}" -name '.?*' -prune -o -type f -name '*.md' -print0 | LC_ALL=C sort -z)
  elif [[ -f "${p}" ]]; then
    [[ "${p}" == *.md ]] && add "${p}"
  else
    echo "artifact-check: no such file or directory: ${p}" >&2; exit 2
  fi
done
if [[ ${n} -eq 0 ]]; then echo "artifact-check: 0 checked, 0 skipped, 0 violations (no Markdown files)"; exit 0; fi

rc=0
docker run --rm \
  -v "${work}/snap:/snap:ro" -v "${work}/index:/index:ro" -v "${SCHEMAS}:/schemas:ro" \
  -v "${HERE}/artifact_check.py:/check.py:ro" -v "${UV_CACHE_VOLUME}:/root/.cache/uv" \
  "${UV_IMAGE}" uv run --quiet --script /check.py /schemas /index || rc=$?
[[ ${rc} -le 2 ]] || { echo "artifact-check: the validator container failed (exit ${rc})" >&2; exit 2; }
exit ${rc}
