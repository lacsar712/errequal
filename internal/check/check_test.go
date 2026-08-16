package check_test

import (
	"fmt"
	"testing"

	"example.com/errequal/internal/check"
)

func TestWrappedNotFound(t *testing.T) {
	err := fmt.Errorf("load: %w", check.ErrNotFound)
	if !check.IsNotFound(err) {
		t.Fatalf("want true for wrapped: %v", err)
	}
}
