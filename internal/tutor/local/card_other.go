//go:build !darwin

package local

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

const nvidiaSMI = "/usr/bin/nvidia-smi"

// card is the memory of the graphics card with the most free, in MB.
func card(ctx context.Context) (free, total int, err error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, nvidiaSMI, "--query-gpu=memory.free,memory.total", "--format=csv,noheader,nounits").Output()
	if err != nil {
		return 0, 0, err //nolint:wrapcheck // enough says it in words
	}
	for line := range strings.Lines(string(out)) {
		var f, t int
		if n, _ := fmt.Sscanf(line, "%d, %d", &f, &t); n == 2 && f >= free {
			free, total = f, t
		}
	}

	return free, total, nil
}

func enough(free, total int, err error) error {
	switch {
	case err != nil || total == 0:
		return errors.New("the local tutor needs an NVIDIA graphics card, and there is none here that answers. " + instead)
	case total < needMB:
		return fmt.Errorf("the local tutor needs %d GB on the graphics card, and this one has %d GB. %s", needMB>>10, total>>10, instead)
	case free < needMB:
		return fmt.Errorf("the local tutor needs %d GB free on the graphics card, and %d of its %d GB are free. Close what else uses it, such as a game or another model server, and try again", needMB>>10, free>>10, total>>10)
	}

	return nil
}
