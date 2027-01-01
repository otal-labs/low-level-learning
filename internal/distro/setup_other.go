//go:build !windows

package distro

import "context"

// Setup is for Windows. Everywhere else the programs run on the computer itself.
type Setup struct{ Machine *Machine }

// New returns one that is ready and has no Machine.
func New(string, string, string, func()) *Setup { return &Setup{} }

// Status is always Ready.
func (*Setup) Status() Status { return Status{State: Ready} }

// Begin does nothing here, and neither do the rest.
func (*Setup) Begin() {}

// Install does the next step.
func (*Setup) Install() {}

// Restart restarts the computer.
func (*Setup) Restart() error { return nil }

// Terminal opens a terminal in the Linux system.
func (*Setup) Terminal(context.Context) error { return nil }

// Close ends what goes on.
func (*Setup) Close() {}
