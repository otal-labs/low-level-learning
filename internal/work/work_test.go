package work

import (
	"database/sql"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/otal-labs/low-level-learning/internal/history"
	"github.com/otal-labs/low-level-learning/internal/store"
	"github.com/otal-labs/low-level-learning/internal/store/storetest"
)

var (
	place   = Place{"pointers", "c"}
	starter = code("starter")
	noon    = time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
)

func code(text string) Files { return Files{"main.c": text + "\n"} }

func write(t *testing.T, db *store.Store, change func(tx *sql.Tx) error) {
	t.Helper()
	if err := db.Write(change); err != nil {
		t.Fatal(err)
	}
}

// told is the history in short: how, whether it passed, the text, and the lines that came and went.
func told(t *testing.T, db *store.Store) string {
	t.Helper()
	list, err := Versions(db, place, starter)
	if err != nil {
		t.Fatal(err)
	}
	// Counting takes ten times as long as reading them, and looking at one version needs no counts.
	if i := slices.IndexFunc(list, func(v history.Kept) bool { return v.Added+v.Removed > 0 }); i >= 0 {
		t.Errorf("version %d was counted without being asked", i)
	}
	history.Count(list, Parts(starter))
	out := make([]string, 0, len(list))
	for _, v := range list {
		s := fmt.Sprintf("%s %s +%d-%d", v.How, strings.TrimSpace(v.Parts[0].Text), v.Added, v.Removed)
		if v.Passed {
			s += " passed"
		}
		if v.Now {
			s += " now"
		}
		out = append(out, s)
	}

	return strings.Join(out, ", ")
}

func TestWhatBecomesAVersion(t *testing.T) {
	db := storetest.New(t)
	now := noon
	type step struct {
		name string
		do   func(tx *sql.Tx) error
		want string
	}
	save := func(text string, after time.Duration) func(*sql.Tx) error {
		return func(tx *sql.Tx) error {
			now = now.Add(after)

			return Save(tx, place, code(text), starter, now)
		}
	}
	use := func(text string, how history.How, passed bool) func(*sql.Tx) error {
		return func(tx *sql.Tx) error {
			id, err := Keep(tx, place, code(text), starter, how, now)
			if err == nil && passed {
				err = Passed(tx, id)
			}

			return err
		}
	}
	for _, s := range []step{
		{"run the starter", use("starter", history.Ran, false), ""},
		{"type", save("a", 0), "wrote a +1-1 now"},
		{"type on at once", save("b", time.Second), "wrote b +1-1 now"},
		{"type on after a pause", save("c", quiet), "wrote b +1-1, wrote c +1-1 now"},
		{"run", use("c", history.Ran, false), "wrote b +1-1, ran c +1-1 now"},
		{"check the same", use("c", history.Checked, true), "wrote b +1-1, checked c +1-1 passed now"},
		{"run it again", use("c", history.Ran, false), "wrote b +1-1, checked c +1-1 passed now"},
		{"type after the check", save("d", time.Second), "wrote b +1-1, checked c +1-1 passed, wrote d +1-1 now"},
		{"start over", func(tx *sql.Tx) error { return Replace(tx, place, starter, starter, history.Reset, now) },
			"wrote b +1-1, checked c +1-1 passed, wrote d +1-1, reset starter +1-1 now"},
	} {
		write(t, db, s.do)
		if got := told(t, db); got != s.want {
			t.Fatalf("%s: there is\n%s, want\n%s", s.name, got, s.want)
		}
	}

	// After weeks only the last of a day is left of those that nothing was done with.
	write(t, db, save("e", 0))
	write(t, db, save("f", quiet))
	write(t, db, func(tx *sql.Tx) error { return Thin(tx, now.AddDate(0, 0, 1)) })
	if got, want := told(t, db), "checked c +1-1 passed, reset starter +1-1, wrote e +1-1, wrote f +1-1 now"; got != want {
		t.Errorf("thinned there is\n%s, want\n%s", got, want)
	}
}

// Another lesson's version must not come back in this one.
func TestAVersionBelongsToItsLesson(t *testing.T) {
	db := storetest.New(t)
	var id int64
	write(t, db, func(tx *sql.Tx) (err error) {
		id, err = Keep(tx, Place{"pointers", "cpp"}, code("a"), starter, history.Ran, noon)

		return err
	})
	if files, err := Version(db, place, id); err == nil {
		t.Errorf("found %v", files)
	}
}

func TestWhoNeverPausesHasVersionsToo(t *testing.T) {
	db := storetest.New(t)
	for at := time.Minute; at < 25*time.Minute; at += time.Minute {
		write(t, db, func(tx *sql.Tx) error { return Save(tx, place, code(at.String()), starter, noon.Add(at)) })
	}
	if got := told(t, db); strings.Count(got, "wrote") != 3 {
		t.Errorf("want one version for each ten minutes, and the code of now: %s", got)
	}
}
