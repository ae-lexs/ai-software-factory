# shellcheck shell=bash
# Who committed: the one rule scripts/gate-check.sh and scripts/merge-checks.sh
# share (#222). Every commit of a branch, of those main doesn't have, has the
# agent account's email as its author and its committer. Sourced, never run.
#
# This is not the pre-push hook's rule (#172): FACTORY_COMMIT_IDENTITIES lists
# everyone who may push from this machine, a person included, so the hook lets
# a person's commit on an agent's branch through.
#
#   agent_email CONFIG_SH   the agent account's email, from
#                           `CONFIG_SH agent-identity` (scripts/factory-config.sh,
#                           the Go reader). 1 when there is none, with the
#                           reason on stdout (the caller adds its own prefix).
#   agent_commits_bad EMAIL stdin: one commit a line, its sha, author email,
#                           committer email and subject, each after the first
#                           preceded by the unit separator (0x1f), so an empty
#                           email stays in its own column. Prints one line per
#                           commit that isn't EMAIL's, naming it. Emails are
#                           compared lower-cased; an empty one never matches.
#                           Its caller checks the list itself was read whole.

agent_email() {
  local out email
  if ! out="$("$1" agent-identity 2>&1)"; then
    echo "the agent account's identity can't be read from the local config: ${out%%$'\n'*}"; return 1
  fi
  email="$(sed -n 's/^email=//p' < <(printf '%s\n' "${out}"))"
  [[ "${email}" == *@* && "${email}" != *[[:space:]]* ]] \
    || { echo "the agent account's identity can't be read from the local config: no single email in the answer"; return 1; }
  printf '%s\n' "${email}"
}

agent_commits_bad() {
  local want sha ae ce subj a c
  want="$(tr '[:upper:]' '[:lower:]' < <(printf '%s\n' "$1"))"
  while IFS=$'\x1f' read -r sha ae ce subj; do
    [[ -n "${sha}" ]] || continue
    a="$(tr '[:upper:]' '[:lower:]' < <(printf '%s\n' "${ae}"))"; c="$(tr '[:upper:]' '[:lower:]' < <(printf '%s\n' "${ce}"))"
    [[ -n "${want}" && "${a}" == "${want}" && "${c}" == "${want}" ]] && continue
    printf "%s author %s committer %s '%s'\n" "${sha:0:7}" "${ae:-<none>}" "${ce:-<none>}" "${subj//[[:cntrl:]]/ }"
  done
}
