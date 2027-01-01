package app

import (
	"context"

	"github.com/egoist/mygo"

	"github.com/otal-labs/low-level-learning/internal/distro"
	"github.com/otal-labs/low-level-learning/internal/toolchain"
	"github.com/otal-labs/low-level-learning/internal/tutor"
)

// SystemChanged is sent when setting up what runs the programs went on. Fetch the status again.
var SystemChanged = mygo.NewEvent[struct{}]("systemChanged")

// System is what the learner's programs run in: this computer itself, and on Windows a small Linux of the app's own.
type System struct{ setup *distro.Setup }

func newSystem(folder, logs string) *System {
	s := &System{distro.New(mygo.App.Name(), folder, logs, func() {
		_ = SystemChanged.Broadcast(struct{}{})
		_ = DownloadsChanged.Broadcast(struct{}{}) // the live help is a download in there
	})}
	if s.setup.Machine != nil {
		toolchain.Elsewhere = s.setup.Machine.Build
	}

	return s
}

// Status is whether programs can run, and what is missing when they cannot.
func (s *System) Status() distro.Status {
	now := s.setup.Status()
	if now.Error != "" {
		now.Error = tutor.Sentence(errorText(now.Error))
	}

	return now
}

type errorText string

func (e errorText) Error() string { return string(e) }

// Install gets what is missing. It returns at once, and SystemChanged tells the rest.
func (s *System) Install() { s.setup.Install() }

// Restart restarts the computer, after which the app goes on.
func (s *System) Restart() error { return s.setup.Restart() }

// Terminal opens a terminal for the lessons that need one.
func (s *System) Terminal(ctx context.Context) error { return s.setup.Terminal(ctx) }
