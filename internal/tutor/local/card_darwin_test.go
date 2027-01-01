package local

import (
	"runtime"
	"testing"
)

func TestTheMemoryIsKnown(t *testing.T) {
	free, total, err := card(t.Context())
	t.Logf("%d of %d MB, %v: %v", free, total, err, enough(free, total, err))
	if (err == nil) != (runtime.GOARCH == "arm64") || err == nil && (free < 100 || free > total) {
		t.Errorf("%d of %d MB, %v", free, total, err)
	}
}
