// Package procsweep finds and stops the processes a run-attempt child's Bash
// started in sessions of their own (factory#192).
package procsweep

import (
	"errors"
	"io"
	"syscall"
	"time"
)

var errTODO = errors.New("not implemented")

// Prefix is `factory shell-prefix`.
func Prefix(_ []string, _ func(string) string, _ io.Writer) int { return 2 }

// Record records the calling process's session in dir.
func Record(_ string) error { return errTODO }

// Sweep signals every process in a recorded session.
func Sweep(_ string, _ time.Time, _ syscall.Signal) (int, error) { return 0, errTODO }

func parseEtime(_ string) (time.Duration, error) { return 0, errTODO }
