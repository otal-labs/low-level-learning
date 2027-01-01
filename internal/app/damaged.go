package app

import (
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/egoist/mygo"

	"github.com/otal-labs/low-level-learning/curriculum"
	"github.com/otal-labs/low-level-learning/internal/file"
)

// FileDamaged is sent after a file was damaged and put aside. Fetch the sentences about it.
var FileDamaged = mygo.NewEvent[struct{}]("fileDamaged")

// damage is what the learner was not told yet about files that were damaged.
type damage struct {
	dir string

	mu     sync.Mutex
	untold []string
}

func (d *damage) watch() {
	found := func(path, moved string) {
		what := d.what(path)
		if what == "" {
			return
		}
		d.tell(what + " The damaged file is kept as " + filepath.Base(moved) + " in " + filepath.Dir(moved) + ".")
		_ = FileDamaged.Broadcast(struct{}{})
	}
	file.Damaged.Store(&found)
}

// tell keeps sentences for the learner, with their home folder as they know it.
func (d *damage) tell(sentences ...string) {
	home, _ := os.UserHomeDir()
	d.mu.Lock()
	defer d.mu.Unlock()
	for _, s := range sentences {
		if home != "" {
			s = strings.ReplaceAll(s, home+"/", "~/")
		}
		d.untold = append(d.untold, s)
	}
}

// what says in words what was lost, empty for a file that only saves time.
func (d *damage) what(path string) string {
	name, _ := filepath.Rel(d.dir, path)
	id := strings.TrimSuffix(filepath.Base(name), ".json")
	switch filepath.Dir(name) {
	case "chats":
		return "A conversation could not be read and is not in the list any more."
	case "work":
		lessonID, language, _ := strings.Cut(id, ".")
		title := lessonID
		if lesson, err := find(lessonID); err == nil {
			title = lesson.Title
		}

		return "Your " + map[curriculum.Language]string{curriculum.C: "C", curriculum.Cpp: "C++"}[curriculum.Language(language)] + " code of “" + title + "” could not be read, so it begins with the code of the exercise."
	}

	return map[string]string{
		"progress":      "Your ticks could not be read, so the course begins with none.",
		"settings":      "Your settings could not be read, so they are as they were at first.",
		"memories":      "The memories could not be read, so they are as they were at first.",
		"themes":        "Your own themes could not be read, so the page has the finished ones.",
		"anthropic-key": "Your key for Claude could not be read. Save it again.",
	}[id]
}

// Damaged returns what there is to say about damaged files, and says it once.
func (s *Settings) Damaged() []string {
	s.damage.mu.Lock()
	defer s.damage.mu.Unlock()
	untold := append([]string{}, s.damage.untold...)
	s.damage.untold = nil

	return untold
}
