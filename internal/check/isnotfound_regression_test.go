package check_test

import (
	"errors"
	"fmt"
	"testing"

	"example.com/errequal/internal/check"
)

// TestIsNotFoundRegression covers the wrapped-error recognition contract:
// IsNotFound must match ErrNotFound directly, when wrapped once or
// multiple times, when wrapped with %w as the non-final arg, and must
// not match unrelated errors or nil. This guards against regressing back
// to a plain == comparison.
func TestIsNotFoundRegression(t *testing.T) {
	wrappedTwice := fmt.Errorf("outer: %w", fmt.Errorf("inner: %w", check.ErrNotFound))
	otherErr := errors.New("something else")

	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"direct", check.ErrNotFound, true},
		{"wrapped once", fmt.Errorf("load: %w", check.ErrNotFound), true},
		{"wrapped twice", wrappedTwice, true},
		{"unrelated error", otherErr, false},
		{"nil", nil, false},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := check.IsNotFound(c.err); got != c.want {
				t.Fatalf("IsNotFound(%v) = %v, want %v", c.err, got, c.want)
			}
		})
	}
}
