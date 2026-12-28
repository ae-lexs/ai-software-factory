#!/usr/bin/env bash
# /factory-new: create a work item's artifact file from its template, with the
# frontmatter filled in (standards/artifacts.md). Agents create artifact files
# only this way.
#
# Usage: scripts/factory-new.sh TYPE OWNER/REPO#N [key=value...]
#   TYPE: manifest | context-packet | spec | review | verify-report | compiled-prompt
#   Writes into the item's work_dir (scripts/factory-config.sh locate):
#     manifest.md, context.md, spec.md, review.md, verify.md, or
#     prompt-<stage>-<n>.md (the next free n; stage=<stage>, default execute).
#   key=value sets a top-level frontmatter key (manifest: title= is required).
#   The value is written as given when it is null, true, false, an integer or a
#   [flow list]; otherwise as a double-quoted string.
#   Placeholders filled everywhere in the file: <id>, <title>, <OWNER/REPO#N>,
#   <owner/name>, <issue link>, <YYYY-MM-DD>, <ISO 8601 UTC>; in a compiled
#   prompt also <prompt-id>, <stage>, <work item id>.
#
# The result is checked with scripts/artifact-check.sh before it is written:
# an invalid render (an unknown key, a bad value) writes nothing, and neither
# does a check that cannot run (its exit 2: a missing schema, Docker down). The
# check's output names the target file, not the temp file. An existing file is
# never overwritten. Prints the path written.
# Exit 0: written. Exit 1: the file exists, or the render is invalid.
# Exit 2: usage, an unknown type, the repo is not configured, the check
# could not run, or (compiled-prompt, #102 Q2) the item's manifest is missing,
# unreadable, empty, not in an entry of the prompt's stage, or that entry has
# no entered time.
set -euo pipefail
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/lib/tmp.sh" || exit 2
# shellcheck source=scripts/lib/prompts.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/lib/prompts.sh" || exit 2

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
TPL="${HERE}/../templates"
usage() { sed -n '/^# Usage:/,/^# The result/p' "$0" | sed '$d; s/^# \{0,1\}//' >&2; exit 2; }
[[ $# -ge 2 ]] || usage
type="$1"; ref="$2"; shift 2
[[ "${ref}" =~ ^([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)#([1-9][0-9]*)$ ]] || { echo "factory-new: not OWNER/REPO#N: ${ref}" >&2; exit 2; }
repo="${BASH_REMATCH[1]}"; num="${BASH_REMATCH[2]}"

case "${type}" in
  manifest)        tpl=manifest.md;        out=manifest.md ;;
  context-packet)  tpl=context-packet.md;  out=context.md ;;
  spec)            tpl=spec.md;            out=spec.md ;;
  review)          tpl=review.md;          out=review.md ;;
  verify-report)   tpl=verify-report.md;   out=verify.md ;;
  compiled-prompt) tpl=compiled-prompt.md; out="" ;;
  report)     echo "factory-new: a report names a phase, not a work item; write it from templates/report.md" >&2; exit 2 ;;
  environment|baseline) echo "factory-new: a ${type} belongs to a repo, not a work item; write it from templates/${type}.md" >&2; exit 2 ;;
  escalation) echo "factory-new: escalation has no template yet (factory#23 defines it)" >&2; exit 2 ;;
  *)          echo "factory-new: unknown type: ${type}" >&2; exit 2 ;;
esac

keys=(); vals=(); title=""; pstage="execute"
for kv in "$@"; do
  [[ "${kv}" =~ ^([a-z_]+)=(.*)$ ]] || { echo "factory-new: not key=value: ${kv}" >&2; exit 2; }
  k="${BASH_REMATCH[1]}"; v="${BASH_REMATCH[2]}"
  if [[ "${type}" == compiled-prompt && "${k}" == stage ]]; then
    [[ "${v}" =~ ^[a-z]+$ ]] || { echo "factory-new: bad stage: ${v}" >&2; exit 2; }
    pstage="${v}"; continue
  fi
  [[ "${k}" == title ]] && title="${v}"
  keys+=("${k}"); vals+=("${v}")
done
[[ "${type}" != manifest || -n "${title}" ]] || { echo "factory-new: a manifest needs title=..." >&2; exit 2; }

loc="$("${HERE}/factory-config.sh" locate "${ref}")" || exit 2
work_dir="$(sed -n 's/^work_dir=//p' < <(printf '%s\n' "${loc}"))"; eval "work_dir=${work_dir}"   # %q-quoted by factory-config.sh

prompt_id=""; sentered="<stage entered>"
if [[ "${type}" == compiled-prompt ]]; then
  # The next prompt is numbered after the highest existing one, so it is the
  # newest prompt, the one session-check.sh --attempt reads (#41 review F1 a).
  # The listing is scripts/lib/prompts.sh (review attempt 2 N1), which
  # `factory session-check` mirrors in Go (internal/sessioncheck ListPrompts,
  # #102): a name it doesn't expect refuses here too.
  hi=0; prevp=""
  if [[ -d "${work_dir}" ]]; then
    plist="$(prompt_list "${work_dir}" "${pstage}")" || { echo "factory-new: refused: the prompts in ${work_dir} can't be read as prompt-${pstage}-<n>.md (above); nothing written" >&2; exit 1; }
    if [[ -n "${plist}" ]]; then last="$(tail -n 1 < <(printf '%s\n' "${plist}"))"; hi="${last%% *}"; prevp="${last#* }"; fi
  fi
  i=$((hi+1))
  # Stage entered (review attempt 2 N2): the `entered` of the manifest's
  # current entry, which must be this prompt's stage. #102 Q2 (K1): a manifest
  # that is missing, unreadable, empty, not in an entry of this stage, or whose
  # entry has no entered refuses, nothing written: such a prompt could never
  # pass session-check.sh --attempt. #102 Q3: `entered` is reset at each entry,
  # so an earlier entry's is never carried over. This stays shell, an exception
  # to ADR-001 D7 recorded on factory#102 (spec D1 b, 2026-12-10).
  man="$(sed -n 's/^manifest=//p' < <(printf '%s\n' "${loc}"))"; eval "man=${man}"
  if [[ ! -e "${man}" && ! -L "${man}" ]]; then
    echo "factory-new: REFUSED. cannot read the manifest ${man}: there is none (create it with factory-new manifest); nothing written" >&2; exit 2
  fi
  if [[ ! -f "${man}" || ! -r "${man}" ]]; then
    echo "factory-new: REFUSED. cannot read the manifest ${man}: not a readable regular file; nothing written" >&2; exit 2
  fi
  [[ -s "${man}" ]] || { echo "factory-new: REFUSED. the manifest ${man} is empty; nothing written" >&2; exit 2; }
  cur_entry="$(awk 'NR==1 && $0!="---" {exit} NR>1 && $0=="---" {exit}
    /^  - name: / {n=$3; e=""} /^    entered: / {e=$2} END {print n" "e}' "${man}")" \
    || { echo "factory-new: REFUSED. cannot read the manifest ${man}; nothing written" >&2; exit 2; }
  if [[ "${cur_entry%% *}" != "${pstage}" ]]; then
    echo "factory-new: REFUSED. ${man##*/} is not in the ${pstage} stage (its last stage entry is '${cur_entry%% *}'); a ${pstage} prompt is written after the ${pstage} entry opens; nothing written" >&2; exit 2
  fi
  sentered="${cur_entry#* }"
  [[ -n "${sentered}" ]] || { echo "factory-new: REFUSED. ${man##*/}'s current ${pstage} entry has no entered time; nothing written" >&2; exit 2; }
  # #102 review I3 (K1): entered must be a bare time, the schema's timestamp
  # (ISO 8601 UTC, to the second). null, ~ or a quoted value would be written
  # into Stage entered and could never equal what --attempt decodes.
  [[ "${sentered}" =~ ^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}Z$ ]] \
    || { echo "factory-new: REFUSED. ${man##*/}'s current ${pstage} entry has entered '${sentered}', which is not a time (YYYY-MM-DDThh:mm:ssZ, unquoted); nothing written" >&2; exit 2; }
  out="prompt-${pstage}-${i}.md"; prompt_id="${num}-${pstage}-${i}"
  # #41 D2: an attempt starts with its prompt, so the fresh-session check runs
  # here: no new prompt in the session that ran the previous (highest) one.
  # Except execute (#188): attempt 2 runs in the same session (rule 7, Alexis
  # 2026-12-11); session-check.sh --attempt, run right after, still checks the
  # previous prompt records a session. A review prompt stays fresh.
  if [[ -n "${prevp}" && "${pstage}" != execute ]]; then
    src=0
    "${HERE}/session-check.sh" "${prevp}" >&2 || src=$?
    [[ ${src} -eq 0 ]] || { echo "factory-new: refused: the fresh-session check failed against ${prevp##*/} (exit ${src}); nothing written" >&2; exit "${src}"; }
  fi
fi
target="${work_dir}/${out}"
[[ ! -e "${target}" ]] || { echo "factory-new: ${target} exists; refusing to overwrite" >&2; exit 1; }

tmpd=""
tmp_dir tmpd
trap 'rm -rf "${tmpd}"' EXIT
tmp="${tmpd}/${out}"

# Placeholders: literal replacement, values passed through the environment.
P_ID="${num}" P_REF="${ref}" P_REPO="${repo}" P_ISSUE="https://github.com/${repo}/issues/${num}" \
P_DATE="$(date -u +%Y-%m-%d)" P_NOW="$(date -u +%Y-%m-%dT%H:%M:%SZ)" P_TITLE="${title}" \
P_PID="${prompt_id}" P_STAGE="${pstage}" P_TYPE="${type}" P_SENT="${sentered}" \
awk '
  function rep(s, a, b,   i, r) { r=""; while ((i=index(s, a)) > 0) { r=r substr(s, 1, i-1) b; s=substr(s, i+length(a)) } return r s }
  {
    s=$0
    s=rep(s, "<id>", ENVIRON["P_ID"]); s=rep(s, "<OWNER/REPO#N>", ENVIRON["P_REF"])
    s=rep(s, "<owner/name>", ENVIRON["P_REPO"]); s=rep(s, "<issue link>", ENVIRON["P_ISSUE"])
    s=rep(s, "<YYYY-MM-DD>", ENVIRON["P_DATE"]); s=rep(s, "<ISO 8601 UTC>", ENVIRON["P_NOW"])
    if (ENVIRON["P_TITLE"] != "") s=rep(s, "<title>", ENVIRON["P_TITLE"])
    if (ENVIRON["P_TYPE"] == "compiled-prompt") {
      s=rep(s, "<prompt-id>", ENVIRON["P_PID"]); s=rep(s, "<stage>", ENVIRON["P_STAGE"]); s=rep(s, "<work item id>", ENVIRON["P_REF"])
      s=rep(s, "<stage entered>", ENVIRON["P_SENT"])
    }
    print s
  }' "${TPL}/${tpl}" >"${tmp}"

yaml_value() { # value -> a YAML scalar
  if [[ "$1" =~ ^(null|true|false|-?[0-9]+)$ || "$1" =~ ^\[.*\]$ ]]; then printf '%s' "$1"; return; fi
  local s="${1//\\/\\\\}"; s="${s//\"/\\\"}"; printf '"%s"' "${s}"
}
for i in ${keys[@]+"${!keys[@]}"}; do
  K="${keys[$i]}" V="$(yaml_value "${vals[$i]}")" awk '
    NR==1 { print; if ($0 != "---") bad=1; next }
    !done && !bad && index($0, ENVIRON["K"]":")==1 { print ENVIRON["K"]": "ENVIRON["V"]; done=1; next }
    !done && !bad && $0=="---" { print ENVIRON["K"]": "ENVIRON["V"]; done=1 }
    { print }
    END { if (bad) exit 3 }' "${tmp}" >"${tmp}.k" || { echo "factory-new: template ${tpl} has no frontmatter" >&2; exit 2; }
  mv "${tmp}.k" "${tmp}"
done

rc=0; check="$("${HERE}/artifact-check.sh" --require-type "${tmp}" 2>&1)" || rc=$?
if [[ ${rc} -ne 0 ]]; then
  # The check prints the resolved path (macOS: /private/var/...), so rewrite
  # that one first, then the path as created. Literal replacement, not sed.
  rtmp="$(cd "$(dirname "${tmp}")" && pwd -P)/$(basename "${tmp}")"
  A="${rtmp}" B="${tmp}" TGT="${target}" awk '
    function rep(s, a, b,   i, r) { r=""; while ((i=index(s, a)) > 0) { r=r substr(s, 1, i-1) b; s=substr(s, i+length(a)) } return r s }
    { print rep(rep($0, ENVIRON["A"], ENVIRON["TGT"]), ENVIRON["B"], ENVIRON["TGT"]) }' < <(printf '%s\n' "${check}") >&2
  if [[ ${rc} -eq 1 ]]; then
    echo "factory-new: the rendered ${type} is invalid; nothing written" >&2
    exit 1
  fi
  echo "factory-new: scripts/artifact-check.sh could not run the check (exit ${rc}); nothing written" >&2
  exit 2
fi
mkdir -p "${work_dir}"
( set -C; cat "${tmp}" >"${target}" ) 2>/dev/null || { echo "factory-new: ${target} exists; refusing to overwrite" >&2; exit 1; }
echo "${target}"
