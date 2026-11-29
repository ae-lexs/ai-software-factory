#!/usr/bin/env bash
# Fresh-session precondition: a run must not happen in the session that ran
# the previous one. Compares the current session id with the `Ran in session`
# field of the previous run's stored prompt (templates/compiled-prompt.md).
# Came from a correction: phase 9 of the pilot ran in phase 8's session.
#
# Usage: scripts/session-check.sh PREVIOUS_PROMPT [CURRENT_SESSION_ID]
#   PREVIOUS_PROMPT     the stored prompt of the previous run, or `none` for
#                       the first run of a chain
#   CURRENT_SESSION_ID  defaults to $FACTORY_SESSION_ID, then
#                       $CLAUDE_CODE_SESSION_ID
#
# Exit 0: different session (or no previous run). Exit 1: same session, or the
# previous prompt records no session, so freshness can't be proven (fails
# closed). Exit 2: usage, or no current session id.
#
# Until the manifest owner field lands, the stored prompt's `Ran in session`
# field is the only place a session id is recorded.
set -euo pipefail

[[ $# -ge 1 && $# -le 2 ]] || { echo "usage: session-check.sh PREVIOUS_PROMPT|none [CURRENT_SESSION_ID]" >&2; exit 2; }
prev="$1"
cur="${2:-${FACTORY_SESSION_ID:-${CLAUDE_CODE_SESSION_ID:-}}}"
[[ -n "${cur}" ]] || { echo "session-check: no current session id (pass it, or set FACTORY_SESSION_ID)" >&2; exit 2; }

if [[ "${prev}" == "none" ]]; then
  echo "session-check: first run of the chain; current session ${cur}"
  exit 0
fi
[[ -r "${prev}" ]] || { echo "session-check: cannot read ${prev}" >&2; exit 2; }

# The field, as the template writes it: **Ran in session:** `<id>`
recorded="$(grep -m1 -o -E '\*\*Ran in session:\*\* *`[^`]+`' "${prev}" | sed -E 's/.*`([^`]+)`/\1/' || true)"
if [[ -z "${recorded}" || "${recorded}" == "<session id>" ]]; then
  echo "session-check: FAILED. ${prev} records no session (no 'Ran in session' field), so a fresh session can't be proven." >&2
  exit 1
fi
if [[ "${recorded}" == "${cur}" ]]; then
  echo "session-check: FAILED. This is session ${cur}, which ran the previous run (${prev}). Start a fresh session." >&2
  exit 1
fi
echo "session-check: fresh (previous ${recorded}, current ${cur})"
