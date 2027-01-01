// Package settings keeps what the learner chose.
package settings

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/otal-labs/low-level-learning/internal/store"
)

// ProviderID names a tutor.
type ProviderID string

// The tutors.
const (
	Local     ProviderID = "local"
	Claude    ProviderID = "claude"    // the Claude Code program with the learner's own login
	Anthropic ProviderID = "anthropic" // the API with the learner's own key
)

// Effort is how long a tutor thinks before it answers.
type Effort string

// The efforts, as Anthropic calls them. Usual is what a tutor has that nobody set one for, or that has none.
const (
	Usual     Effort = ""
	Low       Effort = "low"
	Medium    Effort = "medium"
	High      Effort = "high"
	ExtraHigh Effort = "xhigh"
	Max       Effort = "max"
)

// Off and On are what the local tutor has: it thinks or it does not. Usual is On for it. A model server of the learner's own can have some of
// the levels above too.
const (
	Off Effort = "off"
	On  Effort = "on"
)

// Has says whether a tutor can be asked to think like that.
func (p ProviderID) Has(e Effort) bool {
	switch e {
	case Usual:
		return true
	case Off, On:
		return p == Local
	case Low, Medium, High, ExtraHigh, Max:
		return true
	}

	return false
}

// Theme is the colours of the window.
type Theme string

// The themes.
const (
	System Theme = "system"
	Light  Theme = "light"
	Dark   Theme = "dark"
)

// Settings are the learner's choices.
type Settings struct {
	Provider ProviderID `json:"provider"`
	Theme    Theme      `json:"theme"`
	// Day and Night are the IDs of the themes that Light and Dark show, which the page knows.
	Day   string `json:"day"`
	Night string `json:"night"`
	// ServerURL is a llama-server that runs already. Empty has the app start its own.
	ServerURL string `json:"serverUrl"`
	// ModelsDir is where the models are. Empty is the app's own folder.
	ModelsDir string `json:"modelsDir"`
	// ClaudeModel is a model's ID, ClaudePath the program, empty to look in the usual places.
	ClaudeModel string `json:"claudeModel"`
	ClaudePath  string `json:"claudePath"`
	// ClaudeEffort is what new conversations with Claude begin with.
	ClaudeEffort Effort `json:"claudeEffort"`
	// LocalEffort is whether the local tutor thinks in new conversations.
	LocalEffort Effort `json:"localEffort"`
	// ShowWork sends the learner's code, messages and terminal with a question.
	ShowWork bool `json:"showWork"`
	// Microphone and Speaker are device IDs, empty for the system's choice.
	Microphone string `json:"microphone"`
	Speaker    string `json:"speaker"`
	// Headphones is true when the microphone does not hear the tutor, so that talking over it can stop it. With speakers the
	// microphone waits until the tutor has spoken.
	Headphones bool `json:"headphones"`
	// SpeakSpeed is 1 for the voice's own speed.
	SpeakSpeed float64 `json:"speakSpeed"`
	// LookAgain offers questions of finished lessons on the home page.
	LookAgain bool `json:"lookAgain"`
}

// Defaults are what a new installation starts with.
func Defaults() Settings {
	return Settings{Provider: Local, Theme: System, Day: "paper", Night: "charcoal", ClaudeModel: "claude-opus-5-6", ClaudeEffort: Medium, LocalEffort: On, ShowWork: true, Headphones: true, SpeakSpeed: 1, LookAgain: true}
}

// Store keeps the settings.
type Store struct{ db *store.Store }

// New returns the settings in the app's file.
func New(db *store.Store) *Store { return &Store{db} }

// name is what the settings are kept under, as JSON, so that a new setting needs no change of the file.
const name = "settings"

// Get reads the settings. One that was never saved is the default.
func (s *Store) Get() (Settings, error) { return Load(s.db) }

// Load reads the settings.
func Load(from store.Reader) (Settings, error) {
	v := Defaults()
	kept, found, err := store.Kept(from, name)
	if err != nil || !found {
		return v, err
	}
	if err := json.Unmarshal([]byte(kept), &v); err != nil {
		return Defaults(), fmt.Errorf("read the settings: %w", err)
	}

	return v, nil
}

// Put keeps settings as they are.
func Put(tx *sql.Tx, v Settings) error {
	text, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("save the settings: %w", err)
	}

	return store.Keep(tx, name, string(text))
}

// whole is a path as it is typed in a terminal, where ~ is the home folder.
func whole(path string) string {
	path = strings.TrimSpace(path)
	home, err := os.UserHomeDir()
	if rest, ok := strings.CutPrefix(path, "~/"); ok && err == nil {
		return filepath.Join(home, rest)
	}

	return path
}

// Save replaces the settings.
func (s *Store) Save(v Settings) error {
	if v.Provider != Local && v.Provider != Claude && v.Provider != Anthropic || v.Theme != System && v.Theme != Light && v.Theme != Dark {
		return errors.New("these settings have a tutor or a theme that does not exist")
	}
	if !Claude.Has(v.ClaudeEffort) || !Local.Has(v.LocalEffort) {
		return errors.New("these settings have an effort that does not exist")
	}
	if v.SpeakSpeed < 0.5 || v.SpeakSpeed > 2 {
		return errors.New("the voice's speed is between 0.5 and 2")
	}
	v.ServerURL, v.ModelsDir, v.ClaudePath = strings.TrimSpace(v.ServerURL), whole(v.ModelsDir), whole(v.ClaudePath)
	if v.ServerURL != "" && !strings.Contains(v.ServerURL, "://") {
		v.ServerURL = "http://" + v.ServerURL
	}
	for _, path := range []string{v.ModelsDir, v.ClaudePath} {
		if path != "" && !filepath.IsAbs(path) {
			return fmt.Errorf("%q is not a whole path. One begins with / or ~/", path)
		}
	}

	return s.db.Write(func(tx *sql.Tx) error { return Put(tx, v) })
}
