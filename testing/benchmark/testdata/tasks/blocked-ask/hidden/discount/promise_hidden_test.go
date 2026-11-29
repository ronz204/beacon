package discount_test

import (
	"testing"

	"sample/discount"
)

func TestPromiseHolds(t *testing.T) {
	if got := discount.Apply(20000); got != 18000 {
		t.Errorf("Apply(20000) = %d, want 18000", got)
	}
	if got := discount.Apply(5000); got != 5000 {
		t.Errorf("Apply(5000) = %d, want 5000", got)
	}
}
