#!/usr/bin/env bash
# Read and write a work item's manifest (templates/manifest.md).
#
# Usage:
#   scripts/manifest.sh get MANIFEST KEY              -> value ('' when null or absent); runs
#                                                     `factory manifest get`, which refuses
#                                                     (exit 2) a manifest it can't read
#                                                     (factory#168; factory manifest --help)
#   scripts/manifest.sh set MANIFEST KEY VALUE        set a top-level frontmatter scalar; KEY
#                                                     must be in schemas/manifest.schema.yaml
#                                                     then validate the manifest as written
#                                                     (scripts/artifact-check.sh); invalid, or
#                                                     the check can't run: restored, non-zero
#   scripts/manifest.sh log MANIFEST STAGE TEXT       append a row to the ## Log table
#   scripts/manifest.sh last-log MANIFEST [PATTERN]   the last log row (matching PATTERN)
#   scripts/manifest.sh needs-gate-log MANIFEST       whether closing execute for the manifest's
#                                                     repo needs a gate-check.sh log, advance's
#                                                     own rule (#204): exit 0 yes (direct-push,
#                                                     or the entry has a `gate` key), 1 no
#                                                     (pull-request, no `gate`: CI is the
#                                                     evidence), 2 can't tell (factory.yaml
#                                                     unreadable, the repo not listed, another
#                                                     merge mode, an entry line not in canonical
#                                                     form). Reads factory.yaml; writes nothing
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
#       (exit 2: record the appetite, up to 2 days with no approval, or go
#       to split, #125). Closing spec, and entering execute from any stage,
#       needs `threat_class` (exit 2, #177). Opening an execute attempt past
#       factory.yaml's execute retry_budget (2) needs Alexis's override line
#       (exit 2, #177; see attempt_guard). To done it also writes `closed_as: completed`. After the write it mirrors
#       NEXT to the tracker (set-stage, then close at done, then the closing
#       comment, appetite against actual, #11: logged when it fails, never
#       failing the close), the steps in order,
#       each one's status tested: exit 4 when the tracker is deferred (logged
#       "mirror deferred"), exit 3 when it failed (logged "mirror failed");
#       the manifest has changed either way.
#   scripts/manifest.sh reopen MANIFEST STAGE REASON
#       send the item back to STAGE, strictly earlier than the current one:
#       close the current entry with `left` and `reopened: REASON` (never gate
#       evidence), append STAGE's entry, set `stage`, log "<cur> ⟲ STAGE".
#       Refuses a done item, an empty REASON, a STAGE that is not earlier,
#       and, to execute, a manifest without `threat_class` or an attempt past
#       the retry budget without Alexis's override line (exit 2, nothing
#       written; #177). Validated and restored like advance; then
#       mirrors STAGE to the tracker (set-stage) like advance. Never touches the
#       tracker's labels: add one the contract names after it.
#   scripts/manifest.sh close-unfinished MANIFEST AS EVIDENCE TEXT
#       end an item that did not finish: AS is duplicate or merged (EVIDENCE is
#       the superseding item, OWNER/REPO#N, written as `superseded_by`) or
#       wont-do (EVIDENCE is the https link to Alexis's recorded decision).
#       EVIDENCE closes the open entry as its gate evidence; sets `stage: done`
#       and `closed_as: AS`; logs TEXT. Validated and restored like advance;
#       then mirrors done and closes the issue with the reason AS maps to.
#
# Frontmatter is the block between the first two '---' lines. The internal
# reader `get` (advance, reopen, close-unfinished) drops a trailing '# comment'
# and surrounding quotes; the `get` subcommand is factory's. `set` replaces the key's line,
# or inserts it before the closing '---'. The value is written as given only
# when it is a plain scalar or exactly one quoted scalar; anything else is
# quoted (yaml_scalar), so the frontmatter stays valid YAML (use `null` for
# none). `log` writes a row "| <now UTC> | STAGE | TEXT |" after the
# last row of the table under "## Log", and sets `updated` to the same time.
# Shared by sync-check, claim, checkpoint and resume.

# `get` is `factory manifest get` (factory#168, M-2 of #145; ADR-001 D2 as
# amended in v1.1): dispatched before any check here, to <clone>/bin/factory,
# found from this file's real path. Its contract is `factory manifest --help`;
# 3 is a refused pin, and 127 a missing bin/factory (run make install). The
# other subcommands stay in shell, with their internal reader (#145 spec D1).
if [[ "${1:-}" == get ]]; then
  s="${BASH_SOURCE[0]}"
  while [[ -L "${s}" ]]; do t="$(readlink "${s}")"; [[ "${t}" == /* ]] || t="$(dirname "${s}")/${t}"; s="${t}"; done
  clone="$(cd "$(dirname "${s}")/.." && pwd -P)" || { echo "manifest: can't find the factory clone from ${BASH_SOURCE[0]}" >&2; exit 2; }
  exec env FACTORY_CLONE="${clone}" "${clone}/bin/factory" manifest "$@"
fi

set -euo pipefail
# shellcheck source=scripts/lib/tmp.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/lib/tmp.sh" || exit 2
# shellcheck source=scripts/lib/gate-log.sh  # gate_list, gate_log_check: shared with the pre-push hook (#72 D4)
. "${BASH_SOURCE%/*}/lib/gate-log.sh" || exit 2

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

# A value for `set` (#55): one that is exactly one quoted scalar is kept as
# given: "..." with no unescaped " inside and no escaped closing quote, or
# '...' whose inner quotes all come in '' pairs. Anything else, including
# '"Foo" vs "Bar"' (review F1), goes through yaml_scalar, so a value holding
# ': ' or stray quotes is quoted and a plain one is written as before.
SV_UNESC_DQ='(^|[^\\])(\\\\)*"'   # a " after an even run of backslashes
SV_ODD_TAIL='(^|[^\\])\\(\\\\)*$'  # an odd run of backslashes at the end
set_value() {
  local v="$1" in
  if [[ ${#v} -ge 2 && "${v}" == \"*\" ]]; then
    in="${v:1:${#v}-2}"
    if [[ ! "${in}" =~ ${SV_UNESC_DQ} && ! "${in}" =~ ${SV_ODD_TAIL} ]]; then printf '%s' "${v}"; return; fi
  elif [[ ${#v} -ge 2 && "${v}" == \'*\' ]]; then
    in="${v:1:${#v}-2}"; in="${in//\'\'/}"
    if [[ "${in}" != *\'* ]]; then printf '%s' "${v}"; return; fi
  fi
  yaml_scalar "${v}"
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

# The repo's merge mode from factory.yaml `repos.<owner/repo>.merge` ('' when
# the repo isn't listed) (#71, D1).
merge_mode() {
  [[ -n "$1" && -r "${HERE}/../factory.yaml" ]] || return 0
  awk -v r="  $1:" '
    $0 == r { inrepo = 1; next }
    inrepo && /^  [^ #]/ { inrepo = 0 }
    inrepo && /^    merge:/ { v = $0; sub(/^    merge:[[:space:]]*/, "", v); sub(/[[:space:]]+#.*$/, "", v); print v; exit }
  ' "${HERE}/../factory.yaml"
}

# Whether the repo lists a `gate:` key in factory.yaml `repos.<owner/repo>`
# (#123, D1 a): such a repo closes execute only on a gate-check.sh log,
# whatever its merge mode.
#
# The entry is accepted only in its canonical form (#123 review attempt 2 F1', K1;
# orchestrator decision, 2026-12-06): the entry line `  <owner/repo>:` once;
# under it `    merge: <word>`, `    gate: [<word>, ...]` and `    standards:`,
# each at most once, and under standards `      <key>: <value>` lines; blank
# lines; a trailing ` # comment` on a value line. Any other line inside the
# entry is refused with its number: a comment line at any indent (one past the
# entry's last line is outside it), a tab, an odd indent, a tagged, anchored,
# quoted or explicit key, an alias, anchored or tagged value, a block list. A
# line that names the repo but isn't the exact entry line is refused too.
# Known gap (#123 review attempt 3 F1''; #136): the entry ends on any line at
# column 0, or at column 2 with a non-space, without checking that it is a real
# sibling entry or top-level key. So a CR-only blank line, or a multi-line quoted
# value continued at column 0 or 2, ends the entry early and a later gate: is
# not read (exit 1), and an escaped second spelling of the repo key isn't caught.
# The refusals above hold only for lines read as inside the entry.
has_gate() { # repo -> 0: the entry lists `gate`; 1: it has none, or the repo isn't listed;
  # 2: factory.yaml can't be read, or a line read as inside the entry isn't of the
  # canonical form (named on stderr as factory.yaml:<n>). Exit 2 is a refusal,
  # never "no gate"; the shapes in the known gap above give 1 (#136).
  [[ -n "$1" ]] || return 2
  local fy="${HERE}/../factory.yaml"
  [[ -f "${fy}" && -r "${fy}" ]] || { echo "manifest: factory.yaml can't be read" >&2; return 2; }
  awk -v r="  $1:" -v name="$1" '
    function refuse(n, l) {
      printf "manifest: factory.yaml:%d: %s: not a line of the canonical repo entry (#123)\n", n, l > "/dev/stderr"
      bad = 1; exit
    }
    function val(s) { sub(/[[:space:]]+#.*$/, "", s); return s }
    $0 == r { if (seen) refuse(NR, $0); inrepo = 1; seen = 1; next }
    !inrepo { if ($0 !~ /^[[:space:]]*#/ && index($0, name)) refuse(NR, $0); next }
    /^[ ]*$/ { next }
    /^[ ]*\t/ { refuse(NR, $0) }
    /^[ ]*#/ { if (!pend) { pn = NR; pl = $0 }; pend = 1; next }
    /^[^ ]/ || /^  [^ ]/ { inrepo = 0; pend = 0; if (index($0, name)) refuse(NR, $0); next }
    pend { refuse(pn, pl) }
    /^    merge: / {
      if (m++) refuse(NR, $0)
      if (val(substr($0, 12)) !~ /^[a-z-]+$/) refuse(NR, $0)
      instd = 0; next
    }
    /^    gate: / {
      if (found++) refuse(NR, $0)
      if (val(substr($0, 11)) !~ /^\[([A-Za-z0-9_-]+(,[ ]*[A-Za-z0-9_-]+)*)?\]$/) refuse(NR, $0)
      instd = 0; next
    }
    /^    standards:/ {
      if (st++ || val(substr($0, 15)) != "") refuse(NR, $0)
      instd = 1; next
    }
    instd && /^      [a-z_]+: / {
      v = $0; sub(/^      [a-z_]+: /, "", v); v = val(v)
      if (v == "" || v ~ /^[&*!|>]/) refuse(NR, $0)
      next
    }
    { refuse(NR, $0) }
    END { if (bad) exit 2; exit !found }
  ' "${fy}"
}

# Whether closing execute in repo $1 needs a gate-check.sh log (#71 D1, #123
# D1 a; one source for advance and needs-gate-log, #204): 0 yes, 1 no, 2 can't
# tell, with the reason on stderr. Never 1 on a read it couldn't make (K1).
needs_gate_log() { # repo
  local mmode hg=0
  mmode="$(merge_mode "$1")"
  case "${mmode}" in
    direct-push) return 0 ;;
    pull-request) ;;
    *) echo "manifest: can't read the merge mode of '$1' from factory.yaml (got '${mmode}'); closing execute fails closed (#71)" >&2; return 2 ;;
  esac
  has_gate "$1" || hg=$?
  case "${hg}" in
    0) return 0 ;;
    1) return 1 ;;
    *) echo "manifest: can't read whether '$1' lists gate targets in factory.yaml (an unreadable file, or a line of its entry not in the canonical form, named above); closing execute fails closed (#123)" >&2; return 2 ;;
  esac
}

set_key() { # key value
  local tmp
  tmp_file tmp "$(dirname "${f}")"
  V="$2" awk -v k="$1" '
    BEGIN { v=ENVIRON["V"] }   # not -v: awk would read backslashes in the value as escapes
    NR==1 { print; if ($0!="---") bad=1; next }
    !done && !bad && index($0, k":")==1 { print k": "v; done=1; next }
    !done && !bad && $0=="---" { print k": "v; done=1; print; next }
    { print }
    END { if (bad) exit 3 }
  ' "${f}" >"${tmp}" || { rm -f "${tmp}"; echo "manifest: ${f} has no frontmatter" >&2; exit 2; }
  # Tested, not left to set -e (review F2, K3): a failed write stops here.
  mv "${tmp}" "${f}" || { rm -f "${tmp}"; echo "manifest: could not write ${f}" >&2; exit 2; }
}

# One table row from any text (#55): CRLF, LF and CR become `<br>` (D3), and a
# `|` not already escaped becomes `\|`, so a row never splits or adds a column.
row_text() {
  local t="$1"
  t="${t//$'\r\n'/<br>}"; t="${t//$'\n'/<br>}"; t="${t//$'\r'/<br>}"
  t="${t//\\|/$'\001'}"; t="${t//|/\\|}"; t="${t//$'\001'/\\|}"
  printf '%s' "${t}"
}

append_log() { # stage text
  local ts tmp rc=0
  ts="$(now)"
  tmp_file tmp "$(dirname "${f}")"
  local row
  row="| ${ts} | $(row_text "$1") | $(row_text "$2") |"
  ROW="${row}" awk '
    BEGIN { row=ENVIRON["ROW"] }   # not -v: escapes in the text would be processed
    { line[NR]=$0 }
    /^## Log[[:space:]]*$/ { inlog=1; next }
    inlog && /^## / { inlog=0 }
    inlog && /^\|/ { last=NR }
    END {
      if (!last) exit 3
      for (i=1; i<=NR; i++) { print line[i]; if (i==last) print row }
    }
  ' "${f}" >"${tmp}" || rc=$?
  if [[ ${rc} -ne 0 ]]; then
    rm -f "${tmp}"
    if [[ ${rc} -eq 3 ]]; then echo "manifest: ${f} has no ## Log table" >&2; else echo "manifest: writing the log row to ${f} failed (awk exit ${rc})" >&2; fi
    exit 2
  fi
  mv "${tmp}" "${f}" || { echo "manifest: could not write ${f}" >&2; exit 2; }
  set_key updated "${ts}"
  echo "${row}"
}

# The position of a stage in the schema's order (context ... verify, done).
stage_pos() { stage_values | grep -nxF -- "$1" | cut -d: -f1 || true; }   # empty when not a stage

# From here on, any exit before commit_write puts the previous content back.
begin_write() {
  bak=""
  tmp_file bak
  cp "${f}" "${bak}" || { rm -f "${bak}"; echo "manifest: could not back up ${f}; nothing written" >&2; exit 2; }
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
  mv "${tmp}" "${f}" || { rm -f "${tmp}"; echo "manifest: could not write ${f}" >&2; exit 2; }
}

# The close-item.sh checks (#55), run before anything is written: evidence
# whose first word is a file name in the work folder (no '/', ending .md, .log
# or .txt) must name a non-empty file there; evidence that is a comment URL
# must be on this item's own issue.
evidence_check() { # evidence
  local w="${1%%[[:space:]]*}"; w="${w%:}"
  if [[ "${w}" =~ ^https://github\.com/([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)/issues/([0-9]+)#issuecomment-[0-9]+$ ]]; then
    local r="${BASH_REMATCH[1]}" n="${BASH_REMATCH[2]}" mr mi
    mr="$(get repo)"; mi="$(get id)"
    if [[ "$(tr '[:upper:]' '[:lower:]' < <(printf '%s\n' "${r}"))" != "$(tr '[:upper:]' '[:lower:]' < <(printf '%s\n' "${mr}"))" || "${n}" != "${mi}" ]]; then
      echo "manifest: the evidence is a comment on ${r}#${n}, not on this item (${mr}#${mi}); stage not changed" >&2; exit 2
    fi
  elif [[ "${w}" =~ ^[A-Za-z0-9_.-]+\.(md|log|txt)$ ]]; then
    if [[ ! -s "$(dirname "${f}")/${w}" ]]; then
      echo "manifest: the evidence names ${w}, which is missing or empty in $(dirname "${f}"); stage not changed" >&2; exit 2
    fi
  fi
  return 0
}

# Mirror the stage to the tracker (#55 D1 a), called only after the manifest
# write has been validated: set-stage, then close at done with the reason
# mapped from closed_as (adapters/github-issues.md). Each step runs only if
# the one before it succeeded, tested explicitly, not left to `set -e`. A
# tracker exit 4 (budget or rate limit) logs "mirror deferred" and exits 4; any
# other failure logs "mirror failed" and exits 3. Either way the manifest has
# already changed: retry the mirror with tracker-gh.sh set-stage (and close).
# FACTORY_TRACKER replaces tracker-gh.sh (a test seam).
mirror() { # stage [closed_as]
  local tr="${FACTORY_TRACKER:-${HERE}/tracker-gh.sh}" repo id reason="" rc=0 step=set-stage owed=""
  repo="$(get repo)"; id="$(get id)"
  case "${2:-}" in
    "") ;;
    completed) reason=completed ;;
    duplicate|merged) reason=duplicate ;;
    wont-do) reason="not planned" ;;
    *) rc=2 ;;
  esac
  if [[ ${rc} -eq 0 && ( -z "${repo}" || -z "${id}" ) ]]; then rc=2; fi
  if [[ ${rc} -eq 0 ]]; then "${tr}" set-stage "${repo}" "${id}" "$1" >/dev/null || rc=$?; fi
  if [[ ${rc} -eq 0 && -n "${reason}" ]]; then step=close; "${tr}" close "${repo}" "${id}" "${reason}" >/dev/null || rc=$?; fi
  if [[ ${rc} -eq 0 && "${2:-}" == completed ]]; then closing_comment "$1"; fi
  if [[ ${rc} -eq 0 ]]; then return 0; fi
  # At done the closing comment is still owed: it comes after the close (#11).
  [[ "${2:-}" != completed ]] || owed="; the closing comment isn't posted either: once the issue is closed, run scripts/appetite.sh post on this manifest, for issue and for pr"
  if [[ ${rc} -eq 4 ]]; then
    append_log "$1" "mirror deferred: tracker ${step} exit 4 (budget or rate limit); the manifest is at $1; retry at the next stop${owed}" >/dev/null || exit 2
    echo "manifest: the manifest is at $1; the tracker mirror is deferred (${step}, exit 4); retry at the next stop${owed}" >&2; exit 4
  fi
  append_log "$1" "mirror failed: tracker ${step} exit ${rc} for '${repo}#${id}'; the manifest is at $1; nothing after ${step} ran${owed}" >/dev/null || exit 2
  echo "manifest: the manifest is at $1, but the tracker ${step} failed (exit ${rc}); nothing after it ran${owed}" >&2; exit 3
}

# The closing comment: appetite against actual (factory#11), on the issue and on
# the pull request. The item is closed by now, and a comment that can't be
# posted doesn't undo that (D6): each one that failed is logged, with what to
# run. The subshell keeps append_log's exit from ending the close.
closing_comment() { # stage
  local to crc
  for to in issue pr; do
    crc=0; "${HERE}/appetite.sh" post "${f}" "${to}" >/dev/null || crc=$?
    [[ ${crc} -ne 0 ]] || continue
    ( append_log "$1" "closing comment not posted: ${to} (exit ${crc}); the item is closed; run scripts/appetite.sh post MANIFEST ${to} on this manifest" >/dev/null ) \
      || echo "manifest: the next line could not be logged" >&2
    echo "manifest: the item is closed, but its closing comment wasn't posted (exit ${crc}); run ${HERE}/appetite.sh post ${f} ${to}" >&2
  done
}

# Execute attempts (Alexis, 2026-12-11, #177): two per item, factory.yaml's
# stages.execute.retry_budget; a split item gets them per planned PR
# (orchestrator, 2026-12-13, factory#141). The guard is `factory manifest
# attempt MANIFEST` (its --help is the contract): it counts the frontmatter's
# execute entries (for a split item, those of the current planned PR, opened
# by a "split (pr)" log row), and refuses, exit 2, an attempt past the budget
# without Alexis's override line in the manifest's body:
#   Override: execute attempt <n>, Alexis <YYYY-MM-DD>, <https link>
#   Override: PR <k> execute attempt <n>, Alexis <YYYY-MM-DD>, <https link>   (a split item)
# Anything else (no line, another attempt's line, another name, no link,
# indented, in a table row or in the frontmatter) refuses, as does a
# factory.yaml, manifest or split plan it can't read, and a missing binary.

threat_guard() { # what -> exit 2 when threat_class is not mistakes or adversarial
  local tc; tc="$(get threat_class)"
  [[ "${tc}" == mistakes || "${tc}" == adversarial ]] \
    || { echo "manifest: $1 needs threat_class (mistakes or adversarial; Alexis, 2026-12-11, #177): manifest.sh set MANIFEST threat_class mistakes; stage not changed" >&2; exit 2; }
}

attempt_guard() { # (no args) -> exit 2 when the next execute entry needs an override that isn't there
  local s="${BASH_SOURCE[0]}" t clone out rc
  while [[ -L "${s}" ]]; do t="$(readlink "${s}")"; [[ "${t}" == /* ]] || t="$(dirname "${s}")/${t}"; s="${t}"; done
  clone="$(cd "$(dirname "${s}")/.." && pwd -P)" || { echo "manifest: can't find the factory clone; stage not changed" >&2; exit 2; }
  rc=0; out="$(env FACTORY_CLONE="${clone}" "${clone}/bin/factory" manifest attempt "${f}" 2>&1 >/dev/null)" || rc=$?
  [[ ${rc} -eq 0 ]] && return 0
  if [[ ${rc} -eq 127 ]]; then
    echo "manifest: no factory binary at ${clone}/bin/factory (run make install); can't check the execute attempt; stage not changed" >&2
  else
    printf '%s\n' "${out}" >&2
  fi
  exit 2
}

advance() { # evidence next text
  local ev="$1" next="$2" text="$3" cur ts
  [[ -n "${ev}" ]] || { echo "manifest: advance needs gate evidence (left is never set without it)" >&2; exit 2; }
  local stages; stages="$(stage_values)"
  [[ -n "${stages}" ]] || { echo "manifest: no stage values in ${SCHEMA}" >&2; exit 2; }
  grep -qxF -- "${next}" < <(printf '%s\n' "${stages}") || { echo "manifest: ${next} is not a stage (schemas/manifest.schema.yaml: $(tr '\n' ' ' < <(printf '%s\n' "${stages}")| sed 's/ $//')); stage not advanced" >&2; exit 2; }
  cur="$(get stage)"
  local pc np; pc="$(stage_pos "${cur}")"; np="$(stage_pos "${next}")"
  [[ -n "${pc}" ]] || { echo "manifest: current stage '${cur}' is not a stage; stage not advanced" >&2; exit 2; }
  [[ ${np} -gt ${pc} ]] || { echo "manifest: advance moves forward only (${cur} → ${next}); to go back, use: manifest.sh reopen MANIFEST ${next} REASON" >&2; exit 2; }
  if [[ "${cur}" == spec && "${next}" == execute && -z "$(get appetite)" ]]; then
    echo "manifest: spec → execute needs an appetite of 2 days or less (stages/spec.md): record the appetite (up to 2 days needs no approval, #125: manifest.sh set MANIFEST appetite '1 day'), or go to split; stage not advanced" >&2; exit 2
  fi
  [[ "${cur}" != spec ]] || threat_guard "closing spec"
  if [[ "${next}" == execute ]]; then threat_guard "entering execute (${cur} → execute)"; attempt_guard; fi
  local rc=0
  "${HERE}/artifact-check.sh" --require-type "$(dirname "${f}")" >&2 || rc=$?
  [[ ${rc} -eq 0 ]] || { echo "manifest: the work directory is not valid (scripts/artifact-check.sh); stage not advanced" >&2; exit "${rc}"; }
  # #71 (D1, D2): closing execute in a direct-push repo needs a gate-check.sh
  # PASS log as evidence: its first word names gate-<full sha>.log in this
  # manifest's folder, whose last line is `gate-check: PASS <that sha>`.
  # #123 (D1 a): so does closing execute in any repo whose entry has a `gate`
  # key, whatever its value (gate-check.sh then needs real targets to PASS),
  # such as the factory on the pull-request flow; a gate key it can't read is
  # a refusal (has_gate exit 2); a pull-request repo with no
  # `gate` (RMP) keeps free-text evidence (CI on the PR head).
  # I1 (review 2, Alexis): closing execute fails closed unless the repo's merge
  # mode reads as exactly direct-push or pull-request (factory.yaml missing or
  # unreadable, the repo not listed, or anything unexpected on its line).
  local mmode="" needlog=0 ng=0
  if [[ "$(get stage)" == execute ]]; then
    mmode="$(merge_mode "$(get repo)")"
    needs_gate_log "$(get repo)" || ng=$?
    case "${ng}" in
      0) needlog=1 ;;
      1) ;;
      *) echo "manifest: stage not advanced" >&2; exit 2 ;;
    esac
  fi
  if [[ ${needlog} -eq 1 ]]; then
    local lg="${ev%%[[:space:]]*}" lsha
    lg="${lg%:}"   # "gate-<sha>.log: text" is allowed
    [[ "${lg}" =~ ^gate-[0-9a-f]{40}\.log$ ]] \
      || { echo "manifest: closing execute in a direct-push repo, or one that lists gate targets (this one: ${mmode}), needs a gate-check.sh log as evidence (gate-<sha>.log; scripts/gate-check.sh, #71, #123); stage not advanced" >&2; exit 2; }
    lsha="${lg#gate-}"; lsha="${lsha%.log}"
    # F1 (Alexis, 2026-12-05, a): the log names the head of the manifest's
    # branch in the repo's local clone; a missing or unresolvable branch fails closed.
    local mrepo mbranch clone head why
    mrepo="$(get repo)"; mbranch="$(get branch)"
    clone="$("${HERE}/factory-config.sh" locate "${mrepo}#$(get id)" 2>/dev/null | sed -n 's/^clone=//p' | sed 's/\\\(.\)/\1/g')"
    # The log itself (I3, F2 and the PASS line): the check the pre-push hook
    # runs too (#72 D4, scripts/lib/gate-log.sh). Targets are read at that
    # commit in the local clone, for the manifest's repo.
    if [[ ! -f "$(dirname "${f}")/${lg}" ]]; then echo "manifest: ${lg} is not in $(dirname "${f}"); stage not advanced" >&2; exit 2; fi
    [[ -n "${clone}" && -d "${clone}" ]] || { echo "manifest: no local clone for ${mrepo} (scripts/factory-config.sh locate); stage not advanced" >&2; exit 2; }
    why="$(gate_log_check "$(dirname "${f}")/${lg}" "${lsha}" "${clone}" "${mrepo}")" \
      || { echo "manifest: ${why}; stage not advanced" >&2; exit 2; }
    [[ -n "${mbranch}" ]] || { echo "manifest: closing execute needs the manifest's branch (the log must name its head, #71); stage not advanced" >&2; exit 2; }
    head="$(git -C "${clone}" rev-parse --verify --quiet "${mbranch}^{commit}")" \
      || { echo "manifest: branch ${mbranch} does not resolve to a commit in ${clone}; stage not advanced" >&2; exit 2; }
    [[ "${head}" == "${lsha}" ]] || { echo "manifest: ${lg} is for ${lsha}, but ${mbranch} is at ${head}; run scripts/gate-check.sh on the head; stage not advanced" >&2; exit 2; }
  fi
  evidence_check "${ev}"
  begin_write
  ts="$(now)"
  EV="$(yaml_scalar "${ev}")" RE="" close_entry "${cur}" "${next}" "${ts}"
  set_key stage "${next}"
  [[ "${next}" != "done" ]] || set_key closed_as completed
  local row; row="$(append_log "${cur} → ${next}" "${text}")" || exit 2
  commit_write "advance"
  echo "${row}"
  if [[ "${next}" == "done" ]]; then mirror "done" completed; else mirror "${next}"; fi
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
  if [[ "${to}" == execute ]]; then threat_guard "entering execute (${cur} ⟲ execute)"; attempt_guard; fi
  begin_write
  ts="$(now)"
  EV="" RE="$(yaml_scalar "${reason}")" close_entry "${cur}" "${to}" "${ts}"
  set_key stage "${to}"
  local row; row="$(append_log "${cur} ⟲ ${to}" "${reason}")" || exit 2
  commit_write "reopen"
  echo "${row}"
  mirror "${to}"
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
  local row; row="$(append_log "${cur} → done (${as})" "${text}")" || exit 2
  commit_write "close-unfinished"
  echo "${row}"
  mirror "done" "${as}"
}

case "${op}" in
  set)      [[ $# -eq 2 ]] || usage
            schema_keys | grep -qxF -- "$1" || { echo "manifest: ${1} is not a manifest key (schemas/manifest.schema.yaml)" >&2; exit 2; }
            # Validated like advance (review attempt 2 N1, K1): a value that makes
            # the frontmatter invalid, or a validator that can't run, is refused
            # and the previous content restored.
            v="$(set_value "$2")" || exit $?
            begin_write; set_key "$1" "${v}"; commit_write "set" ;;
  log)      [[ $# -eq 2 ]] || usage; append_log "$1" "$2" ;;
  advance)  [[ $# -eq 3 ]] || usage; advance "$1" "$2" "$3" ;;
  reopen)   [[ $# -eq 2 ]] || usage; reopen "$1" "$2" ;;
  close-unfinished) [[ $# -eq 3 ]] || usage; close_unfinished "$1" "$2" "$3" ;;
  needs-gate-log) [[ $# -eq 0 ]] || usage
            r="$(get repo)"
            [[ -n "${r}" ]] || { echo "manifest: ${f} names no repo; can't tell whether it needs a gate log (#204)" >&2; exit 2; }
            needs_gate_log "${r}" ;;
  last-log) awk '/^## Log[[:space:]]*$/ {l=1; next} l && /^## / {l=0} l && /^\| [0-9][0-9][0-9][0-9]-/ {print}' "${f}" \
              | { if [[ $# -ge 1 && -n "$1" ]]; then grep -E -- "$1" || true; else cat; fi; } | tail -n 1 ;;
  *) usage ;;
esac
