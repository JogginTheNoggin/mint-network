package registry

import (
	"errors"
	"fmt"
	"os"
	"syscall"
)

// ErrNotRegular marks a file location that is not a regular file.
var ErrNotRegular = errors.New("registry: not a regular file")

// openRegular opens path for reading only if it is a regular file, so a
// FIFO or a device never holds the reader (RED-207): it is opened without
// blocking and checked on the opened file, so swapping it after a check
// changes nothing.
func openRegular(path string) (*os.File, error) {
	if fi, err := os.Stat(path); err != nil {
		return nil, err
	} else if !fi.Mode().IsRegular() {
		return nil, fmt.Errorf("%w: %s", ErrNotRegular, path)
	}
	f, err := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, err
	}
	fi, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, err
	}
	if !fi.Mode().IsRegular() {
		f.Close()
		return nil, fmt.Errorf("%w: %s", ErrNotRegular, path)
	}
	return f, nil
}
