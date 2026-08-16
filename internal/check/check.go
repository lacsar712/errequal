package check

import "errors"

var ErrNotFound = errors.New("not found")

// IsNotFound reports whether err is ErrNotFound (including wrapped).
func IsNotFound(err error) bool {
	return err == ErrNotFound
}
