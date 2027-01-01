// Package updates keeps the installed app current from the releases of its GitHub repository: a check at the start and every
// six hours, and a downloaded update that takes over when the app starts again.
package updates

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"net"
	"os"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	// every is how often a running app looks for a release. It may stay open for days.
	every = 6 * time.Hour
	// longest is when a check is given up, such as one whose download stands still.
	longest = 30 * time.Minute
)

// State is where the updater is.
type State string

// The states. Off is a development build. ByHand is a newer version that this copy cannot put in place itself, such as one that a
// package installed.
const (
	Checking    State = "checking"
	UpToDate    State = "up_to_date"
	Downloading State = "downloading"
	Ready       State = "ready"
	ByHand      State = "by_hand"
	Failed      State = "failed"
	Off         State = "off"
)

// Status is what the page shows.
type Status struct {
	State State `json:"state"`
	// Current is the running version, Version the one that is downloaded or ready.
	Current string `json:"current"`
	Version string `json:"version"`
	// Percent is how much of it has come while Downloading.
	Percent int `json:"percent"`
	// Reason says why a check failed.
	Reason string `json:"reason"`
	// Page is where to download a version ByHand.
	Page string `json:"page"`
}

// Candidate is a newer version.
type Candidate interface {
	Version() string
	// Page is where the learner gets it, when this copy cannot install it, and else empty.
	Page() string
	// Install downloads and verifies the update and puts it in place. The running app is the old one until it starts again.
	Install(ctx context.Context, progress func(downloaded, total int64)) error
}

// Backend is MyGo's updater, or a stand-in in tests.
type Backend interface {
	Enabled() bool
	Current() string
	// Check returns the newer version, or nil without one.
	Check(ctx context.Context) (Candidate, error)
}

// Manager checks for updates and knows how far it is.
type Manager struct {
	backend Backend
	changed func(Status)

	mu     sync.Mutex
	status Status
	busy   bool
}

// New checks nothing yet.
func New(backend Backend, changed func(Status)) *Manager {
	now := Status{State: Checking, Current: backend.Current()}
	if !backend.Enabled() {
		now.State = Off
	}

	return &Manager{backend: backend, changed: changed, status: now}
}

// Status is how far it is.
func (m *Manager) Status() Status {
	m.mu.Lock()
	defer m.mu.Unlock()

	return m.status
}

func (m *Manager) set(s Status) {
	s.Current = m.backend.Current()
	m.mu.Lock()
	m.status = s
	m.mu.Unlock()
	m.changed(s)
}

// Run checks now and then every six hours, until ctx ends.
func (m *Manager) Run(ctx context.Context) {
	tick := time.NewTicker(every)
	defer tick.Stop()
	for {
		m.Check(ctx)
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
		}
	}
}

// Check looks for a newer release and installs it. One runs at a time, and none after an update is ready, since the running
// version would find the same one again.
func (m *Manager) Check(ctx context.Context) {
	m.mu.Lock()
	if m.busy || m.status.State == Ready || m.status.State == Off {
		m.mu.Unlock()

		return
	}
	m.busy = true
	m.mu.Unlock()
	defer func() {
		m.mu.Lock()
		m.busy = false
		m.mu.Unlock()
	}()

	ctx, cancel := context.WithTimeout(ctx, longest)
	defer cancel()
	m.set(Status{State: Checking})
	up, err := m.backend.Check(ctx)
	switch {
	case err == nil && up == nil:
		m.set(Status{State: UpToDate})

		return
	case err != nil:
		m.set(failed(err))

		return
	}
	if page := up.Page(); page != "" {
		m.set(Status{State: ByHand, Version: up.Version(), Page: page})

		return
	}
	now := Status{State: Downloading, Version: up.Version()}
	m.set(now)
	err = up.Install(ctx, func(done, total int64) {
		if percent := int(done * 100 / max(total, 1)); percent != now.Percent {
			now.Percent = percent
			m.set(now)
		}
	})
	if err != nil {
		m.set(failed(err))

		return
	}
	m.set(Status{State: Ready, Version: now.Version})
}

func failed(err error) Status {
	return Status{State: Failed, Reason: reason(err)}
}

// reason says what went wrong in a sentence for the learner. It is made of fixed words, so nothing of a request can be in it.
func reason(err error) string {
	var broken net.Error
	var path *fs.PathError
	var link *os.LinkError
	switch {
	// Before the network: an error of the system is a net.Error too.
	case errors.Is(err, syscall.ENOSPC):
		return "The disk is full, so the update could not be installed. Make room, and try again."
	case errors.As(err, &path), errors.As(err, &link):
		return "The update could not be installed, because the app's folder cannot be written to."
	case errors.As(err, &broken), errors.Is(err, context.DeadlineExceeded):
		return "GitHub cannot be reached. Is this computer online?"
	case errors.Is(err, io.ErrUnexpectedEOF), strings.Contains(err.Error(), "want "), strings.Contains(err.Error(), "stalled"): // MyGo: "downloaded 5 bytes, want 9"
		return "The download broke off. The app tries again later."
	case strings.Contains(err.Error(), ": GET http"): // MyGo: "GET https://…: 503 Service Unavailable"
		return "GitHub has trouble right now. The app tries again later."
	case strings.Contains(err.Error(), "is not signed with the app's key"): // MyGo has no value for it. It is also what a changed file gives
		return "What was downloaded does not have the signature of this app, so it was not installed."
	}

	return "The update could not be installed. The app tries again later."
}
