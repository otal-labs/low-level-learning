package app

import (
	"database/sql"
	"slices"
	"time"

	"github.com/otal-labs/low-level-learning/curriculum"
	"github.com/otal-labs/low-level-learning/internal/again"
	"github.com/otal-labs/low-level-learning/internal/render"
	"github.com/otal-labs/low-level-learning/internal/store"
)

// Again is the questions of finished lessons that come back after some days.
type Again struct{ db *store.Store }

// AgainQuestion is one of them, ready to show.
type AgainQuestion struct {
	LessonID string              `json:"lessonId"`
	Title    string              `json:"title"`
	Language curriculum.Language `json:"language"`
	Key      string              `json:"key"`
	// Text is the question as it was written, for the tutor. Card has it ready to show.
	Text string          `json:"text"`
	Card render.QuizCard `json:"card"`
}

// Due returns the questions for now, at most ten for one day.
func (a *Again) Due() ([]AgainQuestion, error) {
	stages, err := curriculum.Stages()
	if err != nil {
		return nil, err
	}
	due, err := again.Due(a.db, stages, time.Now())
	out := make([]AgainQuestion, 0, len(due))
	for _, q := range due {
		n := len(q.Options)
		first := (q.Asked + 1) % n // so that the right one never stands where it stood the last time
		options := slices.Concat(q.Options[first:], q.Options[:first])
		out = append(out, AgainQuestion{
			LessonID: q.Lesson.ID, Title: q.Lesson.Title, Language: q.Language, Key: q.Key, Text: q.Question.Question,
			Card: render.NewQuiz(q.Question.Question, options, (q.Answer-first+n)%n, q.Why, q.Memory),
		})
	}

	return out, err
}

// Answer keeps how a question went, and returns in how many days it comes back.
func (a *Again) Answer(lessonID, key string, right bool) (days int, err error) {
	stages, err := curriculum.Stages()
	if err != nil {
		return 0, err
	}

	return days, a.db.Write(func(tx *sql.Tx) (err error) {
		days, err = again.Answer(tx, stages, lessonID, key, right, time.Now())

		return err
	})
}

// NotNow leaves the questions for tomorrow.
func (a *Again) NotNow() error {
	return a.db.Write(func(tx *sql.Tx) error { return again.NotNow(tx, time.Now()) })
}
