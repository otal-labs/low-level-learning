// Package tutor is what the model is told to be, and the interface of the models that can be it.
package tutor

import (
	"cmp"
	"context"
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/otal-labs/low-level-learning/internal/chat"
	"github.com/otal-labs/low-level-learning/internal/settings"
)

// Provider is a model that can be the tutor.
type Provider interface {
	// Answer calls show with the whole reply so far each time it changed, and returns when it is complete. A reply that was
	// broken off can begin anew with other words. Its errors are sentences for the learner, except the context's own.
	Answer(ctx context.Context, r Request, show func(answer string)) error
}

// Request is one question with everything that belongs to it.
type Request struct {
	// Thread is the conversation's ID, for a provider that keeps something ready for each.
	Thread string
	// Instructions come from Instructions and stay the same as long as they can, which lets a model reuse its reading of them.
	Instructions string
	// Messages are the conversation. The last is the learner's question.
	Messages []chat.Message
	// Now comes from Now and belongs to the last message only.
	Now string
	// Call is true during a call, when a quick answer matters most.
	Call bool
	// Model is the one to answer, for a provider that has several.
	Model string
	// Effort is how long it thinks, for a provider that lets that be chosen.
	Effort settings.Effort
	// By is what its answers are kept under in Messages, which tells them from those of another tutor.
	By string
}

// Thinks is the effort to ask for. In a call it is always the lowest, which halves the wait for the first word.
func (r Request) Thinks() string {
	if r.Call {
		return string(settings.Low)
	}

	return string(cmp.Or(r.Effort, settings.Medium))
}

// Question is the last message with what belongs to it.
func (r Request) Question() string {
	question := r.Messages[len(r.Messages)-1].Text
	if r.Now == "" {
		return question
	}

	return r.Now + "\n\n<question>\n" + question + "\n</question>"
}

// Note is the role of what the app says to the model between the messages of a conversation that is handed over.
const Note chat.Role = "note"

// noteRoom is what a message may cost beside its text: a note before it, or behind it.
const noteRoom = 100

// Earlier is the conversation before the question, as it is handed to a model that does not know it, in about room characters.
func (r Request) Earlier(room int) []chat.Message {
	return Handover(r.Messages[:len(r.Messages)-1], room)
}

// Handover is messages for a model that does not know them: all of them when they fit in room characters. Otherwise what was said last on
// both sides and the first question come first, and then as many others as fit, the newest first. A message is there as a whole or not at all,
// and a note says where some are missing, and which answers were broken off. Answers that never came are left out.
func Handover(messages []chat.Message, room int) []chat.Message {
	said, size := make([]chat.Message, 0, len(messages)), 0
	for _, m := range messages {
		if m.Text != "" {
			said, size = append(said, m), size+len(m.Text)
		}
	}
	kept := make([]bool, len(said))
	keep := func(i int) {
		if i < 0 || kept[i] {
			return
		}
		if cost := len(said[i].Text) + noteRoom; cost <= room {
			kept[i], room = true, room-cost
		}
	}
	if size > room {
		first, last := -1, map[chat.Role]int{chat.Learner: -1, chat.Tutor: -1}
		for i, m := range said {
			if last[m.Role] = i; first < 0 && m.Role == chat.Learner {
				first = i
			}
		}
		keep(last[chat.Learner])
		keep(last[chat.Tutor])
		keep(first)
		for i := len(said) - 1; i >= 0; i-- {
			keep(i)
		}
	} else {
		for i := range kept {
			kept[i] = true
		}
	}
	var out []chat.Message
	note := func(text string) { out = append(out, chat.Message{Role: Note, Text: "[" + text + "]"}) }
	missing := 0
	gap := func() {
		if missing > 0 {
			note(fmt.Sprintf("Messages left out here, since the conversation is long: %d", missing))
		}
		missing = 0
	}
	for i, m := range said {
		if !kept[i] {
			missing++

			continue
		}
		gap()
		if out = append(out, m); m.Role == chat.Tutor && m.Error != "" {
			note("That answer was broken off there")
		}
	}
	gap()

	return out
}

// State is whether a provider can answer.
type State string

// The states.
const (
	Off      State = "off"
	Starting State = "starting"
	Ready    State = "ready"
	Failed   State = "failed"
)

// Status is a provider's state with what is wrong or what it is doing, in words the learner can act on.
type Status struct {
	State  State
	Detail string
}

// Sentence makes an error something to read.
func Sentence(err error) string {
	s := err.Error()
	first, size := utf8.DecodeRuneInString(s)
	s = string(unicode.ToUpper(first)) + s[size:]
	if !strings.HasSuffix(s, ".") && !strings.HasSuffix(s, "?") {
		s += "."
	}

	return s
}
