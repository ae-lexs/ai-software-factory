package procsweep

import "syscall"

// getsid is the session id of pid (0: the caller). Linux's syscall package
// has no Getsid; getsid(2) is one call with no side effects.
func getsid(pid int) (int, error) {
	r, _, e := syscall.RawSyscall(syscall.SYS_GETSID, uintptr(pid), 0, 0)
	if e != 0 {
		return 0, e
	}
	return int(r), nil
}
