package stats

import (
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/otal-labs/low-level-learning/curriculum"
	"github.com/otal-labs/low-level-learning/internal/chat"
	"github.com/otal-labs/low-level-learning/internal/progress"
	"github.com/otal-labs/low-level-learning/internal/store/storetest"
)

func TestTheDaysAreThoseOfTheLearner(t *testing.T) {
	db := storetest.New(t)
	stages := []curriculum.Stage{{Lessons: []curriculum.Lesson{{ID: "loops", Title: "Loops", Languages: []curriculum.Language{curriculum.C, curriculum.Cpp}}, {ID: "before", Title: "Before", Languages: []curriculum.Language{curriculum.C}}}}}
	zone := time.FixedZone("east", 5*3600)
	now := time.Date(2027, 1, 5, 9, 0, 0, 0, zone)
	if o, err := Read(db, stages, now); err != nil || len(o.Days) != 0 || o.Learned != 0 {
		t.Fatalf("at first there is %+v, %v", o, err)
	}
	late := time.Date(2027, 1, 2, 21, 0, 0, 0, time.UTC) // already the 3rd there
	if err := db.Write(func(tx *sql.Tx) error {
		for _, passed := range []bool{false, false, true, false} { // one more after it passed is no try
			if err := Checked(tx, "loops", curriculum.C, passed, late); err != nil {
				return err
			}
		}
		// It was finished with a version that did not count, and then checked once more.
		earlier := late.Add(-time.Hour)
		if err := errors.Join(progress.Save(tx, "before", progress.Ticks{C: progress.Tick{Done: true, CompletedAt: &earlier}}), Checked(tx, "before", curriculum.C, true, late)); err != nil {
			return err
		}
		for range 3 {
			if err := Spent(tx, "loops", curriculum.C, 15, now); err != nil {
				return err
			}
		}
		if err := progress.Save(tx, "loops", progress.Ticks{C: progress.Tick{Done: true, CompletedAt: &late}}); err != nil {
			return err
		}

		if _, err := tx.Exec("INSERT INTO again (lesson, question, day, passed) VALUES ('loops', 'a', '2027-01-04', 0)"); err != nil {
			return err
		}

		// A computer whose clock was wrong for a while, and a message without a time.
		if err := errors.Join(Spent(tx, "loops", curriculum.C, 15, time.Unix(0, 0)), Spent(tx, "loops", curriculum.C, 15, now.AddDate(70, 0, 0))); err != nil {
			return err
		}

		return chat.Put(tx, chat.Thread{ID: "A", Messages: []chat.Message{{Role: chat.Learner, At: now}, {Role: chat.Tutor, At: now}, {Role: chat.Learner}}})
	}); err != nil {
		t.Fatal(err)
	}
	if err := chat.New(db).Delete("A"); err != nil { // it was asked all the same
		t.Fatal(err)
	}
	o, err := Read(db, stages, now)
	if err != nil {
		t.Fatal(err)
	}
	want := []Day{{Date: "2027-01-03", Checks: 5, C: 2}, {Date: "2027-01-04", Again: 1}, {Date: "2027-01-05", Seconds: 45, Questions: 1}}
	if len(o.Days) != 3 || o.Days[0] != want[0] || o.Days[1] != want[1] || o.Days[2] != want[2] || o.Learned != 3 || o.Finished != 1 {
		t.Errorf("there is %+v", o)
	}
	if len(o.Lessons) != 2 || o.Lessons[0] != (Lesson{"loops", "Loops", curriculum.C, 75, 3, true}) || o.Lessons[1].Checks != 0 {
		t.Errorf("the lessons are %+v", o.Lessons)
	}
}

func TestATimeThatCannotBeIsNotCounted(t *testing.T) {
	db := storetest.New(t)
	for _, seconds := range []int{0, -5, 3600} {
		if err := db.Write(func(tx *sql.Tx) error { return Spent(tx, "loops", curriculum.C, seconds, time.Now()) }); err == nil {
			t.Errorf("%d seconds were counted", seconds)
		}
	}
}
