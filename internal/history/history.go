// Package history says what was done with the learner's code and memories, and when. internal/work and internal/memories keep the versions.
package history

import (
	"time"

	"github.com/otal-labs/low-level-learning/internal/diff"
)

// How is why a version was kept.
type How string

// The reasons.
const (
	Wrote   How = "wrote"   // it was left alone for a while
	Ran     How = "ran"     //
	Checked How = "checked" //
	Reset   How = "reset"   // the learner started over
	Back    How = "back"    // an older one was brought back
	Was     How = "was"     // it was there before the first change
	Made    How = "made"
	Changed How = "changed"
	Deleted How = "deleted"
)

// Version is one of them.
type Version struct {
	ID  int64     `json:"id"`
	At  time.Time `json:"at"`
	How How       `json:"how"`
	// Passed is true for code that passed every check.
	Passed bool `json:"passed"`
	// Now is true for the one that is in use.
	Now bool `json:"now"`
	// Added and Removed are lines, compared with the version before.
	Added   int `json:"added"`
	Removed int `json:"removed"`
	// Name says in two words what happened to a memory. It is empty for code.
	Name string `json:"name"`
}

// Part is a text of a version: a file, or a field of a memory.
type Part struct {
	Name string
	Text string
}

// Kept is a version with its texts, always in the same order.
type Kept struct {
	Version
	Parts []Part
}

// Count fills in the lines of every version. They are in the order they were made, and first is what stood before all of them.
func Count(list []Kept, first []Part) {
	for i := range list {
		if i > 0 {
			first = list[i-1].Parts
		}
		for _, c := range Changes(first, list[i].Parts) {
			added, removed := diff.Count(c.Lines)
			list[i].Added += added
			list[i].Removed += removed
		}
	}
}

// Change is what happened to a part.
type Change struct {
	Name  string
	Lines []diff.Line
}

// Changes compares two versions part by part. One that only the older has comes last, with all its lines gone.
func Changes(before, after []Part) []Change {
	old := map[string]string{}
	for _, p := range before {
		old[p.Name] = p.Text
	}
	out := make([]Change, 0, len(after))
	for _, p := range after {
		out = append(out, Change{p.Name, diff.Lines(old[p.Name], p.Text)})
		delete(old, p.Name)
	}
	for _, p := range before {
		if text, gone := old[p.Name]; gone {
			out = append(out, Change{p.Name, diff.Lines(text, "")})
		}
	}

	return out
}
