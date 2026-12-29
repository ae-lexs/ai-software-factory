#!/usr/bin/env bash
# Owner field: one session owns a work item at a time (factory#3).
# A session claims before it starts a stage and releases when the stage closes.
# A session that finds the item claimed by another stops and reports; it never
# takes the claim over. Only Alexis clears a stale claim (`release --by-alexis`).
#
# Usage:
#   scripts/claim.sh claim   MANIFEST [SESSION]   take the item (or confirm we hold it)
#   scripts/claim.sh release MANIFEST [SESSION]   give it back (only the owner can)
#   scripts/claim.sh release MANIFEST --by-alexis clear a stale claim (a person's act)
#   scripts/claim.sh status  MANIFEST             print owner and claimed_at
# SESSION defaults to $FACTORY_SESSION_ID, then $CLAUDE_CODE_SESSION_ID.
#
# One item per session: `claim` also refuses when this session already holds
# another item under any configured work root (scripts/factory-config.sh roots).
# The claim is atomic: a lock directory next to the manifest (mkdir) serialises
# two sessions claiming at the same moment.
#
# Exit 0: done. Exit 1: refused (held by another session, or this session holds
# another item, or another manifest under a work root can't be read, or a
# release by a non-owner). Exit 2: usage, no session id, MANIFEST can't be
# read, or MANIFEST is one `manifest.sh get` refuses (factory#168). Exit 3 (a
# refused pin) and 127 (no bin/factory; run make install): get's own, passed
# through from every subcommand that reads MANIFEST (factory#138); in claim's
# check over other manifests every non-zero read is the refusal above, exit 1.
set -euo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
M="${HERE}/manifest.sh"

[[ $# -ge 2 && $# -le 3 ]] || { echo "usage: claim.sh claim|release|status MANIFEST [SESSION|--by-alexis]" >&2; exit 2; }
op="$1"; f="$2"; arg="${3:-}"
[[ -r "${f}" ]] || { echo "claim: cannot read ${f}" >&2; exit 2; }
if [[ "${op}" == status ]]; then
  # Read before the echo, so a refused read exits with get's 2 (factory#168).
  o="$("${M}" get "${f}" owner)"; c="$("${M}" get "${f}" claimed_at)"
  echo "owner=${o} claimed_at=${c}"; exit 0
fi
by_alexis=0
if [[ "${arg}" == --by-alexis ]]; then by_alexis=1; sid="alexis"; else sid="${arg:-${FACTORY_SESSION_ID:-${CLAUDE_CODE_SESSION_ID:-}}}"; fi
[[ -n "${sid}" ]] || { echo "claim: no session id (pass it, or set FACTORY_SESSION_ID)" >&2; exit 2; }

lock="${f}.lock"
for _ in 1 2 3 4 5 6 7 8 9 10; do mkdir "${lock}" 2>/dev/null && break; sleep 0.2; done
[[ -d "${lock}" ]] || { echo "claim: ${f} is locked by another claim in progress; stop and report" >&2; exit 1; }
trap 'rmdir "${lock}" 2>/dev/null || true' EXIT

owner="$("${M}" get "${f}" owner)"; since="$("${M}" get "${f}" claimed_at)"; stage="$("${M}" get "${f}" stage)"
case "${op}" in
  claim)
    if [[ -n "${owner}" && "${owner}" != "${sid}" ]]; then
      echo "claim: REFUSED. ${f} is held by session ${owner} since ${since:-unknown}. Stop and report; don't take it over." >&2; exit 1
    fi
    if [[ -n "${owner}" ]]; then echo "claim: already held by this session (${sid}) since ${since}"; exit 0; fi
    # No local config (exit 2): no roots to search. Any other exit, a refused
    # config (3) or a missing binary (127) above all, refuses the claim: read as
    # "no roots" it would skip the one-item-held check (factory#134, #114 D8).
    cfg_rc=0; roots="$("${HERE}/factory-config.sh" roots 2>/dev/null)" || cfg_rc=$?
    if [[ ${cfg_rc} -ne 0 && ${cfg_rc} -ne 2 ]]; then
      "${HERE}/factory-config.sh" roots >/dev/null || true   # its own message, naming the line
      echo "claim: REFUSED. The local config can't be read (factory-config.sh exit ${cfg_rc}); fix it, then claim." >&2; exit 1
    fi
    if [[ ${cfg_rc} -eq 0 ]]; then
      while IFS= read -r root; do
        [[ -d "${root}" ]] || continue
        while IFS= read -r other; do
          [[ "$(cd "$(dirname "${other}")" && pwd -P)" == "$(cd "$(dirname "${f}")" && pwd -P)" ]] && continue
          # A manifest get can't read may be this session's: refused, never
          # read as unowned (factory#168).
          o="$("${M}" get "${other}" owner)" \
            || { echo "claim: REFUSED. ${other} can't be read, so whether this session holds it is unknown; fix it, then claim." >&2; exit 1; }
          if [[ "${o}" == "${sid}" ]]; then
            echo "claim: REFUSED. This session already holds ${other}. One work item per session: release it or use a fresh session." >&2; exit 1
          fi
        done < <(find "${root}" -mindepth 2 -maxdepth 2 -name manifest.md 2>/dev/null)
      done < <(printf '%s\n' "${roots}")
    fi
    ts="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
    "${M}" set "${f}" owner "${sid}"; "${M}" set "${f}" claimed_at "${ts}"
    "${M}" log "${f}" "${stage}" "Claimed by session \`${sid}\`." >/dev/null
    echo "claim: ${f} claimed by ${sid} at ${ts}" ;;
  release)
    if [[ -z "${owner}" ]]; then echo "claim: ${f} is not claimed"; exit 0; fi
    if [[ ${by_alexis} -eq 0 && "${owner}" != "${sid}" ]]; then
      echo "claim: REFUSED. ${f} is held by ${owner}, not ${sid}; only the owner releases (or Alexis, --by-alexis)." >&2; exit 1
    fi
    "${M}" set "${f}" owner null; "${M}" set "${f}" claimed_at null
    if [[ ${by_alexis} -eq 1 ]]; then note="Stale claim by \`${owner}\` (since ${since}) cleared by Alexis."; else note="Released by session \`${sid}\`."; fi
    "${M}" log "${f}" "${stage}" "${note}" >/dev/null
    echo "claim: ${f} released (${note})" ;;
  *) echo "usage: claim.sh claim|release|status MANIFEST [SESSION|--by-alexis]" >&2; exit 2 ;;
esac
