package progress

import (
	"database/sql"
	"reflect"
	"testing"
	"time"

	"github.com/otal-labs/low-level-learning/curriculum"
	"github.com/otal-labs/low-level-learning/internal/store/storetest"
)

var (
	both    = curriculum.Lesson{ID: "both", Languages: []curriculum.Language{curriculum.C, curriculum.Cpp}}
	onlyCpp = curriculum.Lesson{ID: "only-cpp", Languages: []curriculum.Language{curriculum.Cpp}}
	stages  = []curriculum.Stage{{ID: "s", Lessons: []curriculum.Lesson{both, onlyCpp}}}
)

func set(t *testing.T, m Marks, l curriculum.Lesson, language curriculum.Language, done bool, now time.Time) {
	t.Helper()
	if err := m.Set(l, language, done, now); err != nil {
		t.Fatal(err)
	}
}

func TestLessonIsDoneWhenEveryOfferedLanguageIs(t *testing.T) {
	now, m := time.Now(), Marks{}

	set(t, m, both, curriculum.C, true, now)
	s := Overview(stages, m)[0]
	if s.Lessons[0].Done || m["both"].Cpp.Done {
		t.Error("ticking C finished the lesson or ticked C++")
	}
	if s.C != (Count{1, 1}) || s.Cpp != (Count{0, 2}) {
		t.Errorf("counts are C %v, C++ %v", s.C, s.Cpp)
	}

	set(t, m, both, curriculum.Cpp, true, now)
	set(t, m, onlyCpp, curriculum.Cpp, true, now)
	s = Overview(stages, m)[0]
	if !s.Lessons[0].Done || !s.Lessons[1].Done {
		t.Error("a lesson with every offered language ticked is not done")
	}

	set(t, m, both, curriculum.C, false, now)
	if got := m["both"]; got.C != (Tick{}) || !got.Cpp.Done {
		t.Errorf("unticking C left %+v", got)
	}
	if err := m.Set(onlyCpp, curriculum.C, true, now); err == nil {
		t.Error("ticked C on a lesson that is only in C++")
	}
}

func TestSecondTickKeepsTheFirstTime(t *testing.T) {
	now, m := time.Now(), Marks{}
	set(t, m, both, curriculum.C, true, now)
	set(t, m, both, curriculum.C, true, now.Add(time.Hour))
	if at := m["both"].C.CompletedAt; !at.Equal(now) {
		t.Errorf("completed at %v, want %v", at, now)
	}
}

func TestSaveAndLoad(t *testing.T) {
	db, m := storetest.New(t), Marks{}
	set(t, m, both, curriculum.Cpp, true, time.Now())
	for range 2 {
		if err := db.Write(func(tx *sql.Tx) error { return Save(tx, "both", m["both"]) }); err != nil {
			t.Fatal(err)
		}
	}
	got, err := Load(db)
	if err != nil || !reflect.DeepEqual(got, m) {
		t.Errorf("loaded %+v, %v", got, err)
	}
}
