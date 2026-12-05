#!/usr/bin/env bash
# Read and write a work item's manifest (templates/manifest.md).
#
# Usage:
#   scripts/manifest.sh get MANIFEST KEY              -> value ('' when null or absent)
#   scripts/manifest.sh set MANIFEST KEY VALUE        set a top-level frontmatter scalar; KEY
#                                                     must be in schemas/manifest.schema.yaml
#   scripts/manifest.sh log MANIFEST STAGE TEXT       append a row to the ## Log table
#   scripts/manifest.sh last-log MANIFEST [PATTERN]   the last log row (matching PATTERN)
#   scripts/manifest.sh advance MANIFEST EVIDENCE NEXT TEXT
#       close the current stage through its gate: refuse a NEXT that is not
#       one of the schema's `stage` values (exit 2), then validate the item's
#       work directory (scripts/artifact-check.sh --require-type; a violation
#       exits 1 with nothing written), then set its `left` and `gate_evidence`
#       together, append NEXT's entry, set `stage`, log TEXT. Last, validate
#       the manifest as written; on a violation it is restored to its previous
#       content (exit 1). EVIDENCE is written double-quoted when it is not a
#       plain YAML scalar. NEXT must be later than the current stage (exit 2:
#       going back is `reopen`). From spec to execute it needs `appetite`
#       (exit 2: record the appetite Alexis confirmed, or go to split). To
#       done it also writes `closed_as: completed`.
#   scripts/manifest.sh reopen MANIFEST STAGE REASON
#       send the item back to STAGE, strictly earlier than the current one:
#       close the current entry with `left` and `reopened: REASON` (never gate
#       evidence), append STAGE's entry, set `stage`, log "<cur> ⟲ STAGE".
#       Refuses a done item, an empty REASON and a STAGE that is not earlier
#       (exit 2, nothing written). Validated and restored like advance. Never
#       touches the tracker or its labels.
#   scripts/manifest.sh close-unfinished MANIFEST AS EVIDENCE TEXT
#       end an item that did not finish: AS is duplicate or merged (EVIDENCE is
#       the superseding item, OWNER/REPO#N, written as `superseded_by`) or
#       wont-do (EVIDENCE is the https link to Alexis's recorded decision).
#       EVIDENCE closes the open entry as its gate evidence; sets `stage: done`
#       and `closed_as: AS`; logs TEXT. Validated and restored like advance.
#
# Frontmatter is the block between the first two '---' lines. `get` drops a
# trailing '# comment' and surrounding quotes. `set` replaces the key's line,
# or inserts it before the closing '---'; the value is written as given (use
# `null` for none). `log` writes a row "| <now UTC> | STAGE | TEXT |" after the
# last row of the table under "## Log", and sets `updated` to the same time.
# Shared by sync-check, claim, checkpoint and resume.
set -euo pipefail
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/lib/tmp.sh" || exit 2

usage() { sed -n '/^# Usage:/,/^# Frontmatter/p' "$0" | sed '$d; s/^# \{0,1\}//' >&2; exit 2; }
[[ $# -ge 2 ]] || usage
op="$1"; f="$2"; shift 2
[[ -r "${f}" ]] || { echo "manifest: cannot read ${f}" >&2; exit 2; }
now() { date -u +%Y-%m-%dT%H:%M:%SZ; }
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
SCHEMA="${HERE}/../schemas/manifest.schema.yaml"

# The keys the manifest schema defines: the two-space-indented names under its
# top-level `properties:` (the schema keeps one key per line for this reader).
schema_keys() {
  [[ -r "${SCHEMA}" ]] || { echo "manifest: no schema at ${SCHEMA}" >&2; exit 2; }
  awk '/^properties:/ {p=1; next} p && /^[^ #]/ {p=0} p && /^  [a-z_]+:/ {sub(/^  /, ""); sub(/:.*/, ""); print}' "${SCHEMA}"
}

# The values the manifest schema allows for `stage`: the flow list on the
# `enum:` line under the two-space-indented `stage:` property.
stage_values() {
  [[ -r "${SCHEMA}" ]] || { echo "manifest: no schema at ${SCHEMA}" >&2; exit 2; }
  awk '/^properties:/ {p=1; next} p && /^[^ #]/ {p=0}
       p && /^  stage:/ {s=1; next} s && /^  [a-z_]+:/ {exit}
       s && /^    enum: *\[/ { sub(/^    enum: *\[/, ""); sub(/\].*$/, ""); n=split($0, a, /, */); for (i=1; i<=n; i++) print a[i]; exit }' "${SCHEMA}"
}

# A value as a YAML scalar: as given when it reads as a plain scalar, else
# double-quoted (': ', ' #', a leading indicator, or a trailing ':').
yaml_scalar() {
  local v="$1"
  case "${v}" in
    *': '*|*' #'*|*:|[-?:,\[\]{}#\&*!\|\>\'\"%@\`]*|' '*|*' ') v="${v//\\/\\\\}"; v="${v//\"/\\\"}"; printf '"%s"' "${v}" ;;
    *) printf '%s' "${v}" ;;
  esac
}

get() {
  awk -v k="$1" '
    NR==1 && $0!="---" { exit }
    NR>1 && $0=="---" { exit }
    NR>1 && index($0, k":")==1 {
      v=substr($0, length(k)+2); sub(/[ \t]+#.*$/, "", v); gsub(/^[ \t]+|[ \t]+$/, "", v)
      gsub(/^"|"$/, "", v); if (v=="null" || v=="~") v=""; print v; exit }
  ' "${f}"
}

# A repo's gate targets, space-separated, from factory.yaml text on stdin (#71).
gate_list() {
  awk -v r="  $1:" '
    $0 == r { inrepo = 1; next }
    inrepo && /^  [^ ]/ { inrepo = 0 }
    inrepo && /^    gate:[[:space:]]*\[/ { s = $0; sub(/^[^[]*\[/, "", s); sub(/\].*$/, "", s); gsub(/,/, " ", s); gsub(/[[:space:]]+/, " ", s); sub(/^ /, "", s); sub(/ $/, "", s); print s; exit }
  '
}

# The repo's merge mode from factory.yaml `repos.<owner/repo>.merge` ('' when
# the repo isn't listed) (#71, D1).
merge_mode() {
  [[ -n "$1" && -r "${HERE}/../factory.yaml" ]] || return 0
  awk -v r="  $1:" '
    $0 == r { inrepo = 1; next }
    inrepo && /^  [^ ]/ { inrepo = 0 }
    inrepo && /^    merge:/ { v = $0; sub(/^    merge:[[:space:]]*/, "", v); sub(/[[:space:]]+#.*$/, "", v); print v; exit }
  ' "${HERE}/../factory.yaml"
}

set_key() { # key value
  local tmp
  tmp_file tmp "$(dirname "${f}")"
  awk -v k="$1" -v v="$2" '
    NR==1 { print; if ($0!="---") bad=1; next }
    !done && !bad && index($0, k":")==1 { print k": "v; done=1; next }
    !done && !bad && $0=="---" { print k": "v; done=1; print; next }
    { print }
    END { if (bad) exit 3 }
  ' "${f}" >"${tmp}" || { rm -f "${tmp}"; echo "manifest: ${f} has no frontmatter" >&2; exit 2; }
  mv "${tmp}" "${f}"
}

append_log() { # stage text
  local ts tmp
  ts="$(now)"
  tmp_file tmp "$(dirname "${f}")"
  local row="| ${ts} | $1 | $2 |"
  awk -v row="${row}" '
    { line[NR]=$0 }
    /^## Log[[:space:]]*$/ { inlog=1; next }
    inlog && /^## / { inlog=0 }
    inlog && /^\|/ { last=NR }
    END {
      if (!last) exit 3
      for (i=1; i<=NR; i++) { print line[i]; if (i==last) print row }
    }
  ' "${f}" >"${tmp}" || { rm -f "${tmp}"; echo "manifest: ${f} has no ## Log table" >&2; exit 2; }
  mv "${tmp}" "${f}"
  set_key updated "${ts}"
  echo "${row}"
}

# The position of a stage in the schema's order (context ... verify, done).
stage_pos() { stage_values | grep -nxF -- "$1" | cut -d: -f1 || true; }   # empty when not a stage

# From here on, any exit before commit_write puts the previous content back.
begin_write() {
  bak=""
  tmp_file bak
  cp "${f}" "${bak}"
  restore=1
  trap 'if [[ ${restore} -eq 1 ]]; then cp "${bak}" "${f}"; fi; rm -f "${bak}"' EXIT
}
# Validate the manifest as written; on a violation the trap restores it.
commit_write() { # what
  local rc=0
  "${HERE}/artifact-check.sh" --require-type "${f}" >&2 || rc=$?
  [[ ${rc} -eq 0 ]] || { echo "manifest: the manifest after $1 is not valid (scripts/artifact-check.sh); restored, nothing changed" >&2; exit "${rc}"; }
  restore=0
}

# Close the current stage's (last) entry at TS, then append NEXT's entry
# unless NEXT is done. EV (gate evidence) or RE (reopened reason) come from
# the environment, already YAML scalars; exactly one is set.
close_entry() { # cur next ts
  local tmp rc=0
  tmp_file tmp "$(dirname "${f}")"
  awk -v cur="$1" -v next_="$2" -v ts="$3" '
    BEGIN { ev=ENVIRON["EV"]; re=ENVIRON["RE"] }   # not -v: awk would read backslashes in them as escapes
    { line[NR]=$0 }
    $0 == "  - name: "cur { start=NR }
    END {
      if (!start) exit 3
      for (i=start+1; i<=NR && line[i] ~ /^    /; i++) end=i
      if (!end) end=start
      for (i=1; i<=NR; i++) {
        if (i>start && i<=end && line[i] ~ /^    left: /) { if (line[i] !~ /^    left: null/) bad=1; line[i]="    left: "ts; sawleft=1 }
        if (i>start && i<=end && line[i] ~ /^    gate_evidence: /) { if (ev!="") line[i]="    gate_evidence: "ev; sawev=1 }
        print line[i]
        if (i==end && !sawleft) print "    left: "ts
        if (i==end && !sawev) print "    gate_evidence: " (ev!="" ? ev : "null")
        if (i==end && re!="") print "    reopened: "re
        if (i==end && next_!="done") { print "  - name: "next_; print "    entered: "ts; print "    left: null"; print "    gate_evidence: null" }
      }
      if (bad) exit 4
    }
  ' "${f}" >"${tmp}" || { rc=$?; rm -f "${tmp}"; [[ ${rc} -eq 4 ]] && echo "manifest: stage $1 is already closed" >&2 || echo "manifest: no entry for stage $1" >&2; exit 2; }
  mv "${tmp}" "${f}"
}

advance() { # evidence next text
  local ev="$1" next="$2" text="$3" cur ts
  [[ -n "${ev}" ]] || { echo "manifest: advance needs gate evidence (left is never set without it)" >&2; exit 2; }
  local stages; stages="$(stage_values)"
  [[ -n "${stages}" ]] || { echo "manifest: no stage values in ${SCHEMA}" >&2; exit 2; }
  grep -qxF -- "${next}" <<<"${stages}" || { echo "manifest: ${next} is not a stage (schemas/manifest.schema.yaml: $(tr '\n' ' ' <<<"${stages}"| sed 's/ $//')); stage not advanced" >&2; exit 2; }
  cur="$(get stage)"
  local pc np; pc="$(stage_pos "${cur}")"; np="$(stage_pos "${next}")"
  [[ -n "${pc}" ]] || { echo "manifest: current stage '${cur}' is not a stage; stage not advanced" >&2; exit 2; }
  [[ ${np} -gt ${pc} ]] || { echo "manifest: advance moves forward only (${cur} → ${next}); to go back, use: manifest.sh reopen MANIFEST ${next} REASON" >&2; exit 2; }
  if [[ "${cur}" == spec && "${next}" == execute && -z "$(get appetite)" ]]; then
    echo "manifest: spec → execute needs an appetite of 2 days or less (stages/spec.md): record the appetite Alexis confirmed at the spec gate (manifest.sh set MANIFEST appetite '1 day'), or go to split; stage not advanced" >&2; exit 2
  fi
  local rc=0
  "${HERE}/artifact-check.sh" --require-type "$(dirname "${f}")" >&2 || rc=$?
  [[ ${rc} -eq 0 ]] || { echo "manifest: the work directory is not valid (scripts/artifact-check.sh); stage not advanced" >&2; exit "${rc}"; }
  # #71 (D1, D2): closing execute in a direct-push repo needs a gate-check.sh
  # PASS log as evidence: its first word names gate-<full sha>.log in this
  # manifest's folder, whose last line is `gate-check: PASS <that sha>`.
  # I1 (review 2, Alexis): closing execute fails closed unless the repo's merge
  # mode reads as exactly direct-push or pull-request (factory.yaml missing or
  # unreadable, the repo not listed, or anything unexpected on its line).
  local mmode=""
  if [[ "$(get stage)" == execute ]]; then
    mmode="$(merge_mode "$(get repo)")"
    [[ "${mmode}" == direct-push || "${mmode}" == pull-request ]] \
      || { echo "manifest: can't read the merge mode of '$(get repo)' from factory.yaml (got '${mmode}'); closing execute fails closed (#71); stage not advanced" >&2; exit 2; }
  fi
  if [[ "${mmode}" == direct-push ]]; then
    local lg="${ev%%[[:space:]]*}" lsha
    lg="${lg%:}"   # "gate-<sha>.log: text" is allowed
    [[ "${lg}" =~ ^gate-[0-9a-f]{40}\.log$ ]] \
      || { echo "manifest: closing execute in a direct-push repo needs a gate-check.sh log as evidence (gate-<sha>.log; scripts/gate-check.sh, #71); stage not advanced" >&2; exit 2; }
    lsha="${lg#gate-}"; lsha="${lsha%.log}"
    [[ -f "$(dirname "${f}")/${lg}" ]] || { echo "manifest: ${lg} is not in $(dirname "${f}"); stage not advanced" >&2; exit 2; }
    [[ "$(tail -n 1 "$(dirname "${f}")/${lg}")" == "gate-check: PASS ${lsha}" ]] \
      || { echo "manifest: ${lg} does not end in 'gate-check: PASS ${lsha}'; stage not advanced" >&2; exit 2; }
    # I3 (review 2): the commit the log records in its first line is the one in its name.
    [[ "$(head -n 1 "$(dirname "${f}")/${lg}")" == "gate-check: ${lsha}" ]] \
      || { echo "manifest: ${lg} records commit '$(head -n 1 "$(dirname "${f}")/${lg}" | sed 's/^gate-check: //')', not ${lsha}; stage not advanced" >&2; exit 2; }
    # F1 (Alexis, 2026-12-05, a): the log names the head of the manifest's
    # branch in the repo's local clone; a missing or unresolvable branch fails closed.
    local mrepo mbranch clone head want got
    mrepo="$(get repo)"; mbranch="$(get branch)"
    [[ -n "${mbranch}" ]] || { echo "manifest: closing execute needs the manifest's branch (the log must name its head, #71); stage not advanced" >&2; exit 2; }
    clone="$("${HERE}/factory-config.sh" locate "${mrepo}#$(get id)" 2>/dev/null | sed -n 's/^clone=//p' | sed 's/\\\(.\)/\1/g')"
    [[ -n "${clone}" && -d "${clone}" ]] || { echo "manifest: no local clone for ${mrepo} (scripts/factory-config.sh locate); stage not advanced" >&2; exit 2; }
    head="$(git -C "${clone}" rev-parse --verify --quiet "${mbranch}^{commit}")" \
      || { echo "manifest: branch ${mbranch} does not resolve to a commit in ${clone}; stage not advanced" >&2; exit 2; }
    [[ "${head}" == "${lsha}" ]] || { echo "manifest: ${lg} is for ${lsha}, but ${mbranch} is at ${head}; run scripts/gate-check.sh on the head; stage not advanced" >&2; exit 2; }
    # F2: the targets the log records are the repo's gate list at that commit.
    want="$(git -C "${clone}" show "${lsha}:factory.yaml" 2>/dev/null | gate_list "${mrepo}")"
    got="$(sed -n 's/^targets: //p' "$(dirname "${f}")/${lg}" | head -n 1)"
    [[ -n "${want}" && "${got}" == "${want}" ]] \
      || { echo "manifest: ${lg} ran targets '${got}', but factory.yaml at ${lsha} lists '${want}' for ${mrepo}; stage not advanced" >&2; exit 2; }
  fi
  begin_write
  ts="$(now)"
  EV="$(yaml_scalar "${ev}")" RE="" close_entry "${cur}" "${next}" "${ts}"
  set_key stage "${next}"
  [[ "${next}" != "done" ]] || set_key closed_as completed
  local row; row="$(append_log "${cur} → ${next}" "${text}")"
  commit_write "advance"
  echo "${row}"
}

reopen() { # stage reason
  local to="$1" reason="$2" cur ts
  [[ -n "${reason}" ]] || { echo "manifest: reopen needs a reason (it is recorded, never gate evidence)" >&2; exit 2; }
  cur="$(get stage)"
  [[ "${cur}" != "done" ]] || { echo "manifest: the item is done; a done item is not reopened" >&2; exit 2; }
  [[ "${to}" != "done" ]] || { echo "manifest: done is not a stage to reopen to" >&2; exit 2; }
  local pc tp; pc="$(stage_pos "${cur}")"; tp="$(stage_pos "${to}")"
  [[ -n "${tp}" ]] || { echo "manifest: ${to} is not a stage (schemas/manifest.schema.yaml)" >&2; exit 2; }
  [[ -n "${pc}" && ${tp} -lt ${pc} ]] || { echo "manifest: reopen goes back only (${cur} ⟲ ${to}); to go forward, use advance" >&2; exit 2; }
  begin_write
  ts="$(now)"
  EV="" RE="$(yaml_scalar "${reason}")" close_entry "${cur}" "${to}" "${ts}"
  set_key stage "${to}"
  local row; row="$(append_log "${cur} ⟲ ${to}" "${reason}")"
  commit_write "reopen"
  echo "${row}"
}

close_unfinished() { # as evidence text
  local as="$1" ev="$2" text="$3" cur ts
  case "${as}" in
    duplicate|merged) [[ "${ev}" =~ ^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+#[1-9][0-9]*$ ]] || { echo "manifest: ${as} needs the superseding item as OWNER/REPO#N, got '${ev}'" >&2; exit 2; } ;;
    wont-do) [[ "${ev}" == https://* ]] || { echo "manifest: wont-do needs the https link to Alexis's recorded decision, got '${ev}'" >&2; exit 2; } ;;
    *) echo "manifest: close-unfinished takes duplicate, merged or wont-do, not '${as}' (a finished item is advance … done)" >&2; exit 2 ;;
  esac
  cur="$(get stage)"
  [[ "${cur}" != "done" ]] || { echo "manifest: the item is already done" >&2; exit 2; }
  begin_write
  ts="$(now)"
  EV="$(yaml_scalar "${ev}")" RE="" close_entry "${cur}" "done" "${ts}"
  set_key stage "done"
  set_key closed_as "${as}"
  [[ "${as}" == wont-do ]] || set_key superseded_by "${ev}"
  local row; row="$(append_log "${cur} → done (${as})" "${text}")"
  commit_write "close-unfinished"
  echo "${row}"
}

case "${op}" in
  get)      [[ $# -eq 1 ]] || usage; get "$1" ;;
  set)      [[ $# -eq 2 ]] || usage
            schema_keys | grep -qxF -- "$1" || { echo "manifest: ${1} is not a manifest key (schemas/manifest.schema.yaml)" >&2; exit 2; }
            set_key "$1" "$2" ;;
  log)      [[ $# -eq 2 ]] || usage; append_log "$1" "$2" ;;
  advance)  [[ $# -eq 3 ]] || usage; advance "$1" "$2" "$3" ;;
  reopen)   [[ $# -eq 2 ]] || usage; reopen "$1" "$2" ;;
  close-unfinished) [[ $# -eq 3 ]] || usage; close_unfinished "$1" "$2" "$3" ;;
  last-log) awk '/^## Log[[:space:]]*$/ {l=1; next} l && /^## / {l=0} l && /^\| [0-9][0-9][0-9][0-9]-/ {print}' "${f}" \
              | { if [[ $# -ge 1 && -n "$1" ]]; then grep -E -- "$1" || true; else cat; fi; } | tail -n 1 ;;
  *) usage ;;
esac
