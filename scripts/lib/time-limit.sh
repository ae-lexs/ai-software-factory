# shellcheck shell=bash
# time_limit SECS CMD [ARG...]: runs CMD, and stops it and all it started after SECS
# (factory#146). macOS has no `timeout`. CMD gets a session of its own with no
# terminal, so a login shell can't wait for one or take it over.
# Returns CMD's exit code; 124 at the limit; 125 when it can't be run under a limit
# (no perl, or no new process); 127 when CMD can't be started.
time_limit() {
  command -v perl >/dev/null || return 125
  # shellcheck disable=SC2016  # perl's variables
  perl -e '
    use POSIX ();
    my $s = shift;
    my $pid = fork();
    exit 125 unless defined $pid;
    if (!$pid) { POSIX::setsid(); exec { $ARGV[0] } @ARGV; POSIX::_exit(127) }
    my $stop = sub { my $rc = shift; kill "KILL", -$pid, $pid; waitpid $pid, 0; exit $rc };
    $SIG{ALRM} = sub { $stop->(124) };
    $SIG{$_} = sub { $stop->(130) } for qw(INT TERM HUP);
    alarm $s;
    waitpid $pid, 0;
    my $st = $?;
    alarm 0;
    exit($st & 127 ? 128 + ($st & 127) : $st >> 8);
  ' "$@"
}
