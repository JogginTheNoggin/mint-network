//go:build !unix

package p2p_test

func mkfifo(string) (bool, error) { return false, nil }
