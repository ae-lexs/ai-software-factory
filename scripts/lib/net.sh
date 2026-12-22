#!/usr/bin/env bash
# Sourced. net COMMAND [ARG...]: one network command (gh, or git with a remote)
# with a limit, through `factory timeout` (#218; its --help is the contract).
# A call at its limit exits 124 with a line that names it. Every network call
# of a script that factory run or run-attempt uses goes through net: a test in
# internal/run refuses a bare one.
net_bin="$(cd -P "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd -P)/bin/factory" || return 2
net() {
  [[ -x "${net_bin}" ]] || { echo "net: REFUSED ${net_bin} isn't there, so the call would have no limit; run make install in its clone" >&2; return 2; }
  "${net_bin}" timeout "$@"
}
