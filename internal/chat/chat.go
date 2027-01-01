// Package chat keeps the conversations with the tutor.
package chat

import (
	"time"

	"github.com/otal-labs/low-level-learning/curriculum"
	"github.com/otal-labs/low-level-learning/internal/settings"
)

// Role says who a message is from.
type Role string

// The roles.
const (
	Learner Role = "learner"
	Tutor   Role = "tutor"
)

// Message is one thing written or said.
type Message struct {
	ID   string `json:"id"`
	Role Role   `json:"role"`
	// Text is Markdown. Fenced blocks called quiz and memory are cards.
	Text string    `json:"text"`
	At   time.Time `json:"at"`
	// Spoken is true for what was said in a call.
	Spoken bool `json:"spoken"`
	// Error is why an answer ended early, empty when it did not.
	Error string `json:"error"`
	// Provider answered it, such as "Opus 5.6". For the learner's own it is who was asked, empty for those from before that was kept.
	Provider string `json:"provider"`
}

// Choice is who answers in a conversation. It is empty until something is asked there.
type Choice struct {
	Provider settings.ProviderID `json:"provider"`
	// Model is the model's ID, empty for a tutor that has only one.
	Model string `json:"model"`
	// Effort is how long it thinks, for a tutor that lets that be chosen.
	Effort settings.Effort `json:"effort"`
}

// Fitting is the choice without an effort that its tutor does not have, such as one that belongs to the tutor before.
func (c Choice) Fitting() Choice {
	if !c.Provider.Has(c.Effort) {
		c.Effort = settings.Usual
	}

	return c
}

// Thread is a conversation, about a lesson or about nothing in particular.
type Thread struct {
	ID       string              `json:"id"`
	Title    string              `json:"title"`
	LessonID string              `json:"lessonId"`
	Language curriculum.Language `json:"language"`
	Updated  time.Time           `json:"updated"`
	Messages []Message           `json:"messages"`
	Choice
}

// Summary is a thread in a list.
type Summary struct {
	ID       string              `json:"id"`
	Title    string              `json:"title"`
	LessonID string              `json:"lessonId"`
	Language curriculum.Language `json:"language"`
	Updated  time.Time           `json:"updated"`
	Count    int                 `json:"count"`
	// First is the learner's first message, as far as anybody reads it in a list.
	First string `json:"first"`
	Choice
}
