//go:build unix

package p2p_test

import "syscall"

// mkfifo makes a FIFO at path; ok is false where there are none.
func mkfifo(path string) (ok bool, err error) { return true, syscall.Mkfifo(path, 0o600) }
