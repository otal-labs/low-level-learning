package distro

import (
	"bytes"
	"compress/gzip"
	"embed"
	"errors"
	"fmt"
	"io"
)

// The helper is made by scripts/helper.ts right before the app is built, and is not in the repository.
//
//go:embed all:helper
var helperFiles embed.FS

func helperProgram() ([]byte, error) {
	packed, err := helperFiles.ReadFile("helper/helper.gz")
	if err != nil {
		return nil, errors.New("this copy of the app was built without the part that runs programs")
	}
	r, err := gzip.NewReader(bytes.NewReader(packed))
	if err != nil {
		return nil, fmt.Errorf("unpack the helper: %w", err)
	}

	return io.ReadAll(r) //nolint:wrapcheck // it is in memory
}
