package procsweep

import "syscall"

// getsid is the session id of pid (0: the caller).
func getsid(pid int) (int, error) { return syscall.Getsid(pid) }
