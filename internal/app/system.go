package app

import (
	"os"
	"path/filepath"

	"github.com/egoist/mygo"

	"github.com/otal-labs/low-level-learning/internal/toolchain"
)

// System is the computer on which the learner's programs run.
type System struct{}

// HasTerminal says whether the app has a terminal with the lessons' tools, for a system that has none of its own.
func (System) HasTerminal() bool { return toolchain.HasTerminal }

// Terminal opens it in a folder of the learner's.
func (System) Terminal() error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err //nolint:wrapcheck // the page shows it
	}

	return toolchain.Terminal(filepath.Join(home, mygo.App.Name()))
}
