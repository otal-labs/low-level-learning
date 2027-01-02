// Package curriculum holds the stages and their lessons, built into the program. docs/ARCHITECTURE.md describes
// the format.
package curriculum

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"
	"sync"
)

//go:embed all:01-c-basics all:02-algorithms-and-recursion all:03-memory all:04-c-systems all:05-cpp-bridge all:06-modern-cpp all:07-design-and-concurrency all:08-os-and-networking all:practical-bridge
var files embed.FS

// order is the stages' folders, in the order they are shown.
var order = []string{
	"01-c-basics", "02-algorithms-and-recursion", "03-memory", "04-c-systems", "05-cpp-bridge", "06-modern-cpp",
	"07-design-and-concurrency", "08-os-and-networking", "practical-bridge",
}

// Language is one a lesson can be taught in.
type Language string

// The languages.
const (
	C   Language = "c"
	Cpp Language = "cpp"
)

// Languages are both, in the order they are shown.
var Languages = []Language{C, Cpp}

// Lesson is what the app knows about a lesson before it is opened.
type Lesson struct {
	// ID is its folder's name and the key of the learner's saved progress, so it never changes once released.
	ID      string `json:"id"`
	Stage   string `json:"stage"`
	Title   string `json:"title"`
	Summary string `json:"summary"`
	Minutes int    `json:"minutes"`
	// Languages are those the lesson has a version in: one or both.
	Languages []Language `json:"languages"`
}

// Stage is a group of lessons. Its ID is its folder's name.
type Stage struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Summary string `json:"summary"`
	// Highlighted marks the practical bridge, which runs beside the other stages.
	Highlighted bool     `json:"highlighted"`
	Lessons     []Lesson `json:"lessons"`
}

// Check runs the program once and compares what it prints.
type Check struct {
	Name   string   `json:"name"`
	Stdin  string   `json:"stdin"`
	Args   []string `json:"args"`
	Stdout string   `json:"stdout"`
}

// Question is one of the quiz. Answer is the index of the right option.
type Question struct {
	Question string   `json:"question"`
	Options  []string `json:"options"`
	Answer   int      `json:"answer"`
	Why      string   `json:"why"`
	// Memory is a drawing of memory, as in a lesson.
	Memory json.RawMessage `json:"memory,omitempty"`
}

// Exercise is what the learner writes.
type Exercise struct {
	Title string `json:"title"`
	Task  string `json:"task"`
	// Build is empty to compile every source file, or "make" or "cmake".
	Build string `json:"build"`
	// Sanitizer is empty for address and undefined, or "thread".
	Sanitizer string     `json:"sanitizer"`
	Checks    []Check    `json:"checks"`
	Hints     []string   `json:"hints"`
	Quiz      []Question `json:"quiz"`
}

// Version is a lesson in one language.
type Version struct {
	Text     string   `json:"text"`
	Exercise Exercise `json:"exercise"`
	// Starter and Solution are files by their path.
	Starter  map[string]string `json:"starter"`
	Solution map[string]string `json:"-"`
}

// Stages returns the stages in order.
var Stages = sync.OnceValues(func() ([]Stage, error) { return load(files) })

func load(fsys fs.FS) ([]Stage, error) {
	seen := map[string]bool{}
	stages := make([]Stage, 0, len(order))
	for _, folder := range order {
		var s struct {
			Stage
			Lessons []string `json:"lessons"`
		}
		if err := readJSON(fsys, folder+"/stage.json", &s); err != nil {
			return nil, err
		}
		stage := s.Stage
		stage.ID, stage.Lessons = folder, make([]Lesson, 0, len(s.Lessons))
		for _, id := range s.Lessons {
			if seen[id] {
				return nil, fmt.Errorf("lesson %q is there twice", id)
			}
			seen[id] = true
			lesson := Lesson{}
			if err := readJSON(fsys, path.Join(stage.ID, id, "lesson.json"), &lesson); err != nil {
				return nil, err
			}
			lesson.ID, lesson.Stage, lesson.Languages = id, stage.ID, nil
			for _, l := range Languages {
				if _, err := fs.Stat(fsys, path.Join(stage.ID, id, string(l), "lesson.md")); err == nil {
					lesson.Languages = append(lesson.Languages, l)
				}
			}
			if len(lesson.Languages) == 0 {
				return nil, fmt.Errorf("lesson %q has no version", id)
			}
			stage.Lessons = append(stage.Lessons, lesson)
		}
		stages = append(stages, stage)
	}

	return stages, nil
}

// Find returns the lesson with an ID.
func Find(stages []Stage, id string) (Lesson, bool) {
	for _, stage := range stages {
		for _, lesson := range stage.Lessons {
			if lesson.ID == id {
				return lesson, true
			}
		}
	}

	return Lesson{}, false
}

// Open reads a lesson's version in a language.
func Open(lesson Lesson, language Language) (Version, error) {
	dir := path.Join(lesson.Stage, lesson.ID, string(language))
	text, err := files.ReadFile(dir + "/lesson.md")
	if err != nil {
		return Version{}, fmt.Errorf("lesson %q has no version in %q", lesson.ID, language)
	}
	v := Version{Text: forSystem(string(text), System)}
	if err := readJSON(files, dir+"/exercise.json", &v.Exercise); err != nil {
		return v, err
	}
	var starterErr, solutionErr error
	v.Starter, starterErr = readDir(dir + "/starter")
	v.Solution, solutionErr = readDir(dir + "/solution")

	return v, errors.Join(starterErr, solutionErr)
}

func readDir(dir string) (map[string]string, error) {
	out := map[string]string{}
	err := fs.WalkDir(files, dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := files.ReadFile(p)
		out[strings.TrimPrefix(p, dir+"/")] = string(data)

		return err
	})
	if err != nil {
		return nil, fmt.Errorf("read the lesson: %w", err)
	}

	return out, nil
}

func readJSON(fsys fs.FS, name string, v any) error {
	data, err := fs.ReadFile(fsys, name)
	if err != nil {
		return fmt.Errorf("read the curriculum: %w", err)
	}
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}

	return nil
}
