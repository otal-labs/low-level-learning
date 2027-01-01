// Package progress keeps which lessons the learner finished, in C and in C++.
package progress

import (
	"database/sql"
	"fmt"
	"slices"
	"time"

	"github.com/otal-labs/low-level-learning/curriculum"
	"github.com/otal-labs/low-level-learning/internal/store"
)

// Tick is one language of a lesson.
type Tick struct {
	Done        bool       `json:"done"`
	CompletedAt *time.Time `json:"completedAt"`
}

// Ticks are a lesson's two languages. Neither changes the other.
type Ticks struct {
	C   Tick `json:"c"`
	Cpp Tick `json:"cpp"`
}

func (t *Ticks) of(language curriculum.Language) *Tick {
	if language == curriculum.Cpp {
		return &t.Cpp
	}

	return &t.C
}

// Marks are the ticks of every lesson the learner touched, by lesson ID. Lessons that left the curriculum stay.
type Marks map[string]Ticks

// Set ticks or unticks one language of a lesson. A language that is ticked already keeps its time.
func (m Marks) Set(lesson curriculum.Lesson, language curriculum.Language, done bool, now time.Time) error {
	if !slices.Contains(lesson.Languages, language) {
		return fmt.Errorf("lesson %q has no version in %q", lesson.ID, language)
	}
	ticks := m[lesson.ID]
	tick := ticks.of(language)
	if tick.Done == done {
		return nil
	}
	*tick = Tick{Done: done}
	if done {
		at := now.UTC()
		tick.CompletedAt = &at
	}
	m[lesson.ID] = ticks

	return nil
}

// LessonProgress is a lesson with its ticks.
type LessonProgress struct {
	Lesson curriculum.Lesson `json:"lesson"`
	Ticks  Ticks             `json:"ticks"`
	// Done is true once every language the lesson offers is ticked.
	Done bool `json:"done"`
}

// Count is how many of a stage's lessons that offer a language are ticked in it.
type Count struct {
	Done  int `json:"done"`
	Total int `json:"total"`
}

// StageProgress is a stage with its lessons and a count for each language.
type StageProgress struct {
	ID          string           `json:"id"`
	Title       string           `json:"title"`
	Summary     string           `json:"summary"`
	Highlighted bool             `json:"highlighted"`
	Lessons     []LessonProgress `json:"lessons"`
	C           Count            `json:"c"`
	Cpp         Count            `json:"cpp"`
}

// Overview puts the marks on the stages.
func Overview(stages []curriculum.Stage, marks Marks) []StageProgress {
	out := make([]StageProgress, 0, len(stages))
	for _, stage := range stages {
		s := StageProgress{ID: stage.ID, Title: stage.Title, Summary: stage.Summary, Highlighted: stage.Highlighted}
		for _, lesson := range stage.Lessons {
			l := LessonProgress{Lesson: lesson, Ticks: marks[lesson.ID], Done: true}
			for _, language := range lesson.Languages {
				count := &s.C
				if language == curriculum.Cpp {
					count = &s.Cpp
				}
				count.Total++
				if l.Ticks.of(language).Done {
					count.Done++
				} else {
					l.Done = false
				}
			}
			s.Lessons = append(s.Lessons, l)
		}
		out = append(out, s)
	}

	return out
}

// Load reads the marks.
func Load(from store.Reader) (Marks, error) {
	marks := Marks{}
	err := store.Each(from, func(scan func(...any) error) error {
		var lesson string
		var language curriculum.Language
		var tick Tick
		var at sql.NullInt64
		if err := scan(&lesson, &language, &tick.Done, &at); err != nil {
			return err
		}
		if at.Valid {
			completed := store.Time(at.Int64)
			tick.CompletedAt = &completed
		}
		ticks := marks[lesson]
		*ticks.of(language) = tick
		marks[lesson] = ticks

		return nil
	}, "SELECT lesson, language, done, completed_at FROM ticks")

	return marks, err
}

// Save keeps the ticks of a lesson.
func Save(tx *sql.Tx, lesson string, ticks Ticks) error {
	for _, language := range []curriculum.Language{curriculum.C, curriculum.Cpp} {
		tick := ticks.of(language)
		var at sql.NullInt64
		if tick.CompletedAt != nil {
			at = sql.NullInt64{Int64: store.Nano(*tick.CompletedAt), Valid: true}
		}
		if _, err := tx.Exec("INSERT INTO ticks (lesson, language, done, completed_at) VALUES (?, ?, ?, ?) ON CONFLICT DO UPDATE SET done = excluded.done, completed_at = excluded.completed_at",
			lesson, language, tick.Done, at); err != nil {
			return fmt.Errorf("save the ticks: %w", err)
		}
	}

	return nil
}
