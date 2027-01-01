// Package again asks the questions of finished lessons once more after some days, so that they stay.
package again

import (
	"cmp"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/otal-labs/low-level-learning/curriculum"
	"github.com/otal-labs/low-level-learning/internal/progress"
	"github.com/otal-labs/low-level-learning/internal/store"
)

// most is how many questions come on one day. The rest waits, also after a break of a year.
const most = 10

// waits are the days until a question comes back after the first right answer in a row, the second and so on. The last one repeats.
var waits = []int{2, 7, 21, 60}

// Question is one that comes back. A question that is the same in C and in C++ is asked once, in the language that was finished first.
type Question struct {
	curriculum.Question
	Lesson   curriculum.Lesson
	Language curriculum.Language
	// Key is a hash of what is asked and answered, so that a question an update changed is a new one.
	Key string
	// Asked is how often it came already.
	Asked int

	// missed is that the last answer was wrong.
	missed bool
	due    string
}

// name is of a question, in both languages.
type name struct{ lesson, key string }

// past is how a question went so far.
type past struct {
	asked int
	row   int // right answers since the last wrong one
	day   string
}

// Due returns the questions for now, with the lessons mixed: those that went wrong the last time, which were promised for the next day, and
// then those that waited longest.
func Due(from store.Reader, stages []curriculum.Stage, now time.Time) ([]Question, error) {
	today := now.Format(time.DateOnly)
	if day, _, err := store.Kept(from, notNow); err != nil || day == today {
		return nil, err
	}
	all, answered, err := read(from, stages, now)
	if err != nil {
		return nil, err
	}
	all = slices.DeleteFunc(all, func(q Question) bool { return q.due > today })
	mix(all)
	slices.SortStableFunc(all, func(a, b Question) int {
		if a.missed != b.missed {
			if a.missed {
				return -1
			}

			return 1
		}

		return cmp.Compare(a.due, b.due)
	})
	all = all[:min(len(all), max(0, most-answered))]
	mix(all)

	return all, nil
}

// mix puts the first question of every lesson before the second of any.
func mix(all []Question) {
	seen, turn := map[string]int{}, map[name]int{}
	for _, q := range all {
		turn[name{q.Lesson.ID, q.Key}] = seen[q.Lesson.ID]
		seen[q.Lesson.ID]++
	}
	slices.SortStableFunc(all, func(a, b Question) int {
		return cmp.Compare(turn[name{a.Lesson.ID, a.Key}], turn[name{b.Lesson.ID, b.Key}])
	})
}

// Answer keeps how a question went and returns in how many days it comes back. One that is not due was answered a moment ago already.
func Answer(tx *sql.Tx, stages []curriculum.Stage, lesson, key string, passed bool, now time.Time) (days int, err error) {
	today := now.Format(time.DateOnly)
	for range 2 {
		all, _, err := read(tx, stages, now)
		if err != nil {
			return 0, err
		}
		at := slices.IndexFunc(all, func(q Question) bool { return q.Lesson.ID == lesson && q.Key == key })
		if at < 0 {
			return 0, errors.New("this question is not there any more")
		}
		if due := all[at].due; due > today {
			return between(today, due)
		}
		if _, err := tx.Exec("INSERT INTO again (lesson, question, day, passed) VALUES (?, ?, ?, ?)", lesson, key, today, passed); err != nil {
			return 0, fmt.Errorf("save the answer: %w", err)
		}
	}

	return 0, errors.New("a question that was answered is still due")
}

// notNow is the day on which the learner wants no questions.
const notNow = "no questions on"

// NotNow leaves the questions for tomorrow.
func NotNow(tx *sql.Tx, now time.Time) error {
	return store.Keep(tx, notNow, now.Format(time.DateOnly))
}

// read returns the questions of every finished lesson, and how many were answered today.
func read(from store.Reader, stages []curriculum.Stage, now time.Time) (all []Question, answered int, err error) {
	marks, err := progress.Load(from)
	if err != nil {
		return nil, 0, err
	}
	today := now.Format(time.DateOnly)
	pasts := map[name]past{}
	if err := store.Each(from, func(scan func(...any) error) error {
		var n name
		var day string
		var passed bool
		err := scan(&n.lesson, &n.key, &day, &passed)
		p := pasts[n]
		p.asked, p.row, p.day = p.asked+1, p.row+1, day
		if !passed {
			p.row = 0
		}
		pasts[n] = p
		if day == today {
			answered++
		}

		return err
	}, "SELECT lesson, question, day, passed FROM again ORDER BY id"); err != nil {
		return nil, 0, err
	}
	for _, stage := range stages {
		for _, lesson := range stage.Lessons {
			ticks := marks[lesson.ID]
			half := []struct {
				language curriculum.Language
				progress.Tick
			}{{curriculum.C, ticks.C}, {curriculum.Cpp, ticks.Cpp}}
			if c, cpp := ticks.C.CompletedAt, ticks.Cpp.CompletedAt; c != nil && cpp != nil && cpp.Before(*c) {
				slices.Reverse(half)
			}
			seen := map[string]bool{}
			for _, h := range half {
				if !h.Done || h.CompletedAt == nil || !slices.Contains(lesson.Languages, h.language) {
					continue
				}
				v, err := curriculum.Open(lesson, h.language)
				if err != nil {
					return nil, 0, err
				}
				for _, q := range v.Exercise.Quiz {
					key, err := keyOf(q)
					if err != nil {
						return nil, 0, err
					}
					if seen[key] {
						continue
					}
					seen[key] = true
					p := pasts[name{lesson.ID, key}]
					due, err := next(h.CompletedAt.In(now.Location()).Format(time.DateOnly), p, now)
					if err != nil {
						return nil, 0, err
					}
					all = append(all, Question{Question: q, Lesson: lesson, Language: h.language, Key: key, Asked: p.asked, missed: p.asked > 0 && p.row == 0, due: due})
				}
			}
		}
	}

	return all, answered, nil
}

// keyOf must stay as it is: another hash makes every question a new one.
func keyOf(q curriculum.Question) (string, error) {
	text, err := json.Marshal([]any{q.Question, q.Options, q.Answer, q.Memory})
	if err != nil {
		return "", fmt.Errorf("read a question: %w", err)
	}
	sum := sha256.Sum256(text)

	return hex.EncodeToString(sum[:8]), nil
}

// next is the day a question comes, for one of a lesson that was finished on a day.
func next(finished string, p past, now time.Time) (string, error) {
	from, wait := finished, waits[0]
	if p.asked > 0 {
		from, wait = p.day, 1
		if p.row > 0 {
			wait = waits[min(p.row, len(waits))-1]
		}
	}
	// Somebody who flew west has been in tomorrow already. Later than that is from a clock that was wrong, and would never come.
	if from > now.AddDate(0, 0, 1).Format(time.DateOnly) {
		return now.Format(time.DateOnly), nil
	}
	day, err := time.Parse(time.DateOnly, from)
	if err != nil {
		return "", fmt.Errorf("read a day: %w", err)
	}

	return day.AddDate(0, 0, wait).Format(time.DateOnly), nil // in UTC, where every day has 24 hours
}

func between(from, to string) (int, error) {
	a, errA := time.Parse(time.DateOnly, from)
	b, errB := time.Parse(time.DateOnly, to)

	return int(b.Sub(a).Hours() / 24), errors.Join(errA, errB)
}
