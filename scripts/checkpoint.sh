#!/usr/bin/env bash
# Checkpoint: record a milestone inside a stage in the manifest's log, so a
# session that stops mid-stage can be resumed from it (factory#6).
# Only the session that holds the item may write one (scripts/claim.sh).
#
# Usage: scripts/checkpoint.sh MANIFEST "<what is done; what comes next>" [SESSION]
# The row reads "| <UTC> | <stage> (checkpoint) | <text> |". Write one at each
# milestone the stage contract names (for example, red committed, green
# pushed, CI read), and always before anything slow or risky.
#
# Exit 0: written. Exit 1: this session does not hold the item. Exit 2: usage,
# no session id, or MANIFEST is one
# `manifest.sh get` refuses (factory#168): its 2 (a manifest it can't read)
# and its 3 (a refused pin) and 127 (no bin/factory; run make install) pass
# through unchanged (factory#138).
set -euo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
M="${HERE}/manifest.sh"
[[ $# -ge 2 && $# -le 3 && -n "$2" ]] || { echo "usage: checkpoint.sh MANIFEST TEXT [SESSION]" >&2; exit 2; }
f="$1"; text="$2"; sid="${3:-${FACTORY_SESSION_ID:-${CLAUDE_CODE_SESSION_ID:-}}}"
[[ -n "${sid}" ]] || { echo "checkpoint: no session id" >&2; exit 2; }
owner="$("${M}" get "${f}" owner)"
[[ "${owner}" == "${sid}" ]] || { echo "checkpoint: REFUSED. ${f} is held by '${owner:-nobody}', not ${sid}; claim it first." >&2; exit 1; }
stage="$("${M}" get "${f}" stage)"   # read first: a refused read exits with get's code (factory#168)
"${M}" log "${f}" "${stage} (checkpoint)" "${text}"
