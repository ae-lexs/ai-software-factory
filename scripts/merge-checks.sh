#!/usr/bin/env bash
# Verify's check on a merge commit (#34, stages/verify.md): passes only once
# every check on the commit has finished green, except a check named with --late
# (execute's wait, #207), which may still be pending.
#
# Usage: scripts/merge-checks.sh OWNER/REPO SHA [--wait] [--accept-flaky NAME=OWNER/REPO#N]... [--late NAME]... [--require NAME]... [--required-only]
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
#     passed (capacity)  the latest attempt passed and every earlier failed
#                        attempt is a GitHub Actions job cancelled in the runner
#                        queue: its job (actions/jobs/<id>) has no runner
#                        (runner_name empty or null) and 0 steps (#200). Not a
#                        test result, so it passes, with a note naming the job
#                        ids on its line and the check in the summary. A cancel
#                        with a runner or a step, any other failure, or a run
#                        from another app keeps FAILED-THEN-PASSED. A job read
#                        that fails, or a job not in that shape, is exit 2
#     passed (superseded) the suite's latest attempt, and every earlier one that
#                        failed, was cancelled before it started, as above, and
#                        a newer run of the same check succeeded (#301): the same workflow (actions/runs?
#                        check_suite_id=<suite>, its workflow_id) and job name,
#                        a higher check run id, in a suite of its own, as a
#                        workflow that reacts to pull request events makes.
#                        "Succeeded" is success, not skipped or neutral. Its
#                        line names the job ids and the newer suite, and the
#                        summary names the check. While the only such newer run
#                        hasn't finished, it is pending, and neither --late nor
#                        --required-only lets it go: it has never passed. A workflow that can't
#                        be read, or not in that shape, is exit 2
#     FAILED             the latest attempt failed (any other conclusion;
#                        status failure or error), but for the case above: so a
#                        check cancelled and never run again still blocks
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
#   --late NAME (#207): a check named NAME whose latest attempt hasn't finished
#   reads "pending (late)" and doesn't hold the exit code; the summary names it
#   ("late: NAME"). Only pending changes: a late check that failed is FAILED,
#   one that failed then passed is FAILED-THEN-PASSED, and nothing passed or no
#   check runs is still pending. Execute's CI wait passes the names in
#   factory.yaml stages.execute.late_checks (test-macos: the macOS runner queue
#   stalls); verify passes none, so it waits for every check. NAME is non-empty
#   and not an option.
#   --require NAME (#104, scripts/merge-eligible.sh): a check run or a status
#   named NAME, the whole name in any suite, must be there; without one NAME is
#   pending ("required; it never ran here"). NAME is one line, non-empty and not
#   an option.
#   --required-only (#289, the agent merge's read): a check no --require names,
#   whose latest attempt hasn't finished, reads "pending (not required)" and
#   doesn't hold the exit code; the summary names it. Only pending changes: one
#   that failed still fails, and one whose earlier attempt failed stays plain
#   pending while its re-run waits, unless every such attempt was cancelled in
#   the runner queue (#200, read the same way). Needs at least one --require.
#   The two lists must be whole (#104): each answer in its shape, and as many
#   check runs as GitHub counts. Anything else is exit 2.
#   Who committed (#222): every commit of SHA that main doesn't have (compare/
#   main...SHA, all pages) must have the agent account's email as author and
#   committer (scripts/lib/agent-commits.sh). Any other is one more line,
#   "commit identity", FAILED, naming each commit; no option accepts it. A
#   commit on main has none to check. Read once, before the checks. A list that
#   can't be read, or isn't whole, or no agent identity in the local config, is
#   exit 2.
#   --wait polls with the gate's backoff (30 s, then 30 s longer each time, at
#   most 120 s between polls) for at most 10 minutes. It stops early on green
#   or on a failure, and at the cap it reports what is still pending.
#   Test seam: MERGE_CHECKS_POLL="<first> <step> <max> <cap>" seconds
#   (default "30 30 120 600").
#
# Prints one line per check (name, verdict, completed_at, latest
# status/conclusion), then a summary line. --accept-flaky NAME applies to every
# suite's NAME that is FAILED-THEN-PASSED; a same-named FAILED check in another
# suite stays FAILED. Exit 0: every check finished green (a check named with --late, or with --required-only one that isn't required, may be pending). Exit 1: a check failed,
# a failure followed by a pass is not accepted, or a commit isn't the agent account's. Exit 3: still pending. Exit 2:
# usage, a bad --accept-flaky, or a GitHub read failed.
#
# Every gh call has a limit (#218, scripts/lib/net.sh: 120 s, or
# FACTORY_NET_TIMEOUT); one that reaches it is a failed read, exit 2.
set -euo pipefail
# shellcheck source=scripts/lib/net.sh  # net: gh with a limit (#218)
. "${BASH_SOURCE%/*}/lib/net.sh" || exit 2

# shellcheck source=scripts/lib/agent-commits.sh  # followed with -x (make lint)
. "${BASH_SOURCE%/*}/lib/agent-commits.sh" || exit 2
usage() { sed -n '/^# Usage:/,/^# Prints one line/p' "$0" | sed '$d; s/^# \{0,1\}//' >&2; exit 2; }
[[ $# -ge 2 ]] || usage
repo="$1"; sha="$2"; shift 2
[[ "${repo}" =~ ^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$ ]] || { echo "merge-checks: not OWNER/REPO: ${repo}" >&2; exit 2; }
[[ "${sha}" =~ ^[0-9a-fA-F]{7,40}$ ]] || { echo "merge-checks: not a commit sha: ${sha}" >&2; exit 2; }
wait=0; acc_names=(); acc_refs=(); acc_urls=(); late_names=(); req_names=(); req_only=0
while [[ $# -gt 0 ]]; do
  case "$1" in
    --wait) wait=1; shift ;;
    --required-only) req_only=1; shift ;;
    --accept-flaky)
      [[ $# -ge 2 && "$2" == *=* ]] || { echo "merge-checks: --accept-flaky needs NAME=OWNER/REPO#N" >&2; exit 2; }
      ref="${2##*=}"
      [[ "${ref}" =~ ^([A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+)#([1-9][0-9]*)$ ]] || { echo "merge-checks: not OWNER/REPO#N: ${ref}" >&2; exit 2; }
      acc_names+=("${2%=*}"); acc_refs+=("${ref}"); shift 2 ;;
    --late)
      [[ $# -ge 2 && -n "$2" && "$2" != -* ]] || { echo "merge-checks: --late needs a check name" >&2; exit 2; }
      late_names+=("$2"); shift 2 ;;
    --require)
      [[ $# -ge 2 && -n "$2" && "$2" != -* && "$2" != *$'\n'* ]] || { echo "merge-checks: --require needs a check name" >&2; exit 2; }
      req_names+=("$2"); shift 2 ;;
    *) echo "merge-checks: unknown option: $1" >&2; usage ;;
  esac
done
[[ ${req_only} -eq 0 || ${#req_names[@]} -gt 0 ]] || { echo "merge-checks: --required-only needs a --require" >&2; exit 2; }

# The commits main doesn't have (#222), as agent_commits_bad's lines. The list
# must be whole: as many commits as GitHub counts, each with its sha, author
# and committer.
branch_commits() {
  local j
  j="$(net gh api --paginate "repos/${repo}/compare/main...${sha}?per_page=100")" || return 1
  jq -rs '
    def clean: gsub("[\u0000-\u001f]"; " ");
    if length > 0 and all(.[]; type == "object" and (.total_commits | type) == "number" and (.commits | type) == "array") then . else error("not a compare answer") end
    | .[0].total_commits as $n | [ .[].commits[] ] as $c
    | if ($c | length) == $n then $c[] else error("\($c | length) commits listed, \($n) counted") end
    | if (.sha | type) == "string" and (.commit.author | type) == "object" and (.commit.committer | type) == "object" then . else error("a commit with no sha, author or committer") end
    | [ .sha, (.commit.author.email // "" | clean), (.commit.committer.email // "" | clean), (.commit.message // "" | split("\n")[0] // "" | clean) ]
    | join("\u001f")' < <(printf '%s\n' "${j}")
}
agent="$(agent_email "${BASH_SOURCE%/*}/factory-config.sh")" || { echo "merge-checks: ${agent}" >&2; exit 2; }
commits="$(branch_commits)" || { echo "merge-checks: the commits of ${repo}@${sha} since main can't be read; who made them can't be checked" >&2; exit 2; }
n_commits="$(grep -c . < <(printf '%s\n' "${commits}") || true)"
bad_commits="$(agent_commits_bad "${agent}" < <(printf '%s\n' "${commits}") | paste -sd ';' - | sed 's/;/; /g')"

# Each cited reference must be an existing issue, checked once, before polling.
for i in ${acc_refs[@]+"${!acc_refs[@]}"}; do
  r="${acc_refs[$i]}"; issue_repo="${r%#*}"; n="${r##*#}"
  if ! j="$(net gh api "repos/${issue_repo}/issues/${n}" 2>&1)"; then
    echo "merge-checks: ${r} cannot be read (${j}); a flake must cite an existing issue" >&2; exit 2; fi
  if [[ "$(jq -r 'has("pull_request")' < <(printf '%s\n' "${j}"))" == true ]]; then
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
  runs="$(net gh api --paginate "repos/${repo}/commits/${sha}/check-runs?filter=all&per_page=100")" || return 2
  statuses="$(net gh api --paginate "repos/${repo}/commits/${sha}/statuses?per_page=100")" || return 2
  jq -nr --slurpfile r <(printf '%s\n' "${runs}") --slurpfile s <(printf '%s\n' "${statuses}") '
    def pass_run: .status == "completed" and (.conclusion | IN("success", "skipped", "neutral"));
    def fail_run: .status == "completed" and ((.conclusion | IN("success", "skipped", "neutral")) | not);
    # Whole lists only (#104): an answer in part is never "no more checks".
    ($r | if length > 0 and all(.[]; type == "object" and (.total_count | type) == "number" and (.check_runs | type) == "array"
          and all(.check_runs[]; type == "object" and (.name | type) == "string" and .name != "")) then . else error("not a check-runs answer") end
        | (map(.check_runs | length) | add) as $n | (map(.total_count) | max) as $t
        | if $n < $t then error("\($n) check runs listed, \($t) counted") else . end) as $r
    | ($s | if length > 0 and all(.[]; type == "array" and all(.[]; type == "object" and (.context | type) == "string" and .context != ""))
          then . else error("not a statuses answer") end) as $s
    | ([ $r[].check_runs[] | {name, key: ((.check_suite.id // "-" | tostring) + "/" + .name), suite: (.check_suite.id // "-" | tostring),
         id, pass: pass_run, fail: fail_run, latest: (.status + "/" + (.conclusion // "-")), done: (.completed_at // "-"),
         queue_cancel: (.conclusion == "cancelled" and (.app | type) == "object" and .app.slug == "github-actions"),
         ok: (.status == "completed" and .conclusion == "success"),
         actions: ((.app | type) == "object" and .app.slug == "github-actions" and (.id | type) == "number" and (.check_suite.id | type) == "number")} ]
     + [ $s[][] | {name: .context, key: ("status/" + .context), suite: "status", id,
         pass: (.state == "success"), fail: (.state | IN("failure", "error")), latest: ("status/" + .state), done: (.updated_at // "-"),
         queue_cancel: false, ok: false, actions: false} ])
    | (group_by(.name) | map({key: .[0].name, value: (map(.suite) | unique | length)}) | from_entries) as $suites
    | (group_by(.key) | map(sort_by(.id))) as $groups
    | $groups[] as $a | $a[-1] as $l | [ $a[:-1][] | select(.fail) ] as $f
    # Newer runs of a cancelled check in suites of their own (#301), those that
    # succeeded first, then those not finished: "<suite>:passed", "<suite>:pending".
    | (if $l.queue_cancel and $l.actions and all($f[]; .queue_cancel)
       then [ $groups[][-1] | select(.actions and .name == $l.name and .suite != $l.suite and .id > $l.id) ]
            | map(select(.ok) | .suite + ":passed") + map(select((.pass or .fail) | not) | .suite + ":pending")
       else [] end) as $newer
    | (if $l.fail then "FAILED"
       elif ($l.pass | not) then "pending"
       elif ($f | length) > 0 then "FAILED-THEN-PASSED"
       else "passed" end) as $v
    | [ $l.name,
        (if $suites[$l.name] > 1 then $l.name + " (suite " + $l.suite + ")" else $l.name end),
        $v, $l.latest, $l.done,
        # The jobs to read for capacity (#200): every earlier failure an Actions
        # cancel. A pending check that failed before in any other way: "failed".
        (if ($v == "FAILED-THEN-PASSED" or $v == "pending") and ($f | length) > 0
         then (if all($f[]; .queue_cancel) then ($f | map(.id | tostring) | join(",")) elif $v == "pending" then "failed" else "-" end)
         elif ($newer | length) > 0 then ($f + [$l] | map(.id | tostring) | join(","))
         else "-" end),
        # The suite, and the newer runs to compare its workflow with (#301).
        $l.suite, ($newer | join(",")) ]
    # An empty field is "-": read with IFS=tab collapses empty fields and
    # would shift the columns (#200 review 1 F1).
    | map(if . == null or . == "" then "-" else tostring end) | @tsv'
}

# never_started NAME IDS: 0 when each job in IDS (comma-separated) was cancelled
# with no runner and 0 steps, 1 when one had a runner or a step. A job that
# can't be read, or isn't a cancelled job with a runner_name (string or null)
# and a steps list, is 2 (K1).
never_started() {
  local id j rc=0
  for id in ${2//,/ }; do
    if ! j="$(net gh api "repos/${repo}/actions/jobs/${id}" 2>&1)"; then
      echo "merge-checks: reading job ${id} of $1 failed (${j})" >&2; return 2; fi
    jq -e --argjson id "${id}" 'type == "object" and .id == $id and .conclusion == "cancelled" and has("runner_name")
        and (.runner_name == null or (.runner_name | type) == "string") and (.steps | type) == "array"' < <(printf '%s\n' "${j}") >/dev/null 2>&1 \
      || { echo "merge-checks: job ${id} of $1 is not a cancelled job with runner_name and steps; can't tell capacity" >&2; return 2; }
    [[ "$(jq -r '(.runner_name // "") == "" and (.steps | length) == 0' < <(printf '%s\n' "${j}"))" == true ]] || rc=1
  done
  return "${rc}"
}

# workflow_of NAME SUITE: prints the id of the workflow whose run made SUITE
# (#301). An answer that isn't that suite's one run is 2 (K1).
workflow_of() {
  local j
  if ! j="$(net gh api "repos/${repo}/actions/runs?check_suite_id=$2" 2>&1)"; then
    echo "merge-checks: reading the workflow of $1, suite $2, failed (${j})" >&2; return 2; fi
  jq -er --argjson s "$2" 'if type == "object" and .total_count == 1 and (.workflow_runs | type) == "array" and (.workflow_runs | length) == 1
      and .workflow_runs[0].check_suite_id == $s and (.workflow_runs[0].workflow_id | type) == "number"
      then .workflow_runs[0].workflow_id else error("no") end' < <(printf '%s\n' "${j}") 2>/dev/null \
    || { echo "merge-checks: the workflow of $1, suite $2, isn't one run with its workflow_id; can't tell if a newer run is the same check" >&2; return 2; }
}

# superseded NAME SUITE NEWER: prints the first entry of NEWER (read_checks's
# "<suite>:passed,<suite>:pending") whose run is of SUITE's workflow, or nothing.
superseded() {
  local own other n
  own="$(workflow_of "$1" "$2")" || return 2
  for n in ${3//,/ }; do
    other="$(workflow_of "$1" "${n%%:*}")" || return 2
    [[ "${other}" != "${own}" ]] || { printf '%s\n' "${n}"; return 0; }
  done
}

# capacity: reads the job of each listed attempt (#200). A FAILED-THEN-PASSED
# check whose every listed job never started becomes passed, with a note; any
# other job leaves it as it was. Under --required-only a pending check's earlier
# attempts are read the same way (#289); without it they change nothing, so no
# job is read. A FAILED check with newer runs in other suites, whose failed
# attempts all never started, is passed when one of the same workflow succeeded,
# and pending when one hasn't finished (#301). Lines in: read_checks's; out:
# base, name, verdict, latest, done, "capacity", "superseded", "failed" (pending,
# after a failure that wasn't capacity), "unproven" (pending on a newer run in
# another suite: held whatever the options) or "-".
capacity() {
  local base name verdict latest fin ids suite newer cap rc hit
  while IFS=$'\t' read -r base name verdict latest fin ids suite newer; do
    [[ -n "${name}" ]] || continue
    cap="-"
    if [[ "${verdict}" == pending && ${req_only} -eq 1 && "${ids}" == failed ]]; then cap=failed
    elif [[ -n "${ids}" && "${ids}" != "-" && ( "${verdict}" != pending || ${req_only} -eq 1 ) ]]; then
      rc=0; never_started "${name}" "${ids}" || rc=$?
      [[ ${rc} -ne 2 ]] || return 2
      case "${verdict}:${rc}" in
        pending:1) cap=failed ;;
        FAILED-THEN-PASSED:0)
          cap=capacity; verdict=passed; latest="${latest}; capacity: job ${ids//,/, } cancelled in the runner queue (no runner, 0 steps)" ;;
        FAILED:0)
          hit="$(superseded "${name}" "${suite}" "${newer}")" || return 2
          case "${hit}" in
            *:passed) cap=superseded; verdict=passed
              latest="${latest}; superseded: job ${ids//,/, } cancelled before it started (no runner, 0 steps), a newer run passed (suite ${hit%%:*})" ;;
            *:pending) cap=unproven; verdict=pending
              latest="${latest}; job ${ids//,/, } cancelled before it started, a newer run hasn't finished (suite ${hit%%:*})" ;;
          esac ;;
      esac
    fi
    printf '%s\t%s\t%s\t%s\t%s\t%s\n' "${base}" "${name}" "${verdict}" "${latest}" "${fin}" "${cap}"
  done
}

evaluate() { # -> prints the lines and summary; returns 0, 1, 3 or 2
  local lines rc=0 base name verdict latest done cap caps="" supers="" i verdicts missing n_pass=0 n_pend=0 n_fail=0 n_acc=0 n_runs=0 out="" lates="" others="" l
  lines="$(read_checks)" || { echo "merge-checks: reading ${repo}@${sha} failed" >&2; return 2; }
  lines="$(capacity < <(printf '%s\n' "${lines}"))" || return 2
  # A cited name that has no check yet is pending on every read under --wait
  # (it may be created later) and an error on a single read. Whether a cited
  # check is acceptable is judged on the final read only: it must have a
  # failure followed by a pass in at least one suite, or still be pending.
  missing=""
  for i in ${acc_names[@]+"${!acc_names[@]}"}; do
    verdicts="$(awk -F'\t' -v n="${acc_names[$i]}" '$1==n {print $3}' < <(printf '%s\n' "${lines}"))"
    if [[ -z "${verdicts}" ]]; then
      [[ ${wait} -eq 1 ]] || { echo "merge-checks: --accept-flaky ${acc_names[$i]}: no such check on ${sha}" >&2; return 2; }
      missing="${missing}${acc_names[$i]}"$'\n'; continue
    fi
    [[ ${final} -eq 1 ]] || continue
    grep -qx FAILED-THEN-PASSED < <(printf '%s\n' "${verdicts}") && continue
    grep -qx pending < <(printf '%s\n' "${verdicts}") && continue
    echo "merge-checks: --accept-flaky ${acc_names[$i]}: it is $(sort -u < <(printf '%s\n' "${verdicts}") | paste -sd, -), not a failure followed by a pass; nothing to accept" >&2; return 2
  done
  while IFS=$'\t' read -r base name verdict latest done cap; do
    [[ -n "${name}" ]] || continue
    [[ "${cap}" == capacity ]] && caps="${caps:+${caps}, }${name}"
    [[ "${cap}" == superseded ]] && supers="${supers:+${supers}, }${name}"
    if [[ "${verdict}" == FAILED-THEN-PASSED ]]; then
      for i in ${acc_names[@]+"${!acc_names[@]}"}; do
        [[ "${acc_names[$i]}" == "${base}" ]] && { verdict="ACCEPTED"; latest="${latest} flaky, tracked in ${acc_urls[$i]}"; }
      done
    fi
    if [[ "${verdict}" == pending && "${cap}" != unproven ]]; then
      for l in ${late_names[@]+"${late_names[@]}"}; do
        [[ "${l}" == "${base}" ]] && { verdict="pending (late)"; break; }
      done
    fi
    if [[ "${verdict}" == pending && "${cap}" == failed ]]; then latest="${latest}; an earlier attempt failed"
    elif [[ "${verdict}" == pending && ${req_only} -eq 1 && "${cap}" != unproven ]]; then
      verdict="pending (not required)"
      for l in "${req_names[@]}"; do [[ "${l}" == "${base}" ]] && verdict=pending; done
    fi
    [[ "${latest}" == status/* ]] || n_runs=$((n_runs+1))   # a check run, not a commit status
    case "${verdict}" in
      passed|ACCEPTED) n_pass=$((n_pass+1)); [[ "${verdict}" == ACCEPTED ]] && n_acc=$((n_acc+1)) ;;
      pending) n_pend=$((n_pend+1)); out="${out:+${out}, }${name}" ;;
      "pending (late)") lates="${lates:+${lates}, }${name}" ;;
      "pending (not required)") others="${others:+${others}, }${name}" ;;
      *) n_fail=$((n_fail+1)) ;;
    esac
    printf '%s\t%s\t%s\t%s\n' "${name}" "${verdict}" "${done}" "${latest}"
  done < <(printf '%s\n' "${lines}")
  while IFS= read -r name; do
    [[ -n "${name}" ]] || continue
    n_pend=$((n_pend+1)); out="${out:+${out}, }${name}"
    printf '%s\t%s\t%s\t%s\n' "${name}" pending - "cited by --accept-flaky; no check yet"
  done < <(printf '%s\n' "${missing}")
  for name in ${req_names[@]+"${req_names[@]}"}; do
    # Not a pipe: grep -q would end it early, and pipefail read that as missing.
    grep -Fxq -- "${name}" < <(printf '%s\n' "$(cut -f1 < <(printf '%s\n' "${lines}"))") && continue
    n_pend=$((n_pend+1)); out="${out:+${out}, }${name}"
    printf '%s\t%s\t%s\t%s\n' "${name}" pending - "required; it never ran here"
  done
  if [[ -n "${bad_commits}" ]]; then
    n_fail=$((n_fail+1))
    printf '%s\t%s\t%s\t%s\n' "commit identity" FAILED - "not the agent account's (#222): ${bad_commits}"
  fi
  if [[ ${n_fail} -gt 0 ]]; then rc=1; elif [[ ${n_pend} -gt 0 || ${n_pass} -eq 0 || ${n_runs} -eq 0 ]]; then rc=3; fi
  printf 'merge-checks: %s@%s: %s passed (%s accepted), %s pending, %s failed' "${repo}" "${sha}" "${n_pass}" "${n_acc}" "${n_pend}" "${n_fail}"
  [[ -z "${out}" ]] || printf '; pending: %s' "${out}"
  [[ -z "${lates}" ]] || printf '; late: %s (not finished; the merge waits for it if main requires it)' "${lates}"
  [[ -z "${others}" ]] || printf '; not required: %s (not finished; it holds nothing)' "${others}"
  [[ -z "${caps}" ]] || printf '; capacity: %s (cancelled in the runner queue, re-run passed)' "${caps}"
  [[ -z "${supers}" ]] || printf '; superseded: %s (cancelled before it started, a newer run passed)' "${supers}"
  [[ ${n_commits} -eq 0 || -n "${bad_commits}" ]] || printf '; commits: %s, all by the agent account' "${n_commits}"
  [[ ${n_runs} -gt 0 ]] || printf '; no check runs yet'
  printf '\n'
  return ${rc}
}

read -r first step max cap < <(printf '%s\n' "${MERGE_CHECKS_POLL:-30 30 120 600}")
final=1; [[ ${wait} -eq 1 ]] && final=0
elapsed=0; delay="${first}"
while :; do
  rc=0; out="$(evaluate 2>&1)" || rc=$?
  if [[ ${wait} -eq 0 || ${rc} -ne 3 || $((elapsed + delay)) -gt ${cap} ]]; then
    if [[ ${final} -eq 0 && ${rc} -ne 2 ]]; then final=1; rc=0; out="$(evaluate 2>&1)" || rc=$?; fi
    printf '%s\n' "${out}"
    [[ ${rc} -ne 2 ]] || printf '%s\n' "${out}" >&2 # callers report stderr: the reason has to be there (#218)
    [[ ${wait} -eq 1 && ${rc} -eq 3 ]] && echo "merge-checks: still pending after ${elapsed} s (cap ${cap} s); stop, checkpoint the pending names, report"
    exit ${rc}
  fi
  sleep "${delay}"; elapsed=$((elapsed + delay))
  delay=$((delay + step)); [[ ${delay} -le ${max} ]] || delay="${max}"
done
