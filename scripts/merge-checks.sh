#!/usr/bin/env bash
# Verify's check on a merge commit (#34, stages/verify.md): passes only once
# every check on the commit has finished green.
#
# Usage: scripts/merge-checks.sh OWNER/REPO SHA [--wait] [--accept-flaky NAME=OWNER/REPO#N]...
#   Reads every check run on SHA, every attempt (check-runs?filter=all, all
#   pages), and every commit status (statuses, all pages), through `gh api`.
#   Whatever app or workflow made a check counts, not the branch protection list.
#   Per check (its check suite plus its name; a status: its context), by
#   attempt order (id):
#     passed             the latest attempt passed (check run: completed with
#                        success, skipped or neutral; status: success), and no
#                        earlier attempt failed
#     FAILED-THEN-PASSED an earlier attempt failed and the latest passed: blocks
#                        until accepted (a re-run can hide a flaky test)
#     FAILED             the latest attempt failed (any other conclusion;
#                        status failure or error)
#     pending            the latest attempt hasn't finished (status pending)
#   No check runs at all is pending, even when commit statuses pass (#44 N3);
#   a failed status still fails. The combined status with no statuses, and
#   app suites with no runs, are not read (they never finish).
#   --accept-flaky NAME=OWNER/REPO#N turns NAME's FAILED-THEN-PASSED into
#   ACCEPTED, citing the issue that tracks the flake. The reference must be an
#   existing issue (not a pull request). On the final read NAME must be
#   FAILED-THEN-PASSED in some suite, or still pending (exit 3); a NAME with no
#   check yet is pending under --wait and exit 2 on a single read; anything
#   else (passed, FAILED) is exit 2. The ACCEPTED line prints the issue link: verify
#   records it in the verify report.
#   --wait polls with the gate's backoff (30 s, then 30 s longer each time, at
#   most 120 s between polls) for at most 10 minutes. It stops early on green
#   or on a failure, and at the cap it reports what is still pending.
#   Test seam: MERGE_CHECKS_POLL="<first> <step> <max> <cap>" seconds
#   (default "30 30 120 600").
#
# Prints one line per check (name, verdict, completed_at, latest
# status/conclusion), then a summary line. --accept-flaky NAME applies to every
# suite's NAME that is FAILED-THEN-PASSED; a same-named FAILED check in another
# suite stays FAILED. Exit 0: every check finished green. Exit 1: a check failed, or
# a failure followed by a pass is not accepted. Exit 3: still pending. Exit 2:
# usage, a bad --accept-flaky, or a GitHub read failed.
set -euo pipefail

usage() { sed -n '/^# Usage:/,/^# Prints one line/p' "$0" | sed '$d; s/^# \{0,1\}//' >&2; exit 2; }
[[ $# -ge 2 ]] || usage
repo="$1"; sha="$2"; shift 2
[[ "${repo}" =~ ^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$ ]] || { echo "merge-checks: not OWNER/REPO: ${repo}" >&2; exit 2; }
[[ "${sha}" =~ ^[0-9a-fA-F]{7,40}$ ]] || { echo "merge-checks: not a commit sha: ${sha}" >&2; exit 2; }
wait=0; acc_names=(); acc_refs=(); acc_urls=()
while [[ $# -gt 0 ]]; do
  case "$1" in
    --wait) wait=1; shift ;;
    --accept-flaky)
      [[ $# -ge 2 && "$2" == *=* ]] || { echo "merge-checks: --accept-flaky needs NAME=OWNER/REPO#N" >&2; exit 2; }
      ref="${2##*=}"
      [[ "${ref}" =~ ^([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)#([1-9][0-9]*)$ ]] || { echo "merge-checks: not OWNER/REPO#N: ${ref}" >&2; exit 2; }
      acc_names+=("${2%=*}"); acc_refs+=("${ref}"); shift 2 ;;
    *) echo "merge-checks: unknown option: $1" >&2; usage ;;
  esac
done

# Each cited reference must be an existing issue, checked once, before polling.
for i in ${acc_refs[@]+"${!acc_refs[@]}"}; do
  r="${acc_refs[$i]}"; issue_repo="${r%#*}"; n="${r##*#}"
  if ! j="$(gh api "repos/${issue_repo}/issues/${n}" 2>&1)"; then
    echo "merge-checks: ${r} cannot be read (${j}); a flake must cite an existing issue" >&2; exit 2; fi
  if [[ "$(jq -r 'has("pull_request")' <<<"${j}")" == true ]]; then
    echo "merge-checks: ${r} is a pull request; a flake must cite the issue that tracks it" >&2; exit 2; fi
  acc_urls+=("https://github.com/${issue_repo}/issues/${n}")
done

# One read: every check run and status, as lines of
# "base name<TAB>display name<TAB>verdict<TAB>latest status/conclusion<TAB>completed_at".
# A check is its check suite plus its name (review F1): a re-run shares the
# suite, and two workflows with a same-named job stay apart. A status is its
# context. A name in more than one suite is shown as "name (suite <id>)".
read_checks() {
  local runs statuses
  runs="$(gh api --paginate "repos/${repo}/commits/${sha}/check-runs?filter=all&per_page=100")" || return 2
  statuses="$(gh api --paginate "repos/${repo}/commits/${sha}/statuses?per_page=100")" || return 2
  jq -nr --slurpfile r <(printf '%s\n' "${runs}") --slurpfile s <(printf '%s\n' "${statuses}") '
    def pass_run: .status == "completed" and (.conclusion | IN("success", "skipped", "neutral"));
    def fail_run: .status == "completed" and ((.conclusion | IN("success", "skipped", "neutral")) | not);
    ([ $r[].check_runs[]? | {name, key: ((.check_suite.id // "-" | tostring) + "/" + .name), suite: (.check_suite.id // "-" | tostring),
         id, pass: pass_run, fail: fail_run, latest: (.status + "/" + (.conclusion // "-")), done: (.completed_at // "-")} ]
     + [ $s[][]? | {name: .context, key: ("status/" + .context), suite: "status", id,
         pass: (.state == "success"), fail: (.state | IN("failure", "error")), latest: ("status/" + .state), done: (.updated_at // "-")} ])
    | (group_by(.name) | map({key: .[0].name, value: (map(.suite) | unique | length)}) | from_entries) as $suites
    | group_by(.key)[]
    | sort_by(.id) as $a | $a[-1] as $l
    | [ $l.name,
        (if $suites[$l.name] > 1 then $l.name + " (suite " + $l.suite + ")" else $l.name end),
        (if $l.fail then "FAILED"
         elif ($l.pass | not) then "pending"
         elif any($a[:-1][]; .fail) then "FAILED-THEN-PASSED"
         else "passed" end),
        $l.latest, $l.done ] | @tsv'
}

evaluate() { # -> prints the lines and summary; returns 0, 1, 3 or 2
  local lines rc=0 base name verdict latest done i verdicts missing n_pass=0 n_pend=0 n_fail=0 n_acc=0 n_runs=0 out=""
  lines="$(read_checks)" || { echo "merge-checks: reading ${repo}@${sha} failed" >&2; return 2; }
  # A cited name that has no check yet is pending on every read under --wait
  # (it may be created later) and an error on a single read. Whether a cited
  # check is acceptable is judged on the final read only: it must have a
  # failure followed by a pass in at least one suite, or still be pending.
  missing=""
  for i in ${acc_names[@]+"${!acc_names[@]}"}; do
    verdicts="$(awk -F'\t' -v n="${acc_names[$i]}" '$1==n {print $3}' <<<"${lines}")"
    if [[ -z "${verdicts}" ]]; then
      [[ ${wait} -eq 1 ]] || { echo "merge-checks: --accept-flaky ${acc_names[$i]}: no such check on ${sha}" >&2; return 2; }
      missing="${missing}${acc_names[$i]}"$'\n'; continue
    fi
    [[ ${final} -eq 1 ]] || continue
    grep -qx FAILED-THEN-PASSED <<<"${verdicts}" && continue
    grep -qx pending <<<"${verdicts}" && continue
    echo "merge-checks: --accept-flaky ${acc_names[$i]}: it is $(sort -u <<<"${verdicts}" | paste -sd, -), not a failure followed by a pass; nothing to accept" >&2; return 2
  done
  while IFS=$'\t' read -r base name verdict latest done; do
    [[ -n "${name}" ]] || continue
    if [[ "${verdict}" == FAILED-THEN-PASSED ]]; then
      for i in ${acc_names[@]+"${!acc_names[@]}"}; do
        [[ "${acc_names[$i]}" == "${base}" ]] && { verdict="ACCEPTED"; latest="${latest} flaky, tracked in ${acc_urls[$i]}"; }
      done
    fi
    [[ "${latest}" == status/* ]] || n_runs=$((n_runs+1))   # a check run, not a commit status
    case "${verdict}" in
      passed|ACCEPTED) n_pass=$((n_pass+1)); [[ "${verdict}" == ACCEPTED ]] && n_acc=$((n_acc+1)) ;;
      pending) n_pend=$((n_pend+1)); out="${out:+${out}, }${name}" ;;
      *) n_fail=$((n_fail+1)) ;;
    esac
    printf '%s\t%s\t%s\t%s\n' "${name}" "${verdict}" "${done}" "${latest}"
  done <<<"${lines}"
  while IFS= read -r name; do
    [[ -n "${name}" ]] || continue
    n_pend=$((n_pend+1)); out="${out:+${out}, }${name}"
    printf '%s\t%s\t%s\t%s\n' "${name}" pending - "cited by --accept-flaky; no check yet"
  done <<<"${missing}"
  if [[ ${n_fail} -gt 0 ]]; then rc=1; elif [[ ${n_pend} -gt 0 || ${n_pass} -eq 0 || ${n_runs} -eq 0 ]]; then rc=3; fi
  printf 'merge-checks: %s@%s: %s passed (%s accepted), %s pending, %s failed' "${repo}" "${sha}" "${n_pass}" "${n_acc}" "${n_pend}" "${n_fail}"
  [[ -z "${out}" ]] || printf '; pending: %s' "${out}"
  [[ ${n_runs} -gt 0 ]] || printf '; no check runs yet'
  printf '\n'
  return ${rc}
}

read -r first step max cap <<<"${MERGE_CHECKS_POLL:-30 30 120 600}"
final=1; [[ ${wait} -eq 1 ]] && final=0
elapsed=0; delay="${first}"
while :; do
  rc=0; out="$(evaluate 2>&1)" || rc=$?
  if [[ ${wait} -eq 0 || ${rc} -ne 3 || $((elapsed + delay)) -gt ${cap} ]]; then
    if [[ ${final} -eq 0 && ${rc} -ne 2 ]]; then final=1; rc=0; out="$(evaluate 2>&1)" || rc=$?; fi
    printf '%s\n' "${out}"
    [[ ${wait} -eq 1 && ${rc} -eq 3 ]] && echo "merge-checks: still pending after ${elapsed} s (cap ${cap} s); stop, checkpoint the pending names, report"
    exit ${rc}
  fi
  sleep "${delay}"; elapsed=$((elapsed + delay))
  delay=$((delay + step)); [[ ${delay} -le ${max} ]] || delay="${max}"
done
