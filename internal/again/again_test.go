package again

import (
	"database/sql"
	"slices"
	"testing"
	"time"

	"github.com/otal-labs/low-level-learning/curriculum"
	"github.com/otal-labs/low-level-learning/internal/progress"
	"github.com/otal-labs/low-level-learning/internal/store"
	"github.com/otal-labs/low-level-learning/internal/store/storetest"
)

func stages(t testing.TB) []curriculum.Stage {
	t.Helper()
	all, err := curriculum.Stages()
	if err != nil {
		t.Fatal(err)
	}

	return all
}

func write(t testing.TB, db *store.Store, change func(tx *sql.Tx) error) {
	t.Helper()
	if err := db.Write(change); err != nil {
		t.Fatal(err)
	}
}

func due(t testing.TB, db *store.Store, now time.Time) []Question {
	t.Helper()
	all, err := Due(db, stages(t), now)
	if err != nil {
		t.Fatal(err)
	}

	return all
}

func answer(t testing.TB, db *store.Store, q Question, passed bool, now time.Time) (days int) {
	t.Helper()
	write(t, db, func(tx *sql.Tx) (err error) {
		days, err = Answer(tx, stages(t), q.Lesson.ID, q.Key, passed, now)

		return err
	})

	return days
}

func TestWhenAQuestionComesBack(t *testing.T) {
	london, err := time.LoadLocation("Europe/London")
	if err != nil {
		t.Fatal(err)
	}
	const right, wrong = true, false
	for _, c := range []struct {
		name     string
		finished time.Time
		zone     *time.Location
		// first is the day it comes for the first time. Then it is answered on the day it comes, each time.
		first   string
		answers []bool
		days    []int
	}{
		{"right each time", time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC), time.UTC, "2027-01-03", []bool{right, right, right, right, right}, []int{2, 7, 21, 60, 60}},
		{"wrong begins again", time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC), time.UTC, "2027-01-03", []bool{right, right, wrong, wrong, right, right}, []int{2, 7, 1, 1, 2, 7}},
		{"a day of 23 hours", time.Date(2027, 3, 27, 23, 50, 0, 0, london), london, "2027-03-29", []bool{wrong, right}, []int{1, 2}},
		{"a day of 25 hours", time.Date(2027, 10, 30, 0, 10, 0, 0, london), london, "2027-11-01", []bool{right}, []int{2}},
		{"finished after midnight where they live", time.Date(2027, 1, 1, 20, 0, 0, 0, time.UTC), time.FixedZone("east", 5*3600), "2027-01-04", []bool{right}, []int{2}},
	} {
		t.Run(c.name, func(t *testing.T) {
			db := storetest.New(t)
			at := c.finished.UTC()
			write(t, db, func(tx *sql.Tx) error {
				return progress.Save(tx, "first-program", progress.Ticks{C: progress.Tick{Done: true, CompletedAt: &at}})
			})
			day, err := time.ParseInLocation(time.DateOnly, c.first, c.zone)
			if err != nil {
				t.Fatal(err)
			}
			if early := due(t, db, day.Add(-time.Minute)); len(early) != 0 {
				t.Fatalf("%d came a day early", len(early))
			}
			q := due(t, db, day)[0]
			for i, passed := range c.answers {
				if days := answer(t, db, q, passed, day); days != c.days[i] {
					t.Fatalf("answer %d: it comes back in %d days, want %d", i+1, days, c.days[i])
				}
				here := func(now time.Time) bool {
					return slices.ContainsFunc(due(t, db, now), func(o Question) bool { return o.Key == q.Key })
				}
				day = time.Date(day.Year(), day.Month(), day.Day()+c.days[i], 0, 0, 0, 0, c.zone)
				if here(day.Add(-time.Minute)) || !here(day) {
					t.Fatalf("after answer %d it does not come back on %s", i+1, day)
				}
			}
		})
	}
}

// Every lesson was finished, and then nobody came for a year.
func TestTenOnADayAndNothingIsLostWhenLeavingInTheMiddle(t *testing.T) {
	db := storetest.New(t)
	now := time.Date(2028, 1, 10, 9, 0, 0, 0, time.UTC)
	write(t, db, func(tx *sql.Tx) error {
		at := now.AddDate(-1, 0, 0)
		for _, stage := range stages(t) {
			for _, lesson := range stage.Lessons {
				marks := progress.Marks{}
				for _, language := range lesson.Languages {
					if err := marks.Set(lesson, language, true, at); err != nil {
						return err
					}
				}
				if err := progress.Save(tx, lesson.ID, marks[lesson.ID]); err != nil {
					return err
				}
				at = at.Add(time.Hour)
			}
		}

		return nil
	})
	all := due(t, db, now)
	lessons := map[string]bool{}
	for _, q := range all {
		lessons[q.Lesson.ID] = true
	}
	if len(all) != 10 || len(lessons) != 10 {
		t.Fatalf("%d questions of %d lessons came", len(all), len(lessons))
	}
	for i, q := range all[:4] {
		answer(t, db, q, i > 0, now)
	}
	if days := answer(t, db, all[0], true, now); days != 1 {
		t.Errorf("the same question was answered twice on a day, and comes back in %d days", days)
	}
	rest := due(t, db, now)
	if len(rest) != 6 || slices.ContainsFunc(rest, func(q Question) bool {
		return slices.ContainsFunc(all[:4], func(o Question) bool { return o.Key == q.Key })
	}) {
		t.Errorf("after 4 of 10 there are %d, or one that was answered", len(rest))
	}
	for _, q := range rest {
		answer(t, db, q, true, now)
	}
	if more := due(t, db, now); len(more) != 0 {
		t.Errorf("%d more came on the same day", len(more))
	}
	tomorrow := now.AddDate(0, 0, 1)
	if next := due(t, db, tomorrow); len(next) != 10 || next[0].Key != all[0].Key {
		t.Errorf("what was wrong is not the first on the next day: %+v", next)
	}
	write(t, db, func(tx *sql.Tx) error { return NotNow(tx, tomorrow) })
	if len(due(t, db, tomorrow)) != 0 || len(due(t, db, tomorrow.AddDate(0, 0, 1))) != 10 {
		t.Error("not now is not for one day")
	}
}

func TestWhatIsAsked(t *testing.T) {
	db := storetest.New(t)
	now := time.Date(2027, 2, 1, 9, 0, 0, 0, time.UTC)
	then, future := now.AddDate(0, 0, -9), now.AddDate(50, 0, 0)
	write(t, db, func(tx *sql.Tx) error {
		// An update changed a question since it was answered, so the answer is of one that is gone.
		if _, err := tx.Exec("INSERT INTO again (lesson, question, day, passed) VALUES ('first-program', 'of before', ?, 1)", now.AddDate(0, 0, -1).Format(time.DateOnly)); err != nil {
			return err
		}
		if err := progress.Save(tx, "first-program", progress.Ticks{C: progress.Tick{Done: true, CompletedAt: &then}}); err != nil {
			return err
		}

		// The clock was wrong when this one was finished.
		return progress.Save(tx, "make", progress.Ticks{C: progress.Tick{Done: true, CompletedAt: &future}})
	})
	count := map[string]int{}
	for _, q := range due(t, db, now) {
		count[q.Lesson.ID]++
	}
	if len(count) != 2 || count["first-program"] != 3 || count["make"] != 3 {
		t.Errorf("asked are %v", count)
	}
	// What is the same in both languages is one question.
	both := progress.Ticks{C: progress.Tick{Done: true, CompletedAt: &then}, Cpp: progress.Tick{Done: true, CompletedAt: &then}}
	write(t, db, func(tx *sql.Tx) error { return progress.Save(tx, "linked-lists", both) })
	keys := map[string]bool{}
	all, _, err := read(db, stages(t), now)
	for _, q := range all {
		if q.Lesson.ID == "linked-lists" && keys[q.Key] {
			t.Errorf("%q is asked twice", q.Question.Question)
		}
		keys[q.Key] = true
	}
	if err != nil {
		t.Error(err)
	}
}

// What was answered is found again by this hash, in every version of the app.
func TestTheHashStaysAsItIs(t *testing.T) {
	q := curriculum.Question{Question: "How many?", Options: []string{"1", "2"}, Answer: 1, Why: "Two."}
	key, err := keyOf(q)
	if err != nil || key != "30e73d6e171ccb65" {
		t.Errorf("it is %q, %v", key, err)
	}
	q.Why = "It is two."
	if same, _ := keyOf(q); same != key {
		t.Error("another reason made it a new question")
	}
	q.Answer = 0
	if other, _ := keyOf(q); other == key {
		t.Error("another answer is the same question")
	}
}
