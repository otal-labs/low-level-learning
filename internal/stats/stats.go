// Package stats says how the learning went over time. It comes from the ticks and the questions, which have a date anyway, and from the time
// and the checks that are counted here.
package stats

import (
	"cmp"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/otal-labs/low-level-learning/curriculum"
	"github.com/otal-labs/low-level-learning/internal/progress"
	"github.com/otal-labs/low-level-learning/internal/store"
)

// Day is a day, also one on which nothing happened.
type Day struct {
	// Date is such as "2027-01-31", where the learner lives.
	Date      string `json:"date"`
	Seconds   int    `json:"seconds"`
	Checks    int    `json:"checks"`
	Questions int    `json:"questions"`
	// Again are the questions of finished lessons that were answered once more.
	Again int `json:"again"`
	// C and Cpp are the halves that were finished.
	C   int `json:"c"`
	Cpp int `json:"cpp"`
}

// Learned says whether something happened on it.
func (d Day) Learned() bool { return d.Seconds+d.Checks+d.Questions+d.Again+d.C+d.Cpp > 0 }

// Lesson is how a lesson went in one language.
type Lesson struct {
	LessonID string              `json:"lessonId"`
	Title    string              `json:"title"`
	Language curriculum.Language `json:"language"`
	Seconds  int                 `json:"seconds"`
	// Checks are those until the first one that passed, or all of them when none did.
	Checks int  `json:"checks"`
	Passed bool `json:"passed"`
}

// Overview is all of it.
type Overview struct {
	// Days begin with the first one that something happened on and end today, or tomorrow for somebody who came from further east. There are none when nothing ever did.
	Days []Day `json:"days"`
	// Learned is on how many of them something happened.
	Learned int `json:"learned"`
	// Finished are the lessons with every half done.
	Finished int `json:"finished"`
	// Lessons are those that time was counted or something checked for, the longest first.
	Lessons []Lesson `json:"lessons"`
}

// Spent adds to the time at a lesson. The page says it every few seconds while somebody is there.
func Spent(tx *sql.Tx, lesson string, language curriculum.Language, seconds int, now time.Time) error {
	if seconds < 1 || seconds > 60 {
		return errors.New("this is no time that can have passed since the last one")
	}
	_, err := tx.Exec("INSERT INTO spent (day, lesson, language, seconds) VALUES (?, ?, ?, ?) ON CONFLICT DO UPDATE SET seconds = seconds + excluded.seconds",
		now.Format(time.DateOnly), lesson, language, seconds)

	return err
}

// Checked keeps that an exercise was checked.
func Checked(tx *sql.Tx, lesson string, language curriculum.Language, passed bool, now time.Time) error {
	_, err := tx.Exec("INSERT INTO checks (lesson, language, at, passed) VALUES (?, ?, ?, ?)", lesson, language, store.Nano(now), passed)

	return err
}

// began is before the first version of the app, so nothing happened earlier.
const began = "2026-12-01"

type half struct {
	lesson   string
	language curriculum.Language
}

// Read puts it together. The days are those of now's time zone.
func Read(from store.Reader, stages []curriculum.Stage, now time.Time) (Overview, error) {
	out := Overview{Days: []Day{}, Lessons: []Lesson{}}
	days := map[string]*Day{}
	on := func(date string) *Day {
		if days[date] == nil {
			days[date] = &Day{Date: date}
		}

		return days[date]
	}
	dateOf := func(nano int64) string { return store.Time(nano).In(now.Location()).Format(time.DateOnly) }
	lessons := map[half]*Lesson{}
	of := func(h half) *Lesson {
		if lessons[h] == nil {
			lessons[h] = &Lesson{LessonID: h.lesson, Title: h.lesson, Language: h.language}
		}

		return lessons[h]
	}

	marks, err := progress.Load(from)
	if err != nil {
		return out, err
	}
	for _, t := range marks {
		if t.C.Done && t.C.CompletedAt != nil {
			on(dateOf(store.Nano(*t.C.CompletedAt))).C++
		}
		if t.Cpp.Done && t.Cpp.CompletedAt != nil {
			on(dateOf(store.Nano(*t.Cpp.CompletedAt))).Cpp++
		}
	}
	if err := errors.Join(
		store.Each(from, func(scan func(...any) error) error {
			var date string
			var h half
			var seconds int
			err := scan(&date, &h.lesson, &h.language, &seconds)
			on(date).Seconds += seconds
			of(h).Seconds += seconds

			return err
		}, "SELECT day, lesson, language, seconds FROM spent"),
		store.Each(from, func(scan func(...any) error) error {
			var at int64
			var h half
			var passed bool
			err := scan(&h.lesson, &h.language, &at, &passed)
			on(dateOf(at)).Checks++
			l := of(h)
			done := marks[h.lesson].C
			if h.language == curriculum.Cpp {
				done = marks[h.lesson].Cpp
			}
			if done.Done && done.CompletedAt != nil && at > store.Nano(*done.CompletedAt) {
				l.Passed = true // the version before did not count, and it was passed there
			}
			if !l.Passed {
				l.Checks++
				l.Passed = passed
			}

			return err
		}, "SELECT lesson, language, at, passed FROM checks ORDER BY id"),
		store.Each(from, func(scan func(...any) error) error {
			var at int64
			err := scan(&at)
			on(dateOf(at)).Questions++

			return err
		}, "SELECT at FROM messages WHERE role = 'learner' UNION ALL SELECT at FROM asked"),
		store.Each(from, func(scan func(...any) error) error {
			var date string
			err := scan(&date)
			on(date).Again++

			return err
		}, "SELECT day FROM again"),
	); err != nil {
		return out, fmt.Errorf("read the statistics: %w", err)
	}

	for _, stage := range progress.Overview(stages, marks) {
		for _, l := range stage.Lessons {
			if l.Done {
				out.Finished++
			}
			for _, language := range l.Lesson.Languages {
				if s := lessons[half{l.Lesson.ID, language}]; s != nil {
					s.Title = l.Lesson.Title
				}
			}
		}
	}
	for _, l := range lessons {
		out.Lessons = append(out.Lessons, *l)
	}
	slices.SortFunc(out.Lessons, func(a, b Lesson) int {
		return cmp.Or(cmp.Compare(b.Seconds, a.Seconds), cmp.Compare(b.Checks, a.Checks), cmp.Compare(a.Title, b.Title), cmp.Compare(a.Language, b.Language))
	})
	first, last := "", now.Format(time.DateOnly)
	tomorrow := now.AddDate(0, 0, 1).Format(time.DateOnly)
	for date, d := range days {
		if date < began || date > tomorrow || !d.Learned() {
			continue // what a wrong clock wrote would make a calendar of centuries
		}
		out.Learned++
		if first == "" || date < first {
			first = date
		}
		last = max(last, date) // somebody who flew west has been in tomorrow already
	}
	if out.Learned == 0 {
		return out, nil
	}
	day, err := time.Parse(time.DateOnly, first)
	if err != nil {
		return out, fmt.Errorf("read the first day: %w", err)
	}
	for ; ; day = day.AddDate(0, 0, 1) { // in UTC, which has no day of 23 hours
		date := day.Format(time.DateOnly)
		if date > last {
			return out, nil
		}
		out.Days = append(out.Days, *on(date))
	}
}
