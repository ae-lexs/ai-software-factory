#!/usr/bin/env bash
# Read and write a work item's manifest (templates/manifest.md).
#
# Usage:
#   scripts/manifest.sh get MANIFEST KEY              -> value ('' when null or absent)
#   scripts/manifest.sh set MANIFEST KEY VALUE        set a top-level frontmatter scalar
#   scripts/manifest.sh log MANIFEST STAGE TEXT       append a row to the ## Log table
#   scripts/manifest.sh last-log MANIFEST [PATTERN]   the last log row (matching PATTERN)
#   scripts/manifest.sh advance MANIFEST EVIDENCE NEXT TEXT
#       close the current stage through its gate: set its `left` and
#       `gate_evidence` together, append NEXT's entry, set `stage`, log TEXT
#
# Frontmatter is the block between the first two '---' lines. `get` drops a
# trailing '# comment' and surrounding quotes. `set` replaces the key's line,
# or inserts it before the closing '---'; the value is written as given (use
# `null` for none). `log` writes a row "| <now UTC> | STAGE | TEXT |" after the
# last row of the table under "## Log", and sets `updated` to the same time.
# Shared by sync-check, claim, checkpoint and resume.
set -euo pipefail

usage() { sed -n '/^# Usage:/,/^# Frontmatter/p' "$0" | sed '$d; s/^# \{0,1\}//' >&2; exit 2; }
[[ $# -ge 2 ]] || usage
op="$1"; f="$2"; shift 2
[[ -r "${f}" ]] || { echo "manifest: cannot read ${f}" >&2; exit 2; }
now() { date -u +%Y-%m-%dT%H:%M:%SZ; }

get() {
  awk -v k="$1" '
    NR==1 && $0!="---" { exit }
    NR>1 && $0=="---" { exit }
    NR>1 && index($0, k":")==1 {
      v=substr($0, length(k)+2); sub(/[ \t]+#.*$/, "", v); gsub(/^[ \t]+|[ \t]+$/, "", v)
      gsub(/^"|"$/, "", v); if (v=="null" || v=="~") v=""; print v; exit }
  ' "${f}"
}

set_key() { # key value
  local tmp; tmp="$(mktemp "${f}.XXXX")"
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
  local ts tmp; ts="$(now)"; tmp="$(mktemp "${f}.XXXX")"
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

advance() { # evidence next text
  local ev="$1" next="$2" text="$3" cur ts tmp
  [[ -n "${ev}" ]] || { echo "manifest: advance needs gate evidence (left is never set without it)" >&2; exit 2; }
  cur="$(get stage)"; ts="$(now)"; tmp="$(mktemp "${f}.XXXX")"
  awk -v cur="${cur}" -v next_="${next}" -v ts="${ts}" -v ev="${ev}" '
    { line[NR]=$0 }
    $0 == "  - name: "cur { start=NR }
    END {
      if (!start) exit 3
      for (i=start+1; i<=NR && line[i] ~ /^    /; i++) end=i
      if (!end) end=start
      for (i=1; i<=NR; i++) {
        if (i>start && i<=end && line[i] ~ /^    left: /) { if (line[i] !~ /^    left: null/) bad=1; line[i]="    left: "ts; sawleft=1 }
        if (i>start && i<=end && line[i] ~ /^    gate_evidence: /) { line[i]="    gate_evidence: "ev; sawev=1 }
        print line[i]
        if (i==end && !sawleft) print "    left: "ts
        if (i==end && !sawev) print "    gate_evidence: "ev
        if (i==end && next_!="done") { print "  - name: "next_; print "    entered: "ts; print "    left: null"; print "    gate_evidence: null" }
      }
      if (bad) exit 4
    }
  ' "${f}" >"${tmp}" || { rc=$?; rm -f "${tmp}"; [[ ${rc} -eq 4 ]] && echo "manifest: stage ${cur} is already closed" >&2 || echo "manifest: no entry for stage ${cur}" >&2; exit 2; }
  mv "${tmp}" "${f}"
  set_key stage "${next}"
  append_log "${cur} → ${next}" "${text}"
}

case "${op}" in
  get)      [[ $# -eq 1 ]] || usage; get "$1" ;;
  set)      [[ $# -eq 2 ]] || usage; set_key "$1" "$2" ;;
  log)      [[ $# -eq 2 ]] || usage; append_log "$1" "$2" ;;
  advance)  [[ $# -eq 3 ]] || usage; advance "$1" "$2" "$3" ;;
  last-log) awk '/^## Log[[:space:]]*$/ {l=1; next} l && /^## / {l=0} l && /^\| [0-9][0-9][0-9][0-9]-/ {print}' "${f}" \
              | { if [[ $# -ge 1 && -n "$1" ]]; then grep -E -- "$1" || true; else cat; fi; } | tail -n 1 ;;
  *) usage ;;
esac
