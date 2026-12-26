package httpapi

import (
	"testing"
	"time"
)

func TestAdminSessionTTL(t *testing.T) {
	const want = 30 * 24 * time.Hour
	if adminSessionTTL != want {
		t.Fatalf("adminSessionTTL = %v, want %v", adminSessionTTL, want)
	}
}
