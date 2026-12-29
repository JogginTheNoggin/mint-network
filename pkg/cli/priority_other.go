//go:build !unix

package cli

import "errors"

// lowerPriority is not offered here: the sandbox runs at normal priority.
func lowerPriority(int) error {
	return errors.New("not supported on this system")
}
