package app

import (
	"database/sql"
	"slices"
	"strings"
	"time"

	"github.com/otal-labs/low-level-learning/curriculum"
	"github.com/otal-labs/low-level-learning/internal/diff"
	"github.com/otal-labs/low-level-learning/internal/history"
	"github.com/otal-labs/low-level-learning/internal/memories"
	"github.com/otal-labs/low-level-learning/internal/render"
	"github.com/otal-labs/low-level-learning/internal/store"
	"github.com/otal-labs/low-level-learning/internal/work"
)

// History is what the learner's code and the memories were.
type History struct {
	db       *store.Store
	memories *memories.Store
}

// HistoryOf is whose history it is: a memory's, or the code's of a lesson in a language.
type HistoryOf struct {
	MemoryID string              `json:"memoryId"`
	LessonID string              `json:"lessonId"`
	Language curriculum.Language `json:"language"`
}

// DiffLine is a line of a comparison, ready to show.
type DiffLine struct {
	// Sign is "+" for a line that came, "-" for one that went, and empty for one that stayed.
	Sign string `json:"sign"`
	// Old and New are its numbers, 0 in the text that does not have it.
	Old int `json:"old"`
	New int `json:"new"`
	// Across is the number of what it was or became in the other text, 0 when it is only here.
	Across int `json:"across"`
	// Moved is its number in the other text when it only stands elsewhere now, and else 0.
	Moved int `json:"moved"`
	// HTML is the coloured line, safe to show. What changed inside of it is in mark elements.
	HTML string `json:"html"`
}

// Comparison is what a version changed.
type Comparison struct {
	// Says is that in one sentence, as HTML.
	Says  string     `json:"says"`
	Parts []DiffPart `json:"parts"`
}

// DiffPart is a file, or a field of a memory.
type DiffPart struct {
	Name  string     `json:"name"`
	Lines []DiffLine `json:"lines"`
}

func (h *History) kept(of HistoryOf) (list []history.Kept, first []history.Part, err error) {
	if of.MemoryID != "" {
		list, err = h.memories.Versions(of.MemoryID)

		return list, nil, err
	}
	_, v, err := open(of.LessonID, of.Language)
	if err != nil {
		return nil, nil, err
	}
	list, err = work.Versions(h.db, work.Place{Lesson: of.LessonID, Language: of.Language}, v.Starter)

	return list, work.Parts(v.Starter), err
}

// List returns the versions, the newest first.
func (h *History) List(of HistoryOf) ([]history.Version, error) {
	list, first, err := h.kept(of)
	history.Count(list, first)
	if of.MemoryID != "" {
		for i := range list {
			if i > 0 {
				first = list[i-1].Parts
			}
			list[i].Name = history.NameOfMemory(first, list[i].Parts, list[i].How)
		}
	}
	out := make([]history.Version, 0, len(list))
	for _, v := range slices.Backward(list) {
		out = append(out, v.Version)
	}

	return out, err
}

// Compare shows what a version changed. Without the one before it, that is everything.
func (h *History) Compare(of HistoryOf, id int64) (Comparison, error) {
	list, before, err := h.kept(of)
	out := Comparison{Parts: []DiffPart{}}
	if err != nil {
		return out, err
	}
	i := slices.IndexFunc(list, func(v history.Kept) bool { return v.ID == id })
	if i < 0 {
		return out, nil
	}
	if i > 0 {
		before = list[i-1].Parts
	}

	return Compared(of.Language, of.MemoryID != "", before, list[i].Parts, list[i].How), nil
}

// Compared says and shows what is different between two versions.
func Compared(language curriculum.Language, memory bool, before, after []history.Part, how history.How) Comparison {
	out := Comparison{Parts: []DiffPart{}}
	changes := history.Changes(before, after)
	if memory {
		out.Says = render.Inline(history.SaysOfMemory(before, after, how))
	} else {
		out.Says = render.Inline(history.Says(changes, how))
	}
	for _, c := range changes {
		name := ""
		if !memory {
			name = render.LanguageOf(c.Name, string(language))
		}
		out.Parts = append(out.Parts, DiffPart{Name: c.Name, Lines: coloured(name, c.Lines)})
	}

	return out
}

// coloured colours both texts as a whole, since a comment can begin lines before, and takes each line from its own.
func coloured(language string, lines []diff.Line) []DiffLine {
	var texts [2][]byte
	marks := [2]map[int][][2]int{{}, {}}
	for _, l := range lines {
		for side, n := range [2]int{l.Old, l.New} {
			if n > 0 {
				// One inside of a line, or before its end as Windows has it, would begin another line.
				texts[side] = append(append(texts[side], strings.ReplaceAll(l.Text, "\r", " ")...), '\n')
				marks[side][n] = l.Marks
			}
		}
	}
	old, now := render.Lines(language, string(texts[0]), marks[0]), render.Lines(language, string(texts[1]), marks[1])
	out := make([]DiffLine, 0, len(lines))
	for _, l := range lines {
		html := ""
		if l.New > 0 && l.New <= len(now) {
			html = now[l.New-1]
		} else if l.New == 0 && l.Old <= len(old) {
			html = old[l.Old-1]
		}
		out = append(out, DiffLine{Sign: string(l.Sign), Old: l.Old, New: l.New, Across: l.Across, Moved: l.Moved, HTML: html})
	}

	return out
}

// BringBackCode makes the code what it was in a version, and returns the files. What was there is a version then.
func (h *History) BringBackCode(lessonID string, language curriculum.Language, id int64) (map[string]string, error) {
	_, v, err := open(lessonID, language)
	if err != nil {
		return nil, err
	}
	p := work.Place{Lesson: lessonID, Language: language}
	files, err := work.Version(h.db, p, id)
	if err != nil {
		return nil, err
	}
	files = complete(files, v.Starter)

	return files, h.db.Write(func(tx *sql.Tx) error { return work.Replace(tx, p, files, v.Starter, history.Back, time.Now()) })
}

// StartOver makes the code what the exercise began with, and returns it. What was there is a version then.
func (h *History) StartOver(lessonID string, language curriculum.Language) (map[string]string, error) {
	_, v, err := open(lessonID, language)
	if err != nil {
		return nil, err
	}

	return v.Starter, h.db.Write(func(tx *sql.Tx) error {
		return work.Replace(tx, work.Place{Lesson: lessonID, Language: language}, v.Starter, v.Starter, history.Reset, time.Now())
	})
}

// BringBackMemory makes a memory what it was in a version, also when it was deleted.
func (h *History) BringBackMemory(id int64) (memories.Memory, error) { return h.memories.BringBack(id) }

// DeletedMemories returns those that can be brought back, the last one first.
func (h *History) DeletedMemories() ([]memories.Memory, error) { return h.memories.Gone() }
