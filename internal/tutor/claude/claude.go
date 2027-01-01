// Package claude answers with Claude Code, the learner's own installed program, signed in the way they chose there: a plan or a key.
// The program signs itself in: no credential is read or kept here, and none of its ways to sign in is taken away.
package claude

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/otal-labs/low-level-learning/internal/chat"
	"github.com/otal-labs/low-level-learning/internal/proc"
	"github.com/otal-labs/low-level-learning/internal/tutor"
)

const (
	idleTimeout   = 15 * time.Minute
	statusTimeout = 20 * time.Second
	// maxContext, in tokens, is when a conversation begins again with a shorter past.
	maxContext = 120_000
	// maxPast is how many characters of it a new process is told.
	maxPast = 60_000
)

// Config is where the choices come from. They are read for every answer, so a changed one counts at once.
type Config struct {
	// Exe is the program's path from the settings, empty to look in the usual places.
	Exe func() string
	// Dir is an empty folder to run in, so that no project is in view.
	Dir string
	// Changed is called after Status changed.
	Changed func()
}

// Provider keeps one process for each conversation, so that starting it and reading the instructions is paid for once.
type Provider struct {
	cfg Config

	mu       sync.Mutex
	sessions map[string]*session
	status   tutor.Status
	closed   bool
}

// New returns the provider. It starts nothing yet.
func New(cfg Config) *Provider {
	return &Provider{cfg: cfg, sessions: map[string]*session{}, status: tutor.Status{State: tutor.Off}}
}

func (p *Provider) exe() (string, error) {
	home, _ := os.UserHomeDir()
	if set := strings.TrimSpace(p.cfg.Exe()); set != "" {
		if _, err := os.Stat(set); err != nil {
			return "", fmt.Errorf("Claude Code is not at %s. Correct the path in the settings, under This app, or leave it empty to have it looked for", set) //nolint:staticcheck // a sentence for the learner
		}

		return program(set)
	}
	for _, place := range places {
		if rest, ok := strings.CutPrefix(place, "~"); ok {
			place = filepath.Join(home, rest)
		}
		if _, err := os.Stat(place); err == nil {
			return program(place)
		}
	}
	if place := onPath(); place != "" {
		return program(place)
	}

	return "", errNotInstalled
}

// Status is whether it can answer, as far as is known.
func (p *Provider) Status() tutor.Status {
	p.mu.Lock()
	defer p.mu.Unlock()

	return p.status
}

func (p *Provider) setStatus(s tutor.Status) {
	p.mu.Lock()
	changed := p.status != s
	p.status = s
	p.mu.Unlock()
	if changed {
		p.cfg.Changed()
	}
}

// Start is Look for somebody who waits for it.
func (p *Provider) Start() {
	p.setStatus(tutor.Status{State: tutor.Starting, Detail: "Looking for Claude Code"})
	p.Look()
}

// Look looks for the program and asks whether it is signed in, which reaches no model.
func (p *Provider) Look() {
	account, err := p.check()
	if err != nil {
		p.setStatus(tutor.Status{State: tutor.Failed, Detail: tutor.Sentence(err)})

		return
	}
	p.setStatus(tutor.Status{State: tutor.Ready, Detail: account})
}

// signedIn is what the program says about itself.
type signedIn struct {
	LoggedIn         bool   `json:"loggedIn"`
	AuthMethod       string `json:"authMethod"`
	APIKeySource     string `json:"apiKeySource"`
	SubscriptionType string `json:"subscriptionType"`
}

// account says who pays, in words, empty when the program does not tell.
func (a signedIn) account() string {
	switch {
	case a.AuthMethod == "api_key" || a.APIKeySource != "" && a.APIKeySource != "none":
		return "Claude Code uses an API key it found on this computer. Every message is billed to that key."
	case a.SubscriptionType != "":
		return "Claude Code is signed in with your " + strings.ToUpper(a.SubscriptionType[:1]) + a.SubscriptionType[1:] + " plan."
	}

	return ""
}

func (p *Provider) check() (account string, err error) {
	exe, err := p.exe()
	if err != nil {
		return "", err
	}
	ctx, cancel := context.WithTimeout(context.Background(), statusTimeout)
	defer cancel()
	out, err := p.command(ctx, exe, "auth", "status").Output()
	var a signedIn
	if json.Unmarshal(out, &a) != nil {
		if err != nil {
			return "", fmt.Errorf("Claude Code did not start: %s", startError(err)) //nolint:staticcheck // a sentence for the learner
		}

		return "", errors.New("Claude Code's answer was not understood. Update it: claude update") //nolint:staticcheck // likewise
	}
	if !a.LoggedIn {
		return "", signedOut(exe)
	}

	return a.account(), nil
}

func startError(err error) string {
	var e *exec.Error
	if errors.As(err, &e) {
		return e.Err.Error()
	}

	return err.Error()
}

func (p *Provider) command(ctx context.Context, exe string, args ...string) *exec.Cmd {
	cmd := exec.CommandContext(ctx, exe, args...)
	cmd.Dir = p.cfg.Dir
	cmd.Env = childEnv(os.Environ())
	cmd.WaitDelay = 2 * time.Second
	proc.Quiet(cmd)

	return cmd
}

// notOurs are mostly set by a Claude Code session that started this app. A program that has them acts as part of it.
var notOurs = []string{
	"CLAUDECODE", "CLAUDE_CODE_SESSION_ID", "CLAUDE_CODE_HOST_SESSION_ID", "CLAUDE_CODE_CHILD_SESSION", "CLAUDE_CODE_SESSION_ATTENDED",
	"CLAUDE_CODE_MESSAGING_SOCKET", "CLAUDE_CODE_MESSAGING_TOKEN", "CLAUDE_CODE_EXECPATH", "CLAUDE_CODE_DESKTOP_APP_VERSION",
	"CLAUDE_CODE_ENTRYPOINT", "CLAUDE_EFFORT", "CLAUDE_PID", "CLAUDE_AGENT_SDK_VERSION",
	"CLAUDE_CODE_EFFORT_LEVEL", // the learner's own, which would count more than what is picked in the app
}

// childEnv is the learner's own environment, a key or another service for Claude in it too, without those.
func childEnv(host []string) []string {
	out := make([]string, 0, len(host)+4)
	for _, kv := range host {
		if name, _, _ := strings.Cut(kv, "="); !slices.Contains(notOurs, strings.ToUpper(name)) {
			out = append(out, kv)
		}
	}

	return append(out, "CLAUDE_CODE_ENTRYPOINT=low-level-learning", "CLAUDE_CODE_DISABLE_CLAUDE_MDS=1", "DISABLE_AUTOUPDATER=1",
		"CLAUDE_CODE_MAX_RETRIES=4") // it would try ten times and stay silent for minutes: four are over after nine seconds
}

// Answer sends the question to the conversation's process, starting one when there is none that knows the conversation.
func (p *Provider) Answer(ctx context.Context, r tutor.Request, show func(string)) error {
	shown := false
	ask := func() error {
		s, err := p.session(r)
		if err != nil {
			return err
		}

		return s.turn(ctx, r, func(answer string) { shown = true; show(answer) })
	}
	err := ask()
	if errors.Is(err, errStopped) && !shown {
		err = ask() // the process ended while nobody used it, and that shows only now
	}
	if errors.Is(err, errSignedOut) {
		if exe, missing := p.exe(); missing == nil {
			err = signedOut(exe)
		}
	}
	switch {
	case err == nil:
		p.setStatus(tutor.Status{State: tutor.Ready})
	case errors.Is(err, errSignedOut), errors.Is(err, errNotInstalled):
		p.setStatus(tutor.Status{State: tutor.Failed, Detail: tutor.Sentence(err)})
	}

	return err
}

// Warm starts the process for a conversation before the next question. The request has only what was said already.
func (p *Provider) Warm(r tutor.Request) error {
	r.Messages = append(slices.Clone(r.Messages), chat.Message{Role: chat.Learner})
	_, err := p.session(r)

	return err
}

// Forget ends a conversation's process.
func (p *Provider) Forget(thread string) {
	p.mu.Lock()
	s := p.sessions[thread]
	delete(p.sessions, thread)
	p.mu.Unlock()
	if s != nil {
		s.close()
	}
}

// Close ends every process.
func (p *Provider) Close() {
	p.mu.Lock()
	p.closed = true
	all := p.sessions
	p.sessions = map[string]*session{}
	p.mu.Unlock()
	var wg sync.WaitGroup
	for _, s := range all {
		wg.Go(s.close)
	}
	wg.Wait()
}
