#!/usr/bin/env bash
# The pin-bump check on a push to main, report-only (factory#263). pin-bump-check.sh
# passes on a pull request before another one with the same pin merges, and a
# merge by hand isn't checked again (#257 after #258, #259). So CI runs it once
# more on every push to main, with the push's old and new tips.
#
# It prints the check's output. Unless the check passed, it also prints a
# GitHub error annotation (::error title=pin-bump::) that says what was found,
# or that it could not check. The output goes to the job's summary
# (GITHUB_STEP_SUMMARY) when that is set. It always exits 0: the commit is
# already on main, and a red main stops every lane. The refusal is `factory
# preflight`'s, by commit.
#
# Usage: scripts/pin-bump-report.sh [--repo DIR] BASE HEAD
set -uo pipefail
here="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd -P)" || here="scripts"
rc=0
out="$("${here}/pin-bump-check.sh" "$@" 2>&1)" || rc=$?
case "${rc}" in
  0) title="pin-bump on main: ok" ;;
  1) title="pin-bump on main: two builds have the same pin; bump tooling.factory.version in a small pull request" ;;
  *) title="pin-bump on main: could not check (exit ${rc})" ;;
esac
printf '%s\n' "${out}"
if [[ ${rc} -ne 0 ]]; then
  first="${out%%$'\n'*}"; first="${first//%/%25}"; first="${first//$'\r'/%0D}"
  echo "::error title=pin-bump::${title}. ${first}"
fi
if [[ -n "${GITHUB_STEP_SUMMARY:-}" ]]; then
  # Indented: a code block, whatever a file name holds.
  { printf '### %s\n\n' "${title}"; printf '%s\n' "${out}" | sed 's/^/    /'; } >>"${GITHUB_STEP_SUMMARY}" \
    || echo "::error title=pin-bump::the job summary can't be written"
fi
exit 0
