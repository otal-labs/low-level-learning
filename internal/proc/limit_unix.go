//go:build !windows

package proc

import (
	"os/exec"
	"strconv"
)

// Limited is what to put in front of a program so that it gets no more than so many KB of addresses.
func Limited(memoryKB int) []string {
	return []string{"/bin/sh", "-c", `ulimit -v "$0" 2>/dev/null; exec "$@"`, strconv.Itoa(memoryKB)}
}

// Begin starts a program of Command.
func Begin(cmd *exec.Cmd) error { return cmd.Start() } //nolint:wrapcheck // as cmd.Start

// Quiet is for Windows, where a program would open a console window.
func Quiet(*exec.Cmd) {}
