package local

import (
	"context"
	"errors"
	"fmt"
	"runtime"

	"golang.org/x/sys/unix"
)

// card is the memory that the graphics can have, in MB. On Apple's own processors it is the computer's, of which the system leaves them about three
// quarters. The Macs with one of Intel's have no graphics for it.
func card(context.Context) (free, total int, err error) {
	if runtime.GOARCH != "arm64" {
		return 0, 0, errors.New("no processor of Apple's")
	}
	all, err := unix.SysctlUint64("hw.memsize")
	if err != nil {
		return 0, 0, fmt.Errorf("ask for the memory: %w", err)
	}
	unused, err := unix.SysctlUint32("kern.memorystatus_level") // in percent
	if err != nil {
		return 0, 0, fmt.Errorf("ask for the free memory: %w", err)
	}
	whole := int(all >> 20)
	total = whole / 4 * 3

	return min(whole/100*int(unused), total), total, nil
}

func enough(free, total int, err error) error {
	switch {
	case err != nil || total == 0:
		return errors.New("the local tutor needs a Mac with a processor of Apple's, and this is none. " + instead)
	case total < needMB:
		return fmt.Errorf("the local tutor needs %d GB of memory for itself, and this Mac can give it %d GB. One with 36 GB or more can run it. %s", needMB>>10, total>>10, instead)
	case free < needMB:
		return fmt.Errorf("the local tutor needs %d GB of free memory, and this Mac has %d GB free. Close other programs, and try again", needMB>>10, free>>10)
	}

	return nil
}
