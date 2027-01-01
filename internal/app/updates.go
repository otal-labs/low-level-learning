package app

import (
	"context"
	"errors"
	"sync"

	"github.com/egoist/mygo"

	"github.com/otal-labs/low-level-learning/internal/updates"
)

// UpdateChanged is sent when the updater went on.
var UpdateChanged = mygo.NewEvent[updates.Status]("updateChanged")

// Updates is the updater.
type Updates struct {
	manager *updates.Manager
	// doing says what a restart would break off, empty when nothing.
	doing  func() string
	ctx    context.Context //nolint:containedctx // ends with the app
	cancel context.CancelFunc
	checks sync.WaitGroup
}

// watch checks the releases now and every six hours.
func (u *Updates) watch() {
	u.checks.Go(func() { u.manager.Run(u.ctx) })
}

// Status is how far the updater is.
func (u *Updates) Status() updates.Status { return u.manager.Status() }

// Check looks for an update now. It returns at once, and UpdateChanged tells the rest.
func (u *Updates) Check() { u.checks.Go(func() { u.manager.Check(u.ctx) }) }

// Restart starts the app again as the version that is ready, unless that would break something off.
func (u *Updates) Restart() error {
	if u.manager.Status().State != updates.Ready {
		return errors.New("no update is ready")
	}
	if doing := u.doing(); doing != "" {
		return errors.New(doing)
	}
	mygo.App.Relaunch()

	return nil
}

// close waits for a check to end, since one that is putting the new version in place must not be cut off.
func (u *Updates) close() {
	u.cancel()
	u.checks.Wait()
}

// doing is what would be lost if the app started again now.
func (a *App) doing() string {
	a.Tutor.mu.Lock()
	answering := len(a.Tutor.busy) > 0
	a.Tutor.mu.Unlock()
	a.Downloads.mu.Lock()
	loading := false
	for _, j := range a.Downloads.jobs {
		loading = loading || j.busy
	}
	a.Downloads.mu.Unlock()
	switch {
	case a.Voice.current() != nil:
		return "You are in a call. End it, then restart."
	case answering:
		return "The tutor is answering. Restart when the answer is complete."
	case a.Runner.running.Load() > 0:
		return "Your program is running. Stop it, then restart."
	case loading:
		return "A download is running. Restart when it is complete."
	}

	return ""
}
