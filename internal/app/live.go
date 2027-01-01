package app

import (
	"context"

	"github.com/otal-labs/low-level-learning/curriculum"
	"github.com/otal-labs/low-level-learning/internal/distro"
	"github.com/otal-labs/low-level-learning/internal/live"
	"github.com/otal-labs/low-level-learning/internal/toolchain"
	"github.com/otal-labs/low-level-learning/internal/tools"
)

// Live says something about code while it is being written. Every call fails without the download, and the page then does without it.
type Live struct{ help helper }

// helper is live.Help, or the distro.Machine that has one.
type helper interface {
	Mistakes(ctx context.Context, c live.Code) ([]toolchain.Diagnostic, error)
	About(ctx context.Context, c live.Code, at live.Place) (live.About, error)
	Takes(ctx context.Context, c live.Code, at live.Place) (ways []live.Signature, way, parameter int, err error)
	Names(ctx context.Context, c live.Code, at live.Place) ([]live.Name, error)
	Close()
}

// newLive starts nothing: clangd starts with the first question.
func newLive(files *tools.Store, log string, away *distro.Machine) *Live {
	if away != nil {
		return &Live{help: away}
	}

	return &Live{help: &live.Help{Log: log, Exe: func(ctx context.Context) (string, error) {
		paths, err := files.Paths(ctx, tools.Live)

		return paths["clangd"], err
	}}}
}

// Draft is the code as it is in the editor now.
type Draft struct {
	// Name tells one set of files apart from another, and Edit grows with every change.
	Name     string              `json:"name"`
	Edit     int                 `json:"edit"`
	Language curriculum.Language `json:"language"`
	Files    map[string]string   `json:"files"`
	Build    string              `json:"build"`
}

// Place is a place in a file, counted from 1 as the editor does.
type Place struct {
	File   string `json:"file"`
	Line   int    `json:"line"`
	Column int    `json:"column"`
}

// Mistakes returns what Run would say about the code. It waits until the answer is about this draft.
func (l *Live) Mistakes(ctx context.Context, d Draft) ([]toolchain.Diagnostic, error) {
	return l.help.Mistakes(ctx, live.Code(d))
}

// About is what a name is. Code is empty when there is none at the place.
type About struct {
	Code string `json:"code"`
	// From is the header it comes from, and Says a sentence about it.
	From string `json:"from"`
	Says string `json:"says"`
}

// About returns what the name at a place is.
func (l *Live) About(ctx context.Context, d Draft, at Place) (About, error) {
	a, err := l.help.About(ctx, live.Code(d), live.Place(at))

	return About(a), err
}

// Taking is what a function takes whose call is being written at a place.
type Taking struct {
	// Ways are the ways to call it, and Way and Parameter say where the cursor is.
	Ways      []Way `json:"ways"`
	Way       int   `json:"way"`
	Parameter int   `json:"parameter"`
}

// Way is one way to call a function.
type Way struct {
	Label string `json:"label"`
	// Parameters are where in the label each begins and ends.
	Parameters [][2]int `json:"parameters"`
}

// Takes returns what the function takes whose call is being written at a place.
func (l *Live) Takes(ctx context.Context, d Draft, at Place) (Taking, error) {
	ways, way, parameter, err := l.help.Takes(ctx, live.Code(d), live.Place(at))
	t := Taking{Way: way, Parameter: parameter}
	for _, w := range ways {
		t.Ways = append(t.Ways, Way(w))
	}

	return t, err
}

// Name is something that exists where the learner writes.
type Name struct {
	Text string `json:"text"`
	// Kind is the number that the language server protocol has for it, and Is its type or what it gives.
	Kind int    `json:"kind"`
	Is   string `json:"is"`
}

// Names returns the names that could stand at a place.
func (l *Live) Names(ctx context.Context, d Draft, at Place) ([]Name, error) {
	found, err := l.help.Names(ctx, live.Code(d), live.Place(at))
	names := make([]Name, 0, len(found))
	for _, n := range found {
		names = append(names, Name(n))
	}

	return names, err
}
