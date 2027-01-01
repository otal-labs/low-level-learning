package chat

import (
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/otal-labs/low-level-learning/curriculum"
	"github.com/otal-labs/low-level-learning/internal/store"
)

const (
	untitled = "New conversation"
	maxTitle = 60
)

// ErrGone is for a conversation that is not there any more.
var ErrGone = errors.New("this conversation was deleted")

// Store keeps the conversations.
type Store struct{ db *store.Store }

// New returns the conversations in the app's file.
func New(db *store.Store) *Store { return &Store{db} }

const summary = `SELECT id, title, lesson, language, updated, provider, model, effort, (SELECT COUNT(*) FROM messages WHERE thread = threads.id),
	COALESCE((SELECT substr(text, 1, 2000) FROM messages WHERE thread = threads.id AND role = 'learner' ORDER BY position LIMIT 1), '') FROM threads`

func scanSummary(scan func(...any) error) (Summary, error) {
	var s Summary
	var updated int64
	err := scan(&s.ID, &s.Title, &s.LessonID, &s.Language, &updated, &s.Provider, &s.Model, &s.Effort, &s.Count, &s.First)
	s.Updated = store.Time(updated)

	return s, err
}

// List returns the conversations, the newest first. An empty lessonID returns all of them.
func (s *Store) List(lessonID string) ([]Summary, error) {
	out := []Summary{}
	err := store.Each(s.db, func(scan func(...any) error) error {
		one, err := scanSummary(scan)
		out = append(out, one)

		return err
	}, summary+" WHERE ?1 = '' OR lesson = ?1 ORDER BY updated DESC, id", lessonID)

	return out, err
}

// Summary is the thread without its messages.
func (t Thread) Summary() Summary {
	s := Summary{ID: t.ID, Title: t.Title, LessonID: t.LessonID, Language: t.Language, Updated: t.Updated, Count: len(t.Messages), Choice: t.Choice}
	if i := slices.IndexFunc(t.Messages, func(m Message) bool { return m.Role == Learner }); i >= 0 {
		s.First = string([]rune(t.Messages[i].Text)[:min(2000, utf8.RuneCountInString(t.Messages[i].Text))])
	}

	return s
}

// Get returns a conversation.
func (s *Store) Get(id string) (Thread, error) { return Load(s.db, id) }

// Load returns a conversation.
func Load(from store.Reader, id string) (Thread, error) {
	t := Thread{Messages: []Message{}}
	head, err := scanSummary(from.QueryRow(summary+" WHERE id = ?", id).Scan)
	if errors.Is(err, sql.ErrNoRows) {
		return t, ErrGone
	}
	if err != nil {
		return t, fmt.Errorf("read the conversation: %w", err)
	}
	t.ID, t.Title, t.LessonID, t.Language, t.Updated, t.Choice = head.ID, head.Title, head.LessonID, head.Language, head.Updated, head.Choice
	err = store.Each(from, func(scan func(...any) error) error {
		var m Message
		var at int64
		err := scan(&m.ID, &m.Role, &m.Text, &at, &m.Spoken, &m.Error, &m.Provider)
		m.At = store.Time(at)
		t.Messages = append(t.Messages, m)

		return err
	}, "SELECT id, role, text, at, spoken, error, provider FROM messages WHERE thread = ? ORDER BY position", id)

	return t, err
}

// Put adds a whole conversation as it is.
func Put(tx *sql.Tx, t Thread) error {
	_, err := tx.Exec("INSERT INTO threads (id, title, lesson, language, updated, provider, model, effort) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
		t.ID, t.Title, t.LessonID, t.Language, store.Nano(t.Updated), t.Provider, t.Model, t.Effort)
	if err != nil {
		return err
	}
	for _, m := range t.Messages {
		if err := add(tx, t.ID, m); err != nil {
			return err
		}
	}

	return nil
}

func add(tx *sql.Tx, thread string, m Message) error {
	_, err := tx.Exec("INSERT INTO messages (thread, id, role, text, at, spoken, error, provider) VALUES (?, ?, ?, ?, ?, ?, ?, ?)",
		thread, m.ID, m.Role, m.Text, store.Nano(m.At), m.Spoken, m.Error, m.Provider)

	return err
}

// Create begins a conversation, or returns the one about the same thing that nobody has written in yet.
func (s *Store) Create(lessonID string, language curriculum.Language) (t Thread, err error) {
	err = s.db.Write(func(tx *sql.Tx) error {
		var id string
		err := tx.QueryRow("SELECT id FROM threads WHERE lesson = ? AND language = ? AND NOT EXISTS (SELECT 1 FROM messages WHERE thread = threads.id)", lessonID, language).Scan(&id)
		if err == nil {
			t, err = Load(tx, id)

			return err
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return err
		}
		t = Thread{ID: rand.Text(), Title: untitled, LessonID: lessonID, Language: language, Updated: time.Now().UTC(), Messages: []Message{}}

		return Put(tx, t)
	})

	return t, err
}

// Add keeps a message at the end of a conversation and returns it with its ID and time. The learner's first one gives the
// conversation its title.
func (s *Store) Add(id string, m Message) (Message, error) {
	m.ID, m.At = rand.Text(), time.Now().UTC()

	return m, s.db.Write(func(tx *sql.Tx) error {
		t, err := Load(tx, id)
		if err != nil {
			return err
		}
		if t.Title == untitled && m.Role == Learner {
			t.Title = title(m.Text)
		}
		if _, err := tx.Exec("UPDATE threads SET title = ?, updated = ? WHERE id = ?", t.Title, store.Nano(m.At), id); err != nil {
			return err
		}

		return add(tx, id, m)
	})
}

// Choose says who answers in a conversation from the next question on.
func (s *Store) Choose(id string, c Choice) error {
	c = c.Fitting()

	return s.db.Write(func(tx *sql.Tx) error {
		_, err := tx.Exec("UPDATE threads SET provider = ?2, model = ?3, effort = ?4 WHERE id = ?1", id, c.Provider, c.Model, c.Effort)

		return err
	})
}

// Answer keeps what the tutor said to the learner's last message, in place of what it said before.
func (s *Store) Answer(id string, m Message) (Message, error) {
	m.ID, m.At = rand.Text(), time.Now().UTC()

	return m, s.db.Write(func(tx *sql.Tx) error {
		done, err := tx.Exec("UPDATE threads SET updated = ? WHERE id = ?", store.Nano(m.At), id)
		if err != nil {
			return err
		}
		if n, err := done.RowsAffected(); err != nil || n == 0 {
			return errors.Join(err, ErrGone)
		}
		if err := dropAnswer(tx, id); err != nil {
			return err
		}

		return add(tx, id, m)
	})
}

// DropAnswer removes what the tutor said after the learner's last message.
func (s *Store) DropAnswer(id string) error {
	return s.db.Write(func(tx *sql.Tx) error { return dropAnswer(tx, id) })
}

func dropAnswer(tx *sql.Tx, id string) error {
	_, err := tx.Exec("DELETE FROM messages WHERE thread = ?1 AND position > (SELECT COALESCE(MAX(position), 0) FROM messages WHERE thread = ?1 AND role = ?2)", id, Learner)

	return err
}

// Rename changes a conversation's title.
func (s *Store) Rename(id, name string) error {
	if name = strings.TrimSpace(name); name == "" {
		return errors.New("a conversation needs a title")
	}

	return s.db.Write(func(tx *sql.Tx) error {
		done, err := tx.Exec("UPDATE threads SET title = ? WHERE id = ?", shorten(name), id)
		if err != nil {
			return err
		}
		if n, err := done.RowsAffected(); err != nil || n == 0 {
			return errors.Join(err, ErrGone)
		}

		return nil
	})
}

// Delete removes a conversation for good. Only when something was asked in it stays, for the statistics.
func (s *Store) Delete(id string) error {
	return s.db.Write(func(tx *sql.Tx) error {
		_, err := tx.Exec("INSERT INTO asked (at) SELECT at FROM messages WHERE thread = ? AND role = ?", id, Learner)
		if err == nil {
			_, err = tx.Exec("DELETE FROM threads WHERE id = ?", id)
		}

		return err
	})
}

// title is the first line of a question that has words in it.
func title(text string) string {
	for line := range strings.Lines(text) {
		if line = strings.Trim(line, "# \t\r\n"); line != "" && !strings.HasPrefix(line, "```") {
			return shorten(line)
		}
	}

	return untitled
}

func shorten(s string) string {
	runes := []rune(s)
	if len(runes) <= maxTitle {
		return s
	}
	cut := string(runes[:maxTitle])
	if i := strings.LastIndex(cut, " "); i > maxTitle/2 {
		cut = cut[:i]
	}

	return cut + "…"
}
