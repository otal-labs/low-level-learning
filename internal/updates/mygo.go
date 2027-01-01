package updates

import (
	"context"

	"github.com/egoist/mygo"
)

// MyGo is the updater of the running app. It checks the signature with the public key in mygo.config.ts, and reads the releases of the
// repository that is named there.
type MyGo struct{}

// Enabled is false for development builds.
func (MyGo) Enabled() bool { return !mygo.IsDev() }

// Current is the running version.
func (MyGo) Current() string { return mygo.App.Version() }

// Check looks for a newer version. Where the app cannot write to its own folder, it is one to install by hand.
func (m MyGo) Check(ctx context.Context) (Candidate, error) {
	if !mygo.Updater.Enabled() {
		return newer(ctx, releases(), m.Current())
	}
	up, err := mygo.Updater.Check(ctx)
	if err != nil || up == nil {
		return nil, err //nolint:wrapcheck // reason reads it
	}

	return candidate{up}, nil
}

type candidate struct{ *mygo.Update }

func (c candidate) Version() string { return c.Update.Version }
func (c candidate) Page() string    { return "" }
