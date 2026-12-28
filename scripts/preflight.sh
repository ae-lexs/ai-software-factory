#!/usr/bin/env bash
# Preflight (factory#178, R2 of #176): `factory preflight`, is this session's
# setup ready for a run (contract: preflight.sh --help). scripts/resume.sh and
# /factory-run refuse to start when it fails.
#
# The wrapper resolves its real path, following symlinks, and runs
# <clone>/bin/factory with FACTORY_CLONE set (ADR-001 D2). Like the hooks'
# wrappers (ADR-001 D2, hooks clause), it runs the binary instead of exec'ing
# it and checks the exit, because the binary it would ask can itself be the
# problem (Alexis, 2026-12-11: pulling new main without rebuilding locked every
# session out). It keeps ready (0), not ready (3) and preflight's own usage (2,
# with a "preflight: " line) and turns anything else into not ready (3) with
# "run make install in <clone>": a missing binary (127), a binary built before
# the preflight subcommand (it prints factory's usage and exits 2, without
# reading the pin), a crash. A binary whose pin differs from the clone's is
# preflight's own check 4, which says the same. This departs from D2's
# exec-and-check-nothing wrapper as ADR-001 v1.5's preflight clause records.
# Exit 0: ready. Exit 3: not ready. Exit 2: usage.
set -u
s="${BASH_SOURCE[0]}"
while [[ -L "${s}" ]]; do t="$(readlink "${s}")"; [[ "${t}" == /* ]] || t="$(dirname "${s}")/${t}"; s="${t}"; done
clone="$(cd "$(dirname "${s}")/.." && pwd -P)" || { echo "preflight: not ready: can't find the factory clone from ${BASH_SOURCE[0]}" >&2; exit 3; }
# Stderr is one line in every case but ready (review attempt 1 F1): the
# binary's own "preflight: " line when it answered, else only the wrapper's
# line; whatever else the binary (or env) printed is dropped, so a caller that
# keeps the first line, as resume.sh does, gets the reason.
{ err="$(env FACTORY_CLONE="${clone}" "${clone}/bin/factory" preflight "$@" 2>&1 1>&3 3>&-)"; rc=$?; } 3>&1
line="$(grep -m1 '^preflight: ' < <(printf '%s\n' "${err}"))"
case "${rc}" in
  0) exit 0 ;;
  3) if [[ "${line}" == "preflight: not ready: "* ]]; then printf '%s\n' "${line}" >&2; exit 3; fi ;;
  2) if [[ "${line}" == "preflight: usage"* ]]; then printf '%s\n' "${line}" >&2; exit 2; fi
     echo "preflight: not ready: bin/factory has no preflight subcommand (built before it); run make install in ${clone}" >&2; exit 3 ;;
  127) echo "preflight: not ready: no factory binary at ${clone}/bin/factory; run make install in ${clone}" >&2; exit 3 ;;
esac
echo "preflight: not ready: the factory binary failed (exit ${rc}); run make install in ${clone}" >&2
exit 3
