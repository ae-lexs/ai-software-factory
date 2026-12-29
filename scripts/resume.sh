#!/usr/bin/env bash
# Resume step, run at session start (factory#6): read the manifest, re-check the
# CLI connections the stage needs, and say where to continue from.
#
# Usage: scripts/resume.sh MANIFEST
# First, scripts/preflight.sh (factory#178): when it fails, resume prints only
# check.preflight=FAILED <its reason> and exits 1.
# Prints KEY=VALUE lines: stage, owner, claimed_at, entered (the current stage's
# entry time), last_checkpoint and last_log (rows), then one line per check:
# check.gh, check.remote, check.docker = ok|FAILED. Always: check.vault = ok|WARN
# (the work-item repo is ahead of its remote, has none, or is not a repo), and
# check.notes_hook = ok|WARN (the notes repo's artifact hook is not installed), and
# check.delete_guard = ok|WARN (the Claude Code deletion guard is not installed, #46).
# check.sandbox = ok|WARN (Claude Code's sandbox is off, loosened, or lacks a root, #51).
# check.config_dir = the Claude Code config folder in use, from preflight: (personal), or
# (CLAUDE_CONFIG_DIR) in the agent profile (#146). The checks above read that folder.
# MCP connections can't be checked from a shell; the entry command checks
# those itself (skills/factory-run/SKILL.md, step 2).
# Test seam: RESUME_SKIP_CHECKS=1 skips the connection checks.
#
# Exit 0: ready. Exit 1: a check failed (fix it before continuing). Exit 2: usage,
# MANIFEST can't be read, or MANIFEST is one
# `manifest.sh get` refuses (factory#168): its 2 (a manifest it can't read)
# and its 3 (a refused pin) and 127 (no bin/factory; run make install) pass
# through unchanged (factory#138).
set -euo pipefail
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)"
M="${HERE}/manifest.sh"
[[ $# -eq 1 ]] || { echo "usage: resume.sh MANIFEST" >&2; exit 2; }
f="$1"; [[ -r "${f}" ]] || { echo "resume: cannot read ${f}" >&2; exit 2; }
# Preflight first (factory#178): a setup that isn't ready (the account, the
# config, the clone, the binary, the deny file, a claim this session holds)
# refuses to start, with nothing else printed. Skipped with the other checks
# under the test seam RESUME_SKIP_CHECKS=1.
if [[ "${RESUME_SKIP_CHECKS:-0}" != 1 ]]; then
  pf=0; pfo="$("${HERE}/preflight.sh" 2>&1)" || pf=$?
  if [[ ${pf} -ne 0 ]]; then echo "check.preflight=FAILED $(head -1 < <(printf '%s\n' "${pfo}"))"; exit 1; fi
  sed -n 's/^preflight: config folder /check.config_dir=/p' < <(printf '%s\n' "${pfo}")
fi
stage="$("${M}" get "${f}" stage)"; repo="$("${M}" get "${f}" repo)"
# The current stage's entry: the last `- name: <stage>` entry's `entered`.
entered="$(awk -v s="${stage}" '$0 ~ "^  - name: "s"$" {want=1; next} want && /^    entered:/ {sub(/^    entered: */,""); sub(/[ \t]+#.*$/,""); e=$0; want=0} END {print e}' "${f}")"
# Read before the echos, so a refused read exits with get's code (factory#168).
owner="$("${M}" get "${f}" owner)"; claimed="$("${M}" get "${f}" claimed_at)"
echo "stage=${stage}"
echo "owner=${owner}"
echo "claimed_at=${claimed}"
echo "entered=${entered}"
cp="$("${M}" last-log "${f}" '\(checkpoint\)')"
# A checkpoint counts only if it belongs to the current stage visit.
if [[ -n "${cp}" && -n "${entered}" ]]; then
  cpt="$(awk -F'|' '{gsub(/ /,"",$2); print $2}' < <(printf '%s\n' "${cp}"))"
  [[ "${cpt}" > "${entered}" || "${cpt}" == "${entered}" ]] || cp=""
fi
echo "last_checkpoint=${cp:-none}"
echo "last_log=$("${M}" last-log "${f}")"

# Backup warning (phase 12): the repo holding the work items must not be ahead
# of its remote. Local refs only, no fetch; a warning never fails the resume.
d="$(dirname "${f}")"
if ! top="$(git -C "${d}" rev-parse --show-toplevel 2>/dev/null)"; then
  echo "check.vault=WARN not a git repo; the notes have no backup"
elif ! up="$(git -C "${top}" rev-parse --abbrev-ref --symbolic-full-name '@{u}' 2>/dev/null)"; then
  echo "check.vault=WARN no remote; the notes have no backup"
else
  ahead="$(git -C "${top}" rev-list --count "${up}..HEAD")"
  if [[ "${ahead}" -eq 0 ]]; then echo "check.vault=ok"; else echo "check.vault=WARN ahead of ${up} by ${ahead} commits; push the notes"; fi
fi

# The notes repo's artifact hook (standards/artifacts.md): a warning, never a failure.
"${HERE}/notes-hook.sh" status
"${HERE}/claude-hook.sh" status
"${HERE}/claude-sandbox.sh" status

[[ "${RESUME_SKIP_CHECKS:-0}" == 1 ]] && exit 0
bad=0
if gh auth status >/dev/null 2>&1; then echo "check.gh=ok"; else echo "check.gh=FAILED"; bad=1; fi
if [[ -n "${repo}" ]] && git ls-remote --exit-code "https://github.com/${repo}.git" HEAD >/dev/null 2>&1; then echo "check.remote=ok"; else echo "check.remote=FAILED"; bad=1; fi
if docker info >/dev/null 2>&1; then echo "check.docker=ok"; else echo "check.docker=FAILED"; bad=1; fi
exit ${bad}
