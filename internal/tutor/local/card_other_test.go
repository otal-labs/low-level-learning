//go:build !darwin

package local

import (
	"errors"
	"strings"
	"testing"
)

func TestTheCardDecides(t *testing.T) {
	for _, c := range []struct {
		free, total int
		err         error
		says        string
	}{
		{0, 0, errors.New("no such file"), "needs an NVIDIA"}, {12000, 12288, nil, "this one has 12 GB"},
		{20000, 49140, nil, "19 of its 47 GB are free"}, {48000, 49140, nil, ""},
	} {
		err := enough(c.free, c.total, c.err)
		if c.says == "" && err != nil || c.says != "" && (err == nil || !strings.Contains(err.Error(), c.says)) {
			t.Errorf("%d of %d: %v", c.free, c.total, err)
		}
	}
}
