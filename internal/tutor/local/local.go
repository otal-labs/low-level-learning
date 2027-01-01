// Package local answers with Qwen4 35B-A3B in llama-server, on this computer's graphics card, or with a llama-server that
// runs somewhere already.
package local

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/otal-labs/low-level-learning/internal/proc"
	"github.com/otal-labs/low-level-learning/internal/tools"
	"github.com/otal-labs/low-level-learning/internal/tutor"
)

// instead is what to do where the model does not fit.
const instead = "Pick Claude as the tutor, or give the address of a model server in the settings"

const (
	// contextTokens is what the model can have in view, and needMB what it takes on the card with that.
	contextTokens = 32768
	needMB        = 26 << 10
	loadTimeout   = 5 * time.Minute
)

// Config is where the choices come from. They are read for every start.
type Config struct {
	// URL is a llama-server that runs already, empty to start one.
	URL   func() string
	Files *tools.Store
	// Dir is where the server's log goes.
	Dir string
	// Changed is called after Status changed.
	Changed func()
}

// Provider starts the server when it is first needed and keeps it until Stop.
type Provider struct {
	cfg Config

	starting chan struct{} // holds one: a start at a time, which a question can stop waiting for
	mu       sync.Mutex
	status   tutor.Status
	server   *proc.Server
	cancel   context.CancelFunc // ends a start, and the server
	looked   sync.Once
	unfit    bool
	served   Served // at the address in the settings
}

// New returns the provider. It starts nothing yet.
func New(cfg Config) *Provider {
	return &Provider{cfg: cfg, starting: make(chan struct{}, 1), status: tutor.Status{State: tutor.Off}}
}

// Status is whether it can answer.
func (p *Provider) Status() tutor.Status {
	p.mu.Lock()
	defer p.mu.Unlock()

	return p.status
}

// Look asks once what graphics card there is. Unfit knows it from then on.
func (p *Provider) Look() {
	p.looked.Do(func() {
		_, total, err := card(context.Background())
		p.mu.Lock()
		p.unfit = err != nil || total < needMB
		p.mu.Unlock()
		p.cfg.Changed()
	})
}

// Unfit says that this computer has no graphics card that the model fits on, and no address of a server was given that runs it elsewhere.
func (p *Provider) Unfit() bool {
	p.mu.Lock()
	defer p.mu.Unlock()

	return p.unfit && p.address() == ""
}

func (p *Provider) set(state tutor.State, detail string) {
	p.mu.Lock()
	now := tutor.Status{State: state, Detail: detail}
	changed := p.status != now
	p.status = now
	p.mu.Unlock()
	if changed {
		p.cfg.Changed()
	}
}

// Start gets the model ready, which takes from seconds to a few minutes.
func (p *Provider) Start() { _, _ = p.ready(context.Background()) }

// ready is the address of a server that can answer. ctx ends only the waiting: a start goes on for the next question.
func (p *Provider) ready(ctx context.Context) (string, error) {
	select {
	case p.starting <- struct{}{}:
	case <-ctx.Done():
		return "", ctx.Err() //nolint:wrapcheck // the caller's own
	}
	over := make(chan struct{})
	var got string
	var failed error
	go func() {
		defer func() { <-p.starting }()
		defer close(over)
		got, failed = p.start(ctx)
	}()
	select {
	case <-over:
		return got, failed
	case <-ctx.Done():
		return "", ctx.Err() //nolint:wrapcheck // the caller's own
	}
}

func (p *Provider) start(ctx context.Context) (string, error) {
	if url := p.address(); url != "" {
		return p.elsewhere(ctx, url)
	}
	p.mu.Lock()
	server := p.server
	p.mu.Unlock()
	if server != nil {
		select {
		case <-server.Done():
		default:
			return server.URL, nil
		}
	}
	own, cancel := context.WithCancel(context.Background()) // it outlives the question that starts it
	p.mu.Lock()
	p.cancel = cancel
	p.mu.Unlock()
	server, err := p.load(own)
	if err != nil {
		stopped := own.Err() != nil
		cancel()
		if stopped {
			p.set(tutor.Off, "")

			return "", errors.New("the local tutor was stopped")
		}
		p.set(tutor.Failed, tutor.Sentence(err))

		return "", err
	}
	p.mu.Lock()
	p.server = server
	p.mu.Unlock()
	p.set(tutor.Ready, "")
	go func() {
		<-server.Done()
		if own.Err() == nil {
			p.set(tutor.Failed, "The model server stopped by itself. Ask again to start it. What it said last is in "+p.log())
		}
	}()

	return server.URL, nil
}

func (p *Provider) elsewhere(ctx context.Context, url string) (string, error) {
	if err := proc.Healthy(ctx, url); err != nil {
		if ctx.Err() == nil {
			err = fmt.Errorf("the model server at %s does not answer. Start it there, or empty its address in the settings", url)
			p.set(tutor.Failed, tutor.Sentence(err))
		}

		return "", err
	}
	served := p.ask(ctx, url)
	p.mu.Lock()
	news := p.served.Name != served.Name || !slices.Equal(p.served.Efforts, served.Efforts)
	p.served = served
	p.mu.Unlock()
	p.awake()
	if news {
		p.cfg.Changed()
	}

	return url, nil
}

// awake says that the server at the address answers.
func (p *Provider) awake() {
	if url := p.address(); url != "" {
		p.set(tutor.Ready, "Uses the model server at "+url+".")
	}
}

func (p *Provider) log() string { return filepath.Join(p.cfg.Dir, "tutor-server.log") }

func (p *Provider) load(ctx context.Context) (*proc.Server, error) {
	p.set(tutor.Starting, "Looking at the graphics card.")
	free, total, err := card(ctx)
	if err := enough(free, total, err); err != nil {
		return nil, err
	}
	p.set(tutor.Starting, "Checking the model's files. The first time takes a minute or two.")
	paths, err := p.cfg.Files.Paths(ctx, tools.Local)
	if errors.Is(err, tools.ErrMissing) {
		log.Print(err) // which file, and whether it is damaged

		return nil, fmt.Errorf("the model is not on this computer yet. Download it in the settings, %d GB", tools.Bytes(tools.Local)/1e9)
	}
	if err != nil {
		return nil, err
	}
	p.set(tutor.Starting, "Loading the model onto the graphics card. This can take a minute.")
	out, err := os.Create(p.log())
	if err != nil {
		return nil, fmt.Errorf("start the local tutor: %w", err)
	}
	defer out.Close() // the server has its own copy
	timer := time.AfterFunc(loadTimeout, p.stop)
	defer timer.Stop()
	server, err := proc.Start(ctx, out, nil, paths["llama-server-tutor"], func(port string) []string {
		return []string{
			"-m", paths["qwen4-35b-a3b"], "--host", "127.0.0.1", "--port", port, "-ngl", "99", "-fa", "on", "--jinja",
			"-c", strconv.Itoa(contextTokens), "-np", "1", "--no-webui", "--cache-ram", "8192",
			"--cors-origins", "localhost", // else every web page in the learner's browser may ask it
		}
	})
	if err != nil {
		return nil, fmt.Errorf("the model server did not start: %w. %s. Its log is %s", err, lastLine(p.log()), p.log())
	}

	return server, nil
}

// lastLine is the last thing a log says, which is mostly why a program ended.
func lastLine(path string) string {
	data, _ := os.ReadFile(path)
	lines := strings.Split(strings.TrimSpace(string(data)), "\n")

	return "It said: " + strings.TrimSpace(lines[len(lines)-1])
}

func (p *Provider) stop() {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.cancel != nil {
		p.cancel()
	}
}

// Stop ends the server, or its start, and gives the graphics card back.
func (p *Provider) Stop() {
	p.stop()
	p.starting <- struct{}{} // after a start in progress noticed
	defer func() { <-p.starting }()
	p.mu.Lock()
	server := p.server
	p.server = nil
	p.mu.Unlock()
	if server != nil {
		server.Stop()
	}
	p.set(tutor.Off, "")
}
