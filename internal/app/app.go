package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"

	"github.com/otal-labs/low-level-learning/internal/chat"
	"github.com/otal-labs/low-level-learning/internal/memories"
	"github.com/otal-labs/low-level-learning/internal/secret"
	"github.com/otal-labs/low-level-learning/internal/settings"
	"github.com/otal-labs/low-level-learning/internal/store"
	"github.com/otal-labs/low-level-learning/internal/themes"
	"github.com/otal-labs/low-level-learning/internal/toolchain"
	"github.com/otal-labs/low-level-learning/internal/tools"
	"github.com/otal-labs/low-level-learning/internal/tutor/anthropic"
	"github.com/otal-labs/low-level-learning/internal/tutor/claude"
	"github.com/otal-labs/low-level-learning/internal/tutor/local"
	"github.com/otal-labs/low-level-learning/internal/updates"
	"github.com/otal-labs/low-level-learning/internal/work"
)

// App is every service with what they share.
type App struct {
	Course    *Course
	Runner    *Runner
	Tutor     *Tutor
	Settings  *Settings
	Memories  *Memories
	History   *History
	Stats     *Stats
	Again     *Again
	Themes    *Themes
	Voice     *Voice
	Downloads *Downloads
	Find      *Find
	Updates   *Updates
	Live      *Live
	System    *System

	db     *store.Store
	dir    string
	copies sync.WaitGroup
	quit   chan struct{}
}

// New makes the services over a folder. It starts nothing, and ends what an app that was killed left running.
func New(dir string) (*App, error) {
	logs := filepath.Join(dir, "logs")
	work := filepath.Join(dir, "claude") // stays empty: Claude Code runs there and sees no project
	if err := errors.Join(os.MkdirAll(work, 0o700), os.MkdirAll(logs, 0o700)); err != nil {
		return nil, fmt.Errorf("make the app's folder: %w", err)
	}
	_ = os.Chmod(dir, 0o700) // the window makes it for everybody to look into

	if runtime.GOOS == "windows" { // a program with a window has nowhere else to write to there
		if said, err := os.Create(filepath.Join(logs, "app.log")); err == nil {
			log.SetOutput(said)
		}
	}
	toolchain.Clear(false)
	harm := &damage{dir: dir}
	harm.watch()
	rolledBack := mygo.Updater.RolledBack()
	if rolledBack != "" {
		harm.tell("Version " + rolledBack + " did not start, so the app went back to the one before. It waits for the next version.")
	}
	db, said, err := store.Open(filepath.Join(dir, "data.db"), rolledBack != "")
	if err != nil {
		return nil, err
	}
	harm.tell(said...)
	if said, err = takeOver(db, dir); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	harm.tell(said...)
	course := &Course{db: db}
	choices := settings.New(db)
	notes, err := memories.New(db)
	if err != nil {
		return nil, errors.Join(err, db.Close())
	}
	t := &Tutor{course: course, chats: chat.New(db), settings: choices, memories: notes, busy: map[string]*turn{}}
	t.forget = func(id string) error { return errors.Join(forgetOlder(dir, id), db.DeleteInCopies("threads", id)) }
	chosen := func() settings.Settings { v, _ := choices.Get(); return v }
	t.claude = claude.New(claude.Config{
		Exe: func() string { return chosen().ClaudePath },
		Dir: work, Changed: tutorChanged,
	})
	shares, err := dataFolders()
	if err != nil {
		return nil, err
	}
	var own []string
	for _, share := range shares {
		own = append(own, filepath.Join(share, mygo.App.Name()))
	}
	files := &tools.Store{Proven: filepath.Join(dir, "proven.json"), Folders: func() []string {
		if set := filepath.Clean(strings.TrimSpace(chosen().ModelsDir)); filepath.IsAbs(set) {
			if filepath.Base(set) == "models" { // the folder they see the models in, inside of such a one
				set = filepath.Dir(set)
			}

			return append([]string{set}, own...)
		}

		return own
	}}
	t.local = local.New(local.Config{URL: func() string { return chosen().ServerURL }, Files: files, Dir: logs, Changed: tutorChanged})
	t.key = secret.New(filepath.Join(dir, "anthropic-key.json"))
	t.api = anthropic.New(anthropic.Config{Key: t.key.Load, Changed: tutorChanged})
	t.voice = &Voice{tutor: t, speech: &speech{files: files, dir: logs}, now: Call{State: CallOff}}

	u := &Updates{manager: updates.New(updates.MyGo{}, func(s updates.Status) { _ = UpdateChanged.Broadcast(s) })}
	u.ctx, u.cancel = context.WithCancel(context.Background())
	a := &App{
		Course: course, Runner: &Runner{Course: course}, Tutor: t, Settings: &Settings{store: choices, tutor: t, damage: harm},
		Memories: &Memories{store: notes}, History: &History{db: db, memories: notes}, Stats: &Stats{db: db}, Again: &Again{db: db}, Themes: &Themes{store: themes.New(db)}, Voice: t.voice, Downloads: &Downloads{files: files, came: t.came},
		Find: &Find{chats: t.chats, course: lessons}, Updates: u, Live: newLive(files, filepath.Join(logs, "live.log")), System: &System{},
		db: db, dir: dir, quit: make(chan struct{}),
	}
	u.doing = a.doing

	return a, nil
}

// dataFolders are where programs keep their data: first where new files go, and then the usual place, which has those from before
// XDG_DATA_HOME was set.
func dataFolders() ([]string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("find the home folder: %w", err)
	}
	usual := filepath.Join(home, dataHome)
	if set := filepath.Clean(os.Getenv("XDG_DATA_HOME")); filepath.IsAbs(set) && set != usual {
		return []string{set, usual}, nil
	}

	return []string{usual}, nil
}

// Begin starts what goes on beside the page once there is a window.
func (a *App) Begin() {
	if shares, err := dataFolders(); err == nil {
		tools.Clear(filepath.Join(shares[0], mygo.App.Name()))
	}
	a.Updates.watch()
	_ = os.Remove(filepath.Join(a.dir, "update-token.json")) // up to 0.1.7 the releases needed one
	if err := putAway(a.db, a.dir); err != nil {
		log.Print(err) // they are in nobody's way, and the next start tries again
	}
	a.copies.Go(func() { _, _ = a.Find.Search("a", "") }) // so that the first search finds everything read
	a.copies.Go(func() {
		if err := a.db.Write(func(tx *sql.Tx) error { return work.Thin(tx, time.Now().AddDate(0, 0, -28)) }); err != nil {
			log.Print(err)
		}
		for {
			if err := a.db.Copy(); err != nil {
				log.Print(err)
			}
			select {
			case <-a.quit:
				return
			case <-time.After(time.Hour):
			}
		}
	})
}

func tutorChanged() { _ = TutorChanged.Broadcast(struct{}{}) }

// Close stops everything that runs beside the app.
func (a *App) Close() {
	a.Voice.End()
	a.Downloads.closeAll()
	a.Tutor.stopAll()
	var wg sync.WaitGroup
	wg.Go(a.Tutor.claude.Close)
	wg.Go(a.Tutor.local.Stop)
	wg.Go(a.Voice.speech.close)
	wg.Go(a.Updates.close)
	wg.Go(a.Live.help.Close)
	wg.Go(func() { toolchain.Clear(true) })
	close(a.quit)
	wg.Go(a.copies.Wait)
	wg.Wait()
	if err := a.db.Close(); err != nil {
		log.Print(err)
	}
}

// Settings is the learner's choices.
type Settings struct {
	store  *settings.Store
	tutor  *Tutor
	damage *damage
}

// Get returns the settings.
func (s *Settings) Get() (settings.Settings, error) { return s.store.Get() }

// Save replaces the settings.
func (s *Settings) Save(v settings.Settings) error {
	before, _ := s.store.Get()
	if err := s.store.Save(v); err != nil {
		return err
	}
	s.tutor.voice.changed(before, v)
	if v.Provider != before.Provider || v.ClaudePath != before.ClaudePath || v.ServerURL != before.ServerURL || v.ModelsDir != before.ModelsDir {
		defer s.tutor.Look() // one that is not the first choice may be in use in a conversation

		return s.tutor.Start("")
	}

	return nil
}

// Memories is the standing instructions.
type Memories struct{ store *memories.Store }

// List returns every memory.
func (m *Memories) List() ([]memories.Memory, error) { return m.store.List() }

// Save adds a memory when its ID is empty, or replaces the one with its ID.
func (m *Memories) Save(v memories.Memory) (memories.Memory, error) { return m.store.Save(v) }

// Delete removes a memory. Its history can bring it back.
func (m *Memories) Delete(id string) error { return m.store.Delete(id) }

// Themes is the learner's own themes.
type Themes struct{ store *themes.Store }

// List returns every theme.
func (t *Themes) List() ([]themes.Palette, error) { return t.store.List() }

// Save adds a theme when its ID is empty, or replaces the one with its ID.
func (t *Themes) Save(p themes.Palette) (themes.Palette, error) { return t.store.Save(p) }

// Delete removes a theme for good.
func (t *Themes) Delete(id string) error { return t.store.Delete(id) }

// Folder is where the app keeps its files.
func Folder() (string, error) { return mygo.App.Path(mygo.PathUserData) }
