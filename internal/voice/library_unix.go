//go:build !windows

package voice

import "github.com/ebitengine/purego"

func openLibrary(path string) (uintptr, error) {
	return purego.Dlopen(path, purego.RTLD_NOW|purego.RTLD_LOCAL) //nolint:wrapcheck // the caller says what failed
}
