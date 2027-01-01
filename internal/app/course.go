// Package app is what the page can call. It joins the other packages.
package app

import (
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/egoist/mygo"

	"github.com/otal-labs/low-level-learning/curriculum"
	"github.com/otal-labs/low-level-learning/internal/history"
	"github.com/otal-labs/low-level-learning/internal/progress"
	"github.com/otal-labs/low-level-learning/internal/render"
	"github.com/otal-labs/low-level-learning/internal/store"
	"github.com/otal-labs/low-level-learning/internal/toolchain"
	"github.com/otal-labs/low-level-learning/internal/tutor"
	"github.com/otal-labs/low-level-learning/internal/work"
)

// ProgressChanged is sent after a tick changed. Fetch the overview again.
var ProgressChanged = mygo.NewEvent[struct{}]("progressChanged")

// Course is the lessons, what the learner finished, and their own files.
type Course struct{ db *store.Store }

// OpenLesson is a lesson in a language, ready to work on.
type OpenLesson struct {
	Lesson   curriculum.Lesson   `json:"lesson"`
	Language curriculum.Language `json:"language"`
	// Text and Task are the lesson and the exercise's task, ready to show.
	Text     []render.Block      `json:"text"`
	Task     []render.Block      `json:"task"`
	Exercise curriculum.Exercise `json:"exercise"`
	// Title, Hints and Quiz are the exercise's, as HTML that is safe to show.
	Title   string            `json:"title"`
	Hints   []string          `json:"hints"`
	Quiz    []render.QuizCard `json:"quiz"`
	Starter map[string]string `json:"starter"`
	// Files are the learner's own, or the starter's when they have none yet.
	Files map[string]string `json:"files"`
}

// Overview returns every stage with the learner's progress.
func (c *Course) Overview() ([]progress.StageProgress, error) {
	stages, err := curriculum.Stages()
	if err != nil {
		return nil, err
	}
	marks, err := progress.Load(c.db)

	return progress.Overview(stages, marks), err
}

// SetDone ticks or unticks one language of a lesson.
func (c *Course) SetDone(lessonID string, language curriculum.Language, done bool) error {
	lesson, err := find(lessonID)
	if err != nil {
		return err
	}
	if err := c.db.Write(func(tx *sql.Tx) error {
		marks, err := progress.Load(tx)
		if err != nil {
			return err
		}
		if err := marks.Set(lesson, language, done, time.Now()); err != nil {
			return err
		}

		return progress.Save(tx, lesson.ID, marks[lesson.ID])
	}); err != nil {
		return err
	}
	_ = ProgressChanged.Broadcast(struct{}{})

	return nil
}

func find(id string) (curriculum.Lesson, error) {
	stages, err := curriculum.Stages()
	if err != nil {
		return curriculum.Lesson{}, err
	}
	lesson, ok := curriculum.Find(stages, id)
	if !ok {
		return lesson, fmt.Errorf("there is no lesson %q", id)
	}

	return lesson, nil
}

func open(lessonID string, language curriculum.Language) (curriculum.Lesson, curriculum.Version, error) {
	lesson, err := find(lessonID)
	if err != nil {
		return lesson, curriculum.Version{}, err
	}
	v, err := curriculum.Open(lesson, language)

	return lesson, v, err
}

// Open returns a lesson with the learner's files.
func (c *Course) Open(lessonID string, language curriculum.Language) (OpenLesson, error) {
	lesson, v, err := open(lessonID, language)
	if err != nil {
		return OpenLesson{}, err
	}
	o := OpenLesson{Lesson: lesson, Language: language, Text: render.Markdown(v.Text), Task: render.Markdown(v.Exercise.Task), Exercise: v.Exercise, Starter: v.Starter}
	o.Title, o.Hints, o.Quiz = render.Inline(v.Exercise.Title), []string{}, []render.QuizCard{}
	for _, hint := range v.Exercise.Hints {
		o.Hints = append(o.Hints, render.Inline(hint))
	}
	for _, q := range v.Exercise.Quiz {
		o.Quiz = append(o.Quiz, render.NewQuiz(q.Question, q.Options, q.Answer, q.Why, q.Memory))
	}
	files, err := work.Load(c.db, work.Place{Lesson: lesson.ID, Language: language})
	o.Files = complete(files, v.Starter)

	return o, err
}

// complete adds the files that the exercise got since the learner saved theirs. Nobody can add them in the editor.
func complete(files, starter map[string]string) map[string]string {
	all := maps.Clone(starter)
	maps.Copy(all, files)

	return all
}

// subject is what a conversation about a lesson is about, or about nothing in particular when lessonID is empty.
func (c *Course) subject(lessonID string, language curriculum.Language) (tutor.Subject, error) {
	s := tutor.Subject{Language: language}
	stages, err := c.Overview()
	if err != nil {
		return s, err
	}
	if lessonID != "" {
		lesson, v, err := open(lessonID, language)
		if err != nil {
			return s, err
		}
		s.Lesson, s.Version = &lesson, &v
	}
	past := true
	for _, stage := range stages {
		for _, l := range stage.Lessons {
			if l.Lesson.ID == lessonID {
				past = false

				continue
			}
			// The practical bridge runs beside the other stages, so there and without a lesson only the ticks say what was taught.
			beside := s.Lesson == nil || slices.ContainsFunc(stages, func(o progress.StageProgress) bool { return o.Highlighted && o.ID == s.Lesson.Stage })
			if past && (!beside || stage.Highlighted && s.Lesson != nil || l.Ticks.C.Done || l.Ticks.Cpp.Done) {
				s.Taught = append(s.Taught, l.Lesson)
			} else {
				s.Other = append(s.Other, l.Lesson)
			}
		}
	}

	return s, nil
}

// SaveFiles keeps the learner's files of a lesson.
func (c *Course) SaveFiles(lessonID string, language curriculum.Language, files map[string]string) error {
	lesson, v, err := open(lessonID, language)
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return errors.New("there are no files to save")
	}

	return c.db.Write(func(tx *sql.Tx) error {
		return work.Save(tx, work.Place{Lesson: lesson.ID, Language: language}, files, v.Starter, time.Now())
	})
}

// keep makes a version of files that something was done with, and returns its ID.
func (c *Course) keep(lessonID string, language curriculum.Language, files map[string]string, how history.How) (id int64, err error) {
	_, v, err := open(lessonID, language)
	if err != nil {
		return 0, err
	}

	return id, c.db.Write(func(tx *sql.Tx) (err error) {
		id, err = work.Keep(tx, work.Place{Lesson: lessonID, Language: language}, files, v.Starter, how, time.Now())

		return err
	})
}

// CheckReport is how checking an exercise went.
type CheckReport struct {
	// Built is false when it did not compile, and then there are no results.
	Built bool `json:"built"`
	// Plain says in one sentence why it did not, or what the first warning means, as HTML, empty when that is not sure.
	Plain string `json:"plain"`
	// At is the message that Plain is about, with line 0 when it names no place.
	At toolchain.Diagnostic `json:"at"`
	// Diagnostics are the compiler's, and where a sanitizer stopped the first check that crashed.
	Diagnostics []toolchain.Diagnostic  `json:"diagnostics"`
	Log         string                  `json:"log"`
	Results     []toolchain.CheckResult `json:"results"`
	Passed      bool                    `json:"passed"`
}

// CSS colours the code, with the variables of the theme.
func (c *Course) CSS() string { return render.CSS() }

// Grammar is how C or C++ is cut into coloured pieces, for the editor.
func (c *Course) Grammar(language curriculum.Language) map[string][]render.Rule {
	return render.Grammar(language == curriculum.Cpp)
}
