package app

import (
	"database/sql"
	"time"

	"github.com/otal-labs/low-level-learning/curriculum"
	"github.com/otal-labs/low-level-learning/internal/stats"
	"github.com/otal-labs/low-level-learning/internal/store"
)

// Stats is how the learning went over time.
type Stats struct{ db *store.Store }

// Overview returns the days and the lessons so far.
func (s *Stats) Overview() (stats.Overview, error) {
	stages, err := curriculum.Stages()
	if err != nil {
		return stats.Overview{}, err
	}

	return stats.Read(s.db, stages, time.Now())
}

// Spent adds to the time at a lesson.
func (s *Stats) Spent(lessonID string, language curriculum.Language, seconds int) error {
	if _, err := find(lessonID); err != nil {
		return err
	}

	return s.db.Write(func(tx *sql.Tx) error { return stats.Spent(tx, lessonID, language, seconds, time.Now()) })
}
