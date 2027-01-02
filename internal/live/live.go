// Package live says something about code while it is being written: what the compiler would find wrong, what a name is, what a function
// takes. It asks clangd, which runs beside the app. Without it nothing else in the app is different.
package live

import (
	"context"
	"encoding/json"
	"errors"
	"maps"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/otal-labs/low-level-learning/curriculum"
	"github.com/otal-labs/low-level-learning/internal/proc"
	"github.com/otal-labs/low-level-learning/internal/toolchain"
)

const (
	// idleAfter is how long it stays without being asked.
	idleAfter = 10 * time.Minute
	// patience is how long an answer may take. Later it would be about something else.
	patience = 10 * time.Second
	// memoryKB bounds its addresses, as with the compiler: a template without an end would fill the computer.
	memoryKB = 4 << 20
	// crashes is how often it may end by itself before the app stops starting it again.
	crashes = 5
)

var (
	errGone = errors.New("clangd has ended")
	// ErrOld is code that was changed again since, so nobody waits for the answer.
	ErrOld = errors.New("the code was changed since")
)

// Code is the learner's files at one moment.
type Code struct {
	// Name tells one set of files apart from another, and Edit grows with each change of any.
	Name     string
	Edit     int
	Language curriculum.Language
	Files    map[string]string
	// Build is that of curriculum.Exercise.
	Build string
}

// Place is a place in a file, counted from 1 in the units of the editor.
type Place struct {
	File         string
	Line, Column int
}

// Help is clangd with the files it knows.
type Help struct {
	// Exe finds the program, and Log is the file for what it says when something is wrong with it.
	Exe func(context.Context) (string, error)
	Log string

	mu     sync.Mutex
	now    *server
	failed int
	closed bool
}

// server is one process and the one set of files that is open in it.
type server struct {
	*rpc
	stop context.CancelFunc
	idle *time.Timer
	pid  int

	// The rest belongs to who holds Help.mu.
	dir  folder
	code Code
	// versions are the edits in which each file that is open there was told last.
	versions map[string]int

	mu      sync.Mutex
	found   map[string]published // by address
	changed chan struct{}        // closed at the next message about a file
}

// shown is what a server was told last.
type shown struct {
	*server
	folder   folder
	versions map[string]int
}

// folder is where the learner's files are for clangd.
type folder string

type published struct {
	URI         string       `json:"uri"`
	Version     int          `json:"version"`
	Diagnostics []diagnostic `json:"diagnostics"`
	// idle is true when nothing more comes about it. The first list can still be from before a new #include was read.
	idle bool
}

type position struct {
	Line      int `json:"line"`
	Character int `json:"character"`
}

type span struct {
	Start position `json:"start"`
}

type diagnostic struct {
	Range    span   `json:"range"`
	Severity int    `json:"severity"`
	Code     string `json:"code"`
	Source   string `json:"source"`
	Message  string `json:"message"`
	Related  []struct {
		Message  string `json:"message"`
		Location struct {
			URI   string `json:"uri"`
			Range span   `json:"range"`
		} `json:"location"`
	} `json:"relatedInformation"`
}

// Close ends clangd for good.
func (h *Help) Close() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.closed = true
	h.end()
}

// end stops the process that runs. The caller holds mu.
func (h *Help) end() {
	if h.now == nil {
		return
	}
	h.now.idle.Stop()
	h.now.stop()
	<-h.now.done
	_ = os.RemoveAll(string(h.now.dir))
	h.now = nil
}

// start makes sure there is one that runs. The caller holds mu.
func (h *Help) start(ctx context.Context) error {
	if h.closed {
		return errGone
	}
	if h.now != nil {
		select {
		case <-h.now.done:
			h.failed++
			h.end()
		default:
			h.now.idle.Reset(idleAfter)

			return nil
		}
	}
	if h.failed >= crashes {
		return errGone
	}
	exe, err := h.Exe(ctx)
	if err != nil {
		return err
	}
	log, err := os.Create(h.Log)
	if err != nil {
		return err //nolint:wrapcheck // nobody reads it
	}
	defer log.Close() // it has its own after the start
	alive, stop := context.WithCancel(context.Background())
	command := append(proc.Limited(memoryKB), exe,
		// Only these two are asked where the system's headers are.
		"--query-driver="+toolchain.Compiler(curriculum.C)+","+toolchain.Compiler(curriculum.Cpp),
		"--background-index=0", "--clang-tidy=0", "--pch-storage=memory", "-j=3", "--limit-results=200", "--log=error")
	cmd := proc.Command(alive, log, command[0], command[1:]...)
	cmd.Dir = os.TempDir()
	// What the learner has set for another editor does not count here. The files that settings are in are our own.
	cmd.Env = append(slices.DeleteFunc(os.Environ(), func(v string) bool { return strings.HasPrefix(v, "CLANGD_FLAGS=") }), "XDG_CONFIG_HOME="+os.DevNull)
	s := &server{stop: stop, found: map[string]published{}, changed: make(chan struct{})}
	if err := s.begin(ctx, cmd); err != nil {
		stop()
		h.failed++

		return err
	}
	s.idle = time.AfterFunc(idleAfter, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		if h.now == s {
			h.end()
		}
	})
	h.now = s

	return nil
}

func (s *server) begin(ctx context.Context, cmd *exec.Cmd) error {
	in, err := cmd.StdinPipe()
	if err != nil {
		return err //nolint:wrapcheck // nobody reads it
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		return err //nolint:wrapcheck // nobody reads it
	}
	if err := proc.Begin(cmd); err != nil {
		return err //nolint:wrapcheck // nobody reads it
	}
	s.pid = cmd.Process.Pid
	s.rpc = newRPC(in, out, s.hear)
	go func() {
		<-s.done // its output has to be read to the end first
		s.stop()
		_ = cmd.Wait()
	}()
	// Who asked may have typed on. That is no failure, and the next question needs it too.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), patience)
	defer cancel()
	var ignored json.RawMessage
	err = s.ask(ctx, "initialize", map[string]any{"processId": nil, "rootUri": nil, "initializationOptions": map[string]any{"clangdFileStatus": true}, "capabilities": map[string]any{"textDocument": map[string]any{
		"publishDiagnostics": map[string]any{"relatedInformation": true},
		"hover":              map[string]any{"contentFormat": []string{"markdown"}},
		"completion":         map[string]any{"completionItem": map[string]any{"snippetSupport": false}},
		"signatureHelp":      map[string]any{"signatureInformation": map[string]any{"parameterInformation": map[string]any{"labelOffsetSupport": true}}},
	}}}, &ignored)
	if err != nil {
		return err
	}

	return s.tell("initialized", struct{}{})
}

// hear keeps what it says about the files.
func (s *server) hear(method string, params json.RawMessage) {
	var p published
	var status struct {
		State string `json:"state"`
	}
	if json.Unmarshal(params, &p) != nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	switch method {
	case "textDocument/publishDiagnostics":
	case "textDocument/clangd.fileStatus":
		_ = json.Unmarshal(params, &status)
		p = s.found[p.URI]
		if p.URI == "" {
			return
		}
		p.idle = status.State == "idle"
	default:
		return
	}
	s.found[p.URI] = p
	close(s.changed)
	s.changed = make(chan struct{})
}

// wait returns what it found in an edit of a file.
func (s *server) wait(ctx context.Context, uri string, version int) (published, error) {
	asked := false
	for {
		s.mu.Lock()
		p, changed := s.found[uri], s.changed
		s.mu.Unlock()
		if p.Version >= version && p.idle {
			if asked {
				return p, nil
			}
			// It says so too when it has read a changed #include, a moment before it looks at the code again with that. What is asked for now
			// is answered after that look.
			var ignored json.RawMessage
			if err := s.ask(ctx, "textDocument/documentHighlight", map[string]any{"textDocument": map[string]any{"uri": uri}, "position": position{}}, &ignored); ctx.Err() != nil {
				return p, err
			}
			asked = true

			continue
		}
		select {
		case <-changed:
		case <-s.done:
			return p, errGone
		case <-ctx.Done():
			return p, ctx.Err() //nolint:wrapcheck // the caller's own
		}
	}
}

// late ends a clangd that hangs: it did not answer, and was silent for longer than it ever is at work. The next question starts another.
func (s *server) late(err error) error {
	if errors.Is(err, context.DeadlineExceeded) && time.Since(time.Unix(0, s.heard.Load())) > patience {
		s.stop()
		<-s.done
	}

	return err
}

// show tells clangd what changed in the files.
func (h *Help) show(ctx context.Context, c Code) (*shown, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.now != nil && c.Edit < h.now.code.Edit {
		return nil, ErrOld
	}
	if err := h.start(ctx); err != nil {
		return nil, err
	}
	if err := h.now.show(c); err != nil {
		h.end() // it may know only half of it

		return nil, err
	}

	return &shown{h.now, h.now.dir, maps.Clone(h.now.versions)}, nil
}

func (s *server) show(c Code) error {
	commands := c.commands()
	// A file that is gone would still be found in the folder.
	same := slices.Equal(slices.Sorted(maps.Keys(c.Files)), slices.Sorted(maps.Keys(s.code.Files)))
	if s.dir == "" || c.Name != s.code.Name || !same || !slices.EqualFunc(commands, s.code.commands(), slices.Equal) {
		if err := s.move(c, commands); err != nil {
			return err
		}
	}
	headers := false
	for name, text := range c.Files {
		if was, known := s.code.Files[name]; known && was == text && s.versions[name] > 0 || slices.Contains(ours, path.Base(name)) {
			continue
		}
		if err := os.WriteFile(filepath.Join(string(s.dir), name), []byte(text), 0o600); err != nil {
			return err //nolint:wrapcheck // nobody reads it
		}
		headers = headers || isHeader(name)
	}
	for name, text := range c.Files {
		if !isHeader(name) && !isSource(name) {
			continue
		}
		at := s.dir.uri(name)
		switch version := s.versions[name]; {
		case version == 0:
			if err := s.tell("textDocument/didOpen", map[string]any{"textDocument": map[string]any{
				"uri": at, "languageId": string(c.Language), "version": c.Edit, "text": text,
			}}); err != nil {
				return err
			}
		case text != s.code.Files[name] || headers && isSource(name):
			if err := s.tell("textDocument/didChange", map[string]any{
				"textDocument": map[string]any{"uri": at, "version": c.Edit}, "contentChanges": []any{map[string]any{"text": text}},
				"wantDiagnostics": true, "forceRebuild": headers, // of clangd's own: a header on the disk is another one
			}); err != nil {
				return err
			}
		default:
			continue
		}
		s.versions[name] = c.Edit
	}
	s.code = c

	return nil
}

// move begins with other files, in a folder of their own.
func (s *server) move(c Code, commands [][]string) error {
	for name := range s.versions {
		if err := s.tell("textDocument/didClose", map[string]any{"textDocument": map[string]any{"uri": s.dir.uri(name)}}); err != nil {
			return err
		}
	}
	_ = os.RemoveAll(string(s.dir))
	s.code, s.versions, s.dir = Code{}, map[string]int{}, ""
	dir, err := toolchain.Folder()
	if err != nil {
		return err //nolint:wrapcheck // nobody reads it
	}
	s.dir = folder(dir)
	type command struct {
		Directory string   `json:"directory"`
		File      string   `json:"file"`
		Arguments []string `json:"arguments"`
	}
	all := make([]command, 0, len(commands))
	for _, arguments := range commands {
		all = append(all, command{dir, arguments[len(arguments)-1], arguments})
	}
	list, err := json.Marshal(all)
	if err != nil {
		return err //nolint:wrapcheck // nobody reads it
	}
	for name := range c.Files {
		if !filepath.IsLocal(name) {
			return errors.New(name + " is not a file name")
		}
		if err := os.MkdirAll(filepath.Dir(filepath.Join(dir, name)), 0o700); err != nil {
			return err //nolint:wrapcheck // nobody reads it
		}
	}

	// It would read the whole standard library for names that are not included, for three times the work and twice the memory.
	return errors.Join(os.WriteFile(filepath.Join(dir, ".clangd"), []byte("Index:\n  StandardLibrary: No\n"), 0o600),
		os.WriteFile(filepath.Join(dir, "compile_commands.json"), list, 0o600))
}

// ours are the files that clangd takes its settings from. One of the learner's would change what it says, and Run does not read them.
var ours = []string{".clangd", "compile_commands.json", "compile_flags.txt"}

func (f folder) uri(name string) string {
	return (&url.URL{Scheme: "file", Path: f.path() + "/" + name}).String()
}

// path is the folder as an address has it, which begins with a / also in front of a drive of Windows.
func (f folder) path() string { return "/" + strings.TrimPrefix(filepath.ToSlash(string(f)), "/") }

// name is the learner's file at an address, empty for one of the system.
func (f folder) name(uri string) string {
	u, err := url.Parse(uri)
	if err != nil {
		return ""
	}
	folder := f.path() + "/"
	if len(u.Path) < len(folder) || !strings.EqualFold(u.Path[:len(folder)], folder) { // a drive can be c: and C:
		return ""
	}

	return u.Path[len(folder):]
}

func isSource(name string) bool { return slices.Contains([]string{".c", ".cpp"}, path.Ext(name)) }
func isHeader(name string) bool { return slices.Contains([]string{".h", ".hpp"}, path.Ext(name)) }

var (
	makeFlags   = regexp.MustCompile(`(?:^|\s)(-(?:D|I|std=|Wall|Wextra)[^\s$]*)`)
	definitions = regexp.MustCompile(`(?s)target_compile_definitions\(\s*\S+(.*?)\)`)
	definition  = regexp.MustCompile(`\b[A-Z_][A-Z0-9_]*(?:=(?:"[^"]*"|\S+))?`)
)

// commands are how each source is compiled, its name last.
func (c Code) commands() [][]string {
	flags := toolchain.Flags(toolchain.Program{Language: c.Language, Files: c.Files, Build: c.Build})
	// A build of the learner's own decides the flags. It is read and not run: what is not found here only means that less is said.
	if c.Build != "" {
		flags = slices.DeleteFunc(flags, func(f string) bool { return strings.HasPrefix(f, "-W") })
		folders := map[string]bool{}
		for name, text := range c.Files {
			switch {
			case isHeader(name):
				for dir := path.Dir(name); !folders[dir]; dir = path.Dir(dir) {
					folders[dir] = true
				}
			case path.Base(name) == "Makefile":
				for _, m := range makeFlags.FindAllStringSubmatch(text, -1) {
					flags = append(flags, m[1])
				}
			case path.Base(name) == "CMakeLists.txt":
				for _, m := range definitions.FindAllStringSubmatch(text, -1) {
					for _, d := range definition.FindAllString(m[1], -1) {
						if !slices.Contains([]string{"PRIVATE", "PUBLIC", "INTERFACE"}, d) {
							flags = append(flags, "-D"+d)
						}
					}
				}
			}
		}
		for _, dir := range slices.Sorted(maps.Keys(folders)) {
			flags = append(flags, "-I"+dir)
		}
	}
	flags = slices.Concat(flags, toolchain.ClangFlags)
	var all [][]string
	for _, name := range slices.Sorted(maps.Keys(c.Files)) {
		if isSource(name) {
			all = append(all, slices.Concat(flags, []string{name}))
		}
	}

	return all
}
