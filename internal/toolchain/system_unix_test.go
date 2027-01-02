//go:build !windows

package toolchain

// shown is what a program printed: here the terminal passes it on as it is.
func shown(printed string) string { return printed }
