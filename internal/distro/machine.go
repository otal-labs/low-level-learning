package distro

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"sync"
	"time"

	"github.com/otal-labs/low-level-learning/curriculum"
	"github.com/otal-labs/low-level-learning/internal/live"
	"github.com/otal-labs/low-level-learning/internal/toolchain"
)

// startTimeout is how long the system may take to start with the helper in it. It takes three to ten seconds.
const startTimeout = 90 * time.Second

// Machine is the app's side of the helper. It starts with the first thing that is asked, and again when it ended.
// shortcut: it stays until the app quits and holds about a gigabyte, end it after a while when somebody has little memory.
type Machine struct {
	// Start starts the helper.
	Start func(ctx context.Context) (in io.Reader, out io.WriteCloser, err error)
	// Missing is why nothing can run yet, empty when it can.
	Missing func() string

	mu     sync.Mutex
	line   *line
	hello  hello
	closed bool
}

// Connect starts the helper when it does not run.
func (m *Machine) Connect(ctx context.Context) error {
	_, err := m.connect(ctx)

	return err
}

func (m *Machine) connect(ctx context.Context) (*line, error) {
	if missing := m.Missing(); missing != "" {
		return nil, errors.New(missing)
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.closed {
		return nil, errGone
	}
	if m.line != nil {
		select {
		case <-m.line.gone:
			m.line = nil
		default:
			return m.line, nil
		}
	}
	// A question that is not wanted any more does not end a start that the next one needs too.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), startTimeout)
	defer cancel()
	in, out, err := m.Start(ctx)
	if err != nil {
		return nil, err
	}
	l := newLine(in, out, nil)
	s, err := l.open("hello", struct{}{})
	if err == nil {
		err = s.receive(ctx, &m.hello)
		s.close(nil)
	}
	if err == nil && m.hello.Missing != "" {
		err = errors.New(m.hello.Missing)
	}
	if err != nil {
		_ = out.Close()
		if errors.Is(err, errGone) {
			<-l.gone
			log.Printf("the Linux system did not start: %s", l.noise)
			if says := meant(l.noise); says != "" {
				err = errors.New(says)
			}
		}
		if errors.Is(err, context.DeadlineExceeded) {
			err = errors.New("the Linux system that runs your programs did not start. Restart the computer and try again")
		}

		return nil, err
	}
	m.line = l

	return l, nil
}

// Close ends the helper with everything that it runs.
func (m *Machine) Close() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.closed = true
	if m.line != nil {
		_ = m.line.out.Close()
		select {
		case <-m.line.gone:
		case <-time.After(3 * time.Second):
		}
	}
}

func (m *Machine) ask(ctx context.Context, do string, v any) (*stream, error) {
	l, err := m.connect(ctx)
	if err != nil {
		return nil, err
	}

	return l.open(do, v)
}

// Build compiles a program there.
func (m *Machine) Build(ctx context.Context, p toolchain.Program) (*toolchain.Built, error) {
	s, err := m.ask(ctx, "build", p)
	if err != nil {
		return nil, err
	}
	var b built
	if err := s.receive(ctx, &b); err != nil {
		s.close(nil)

		return nil, err
	}

	return &toolchain.Built{OK: b.OK, Diagnostics: b.Diagnostics, Log: b.Log, Plain: b.Plain, At: b.At, Away: program{s}}, nil
}

// program is one that was built there.
type program struct{ s *stream }

func (p program) Close() { p.s.close(nil) }

func (p program) order(ctx context.Context, o order, said any) error {
	if err := p.s.send(o); err != nil {
		return err
	}
	err := p.s.receive(ctx, said)
	if ctx.Err() != nil {
		p.s.close(nil) // the answer would be taken for that of the next order
	}

	return err
}

func (p program) Run(ctx context.Context, stdin string, args ...string) (out toolchain.Outcome, err error) {
	err = p.order(ctx, order{Do: "run", Stdin: stdin, Args: args}, &out)

	return out, err
}

func (p program) Check(ctx context.Context, checks []curriculum.Check) (results []toolchain.CheckResult, err error) {
	err = p.order(ctx, order{Do: "check", Checks: checks}, &results)

	return results, err
}

func (p program) RunInTerminal(ctx context.Context, input func() (toolchain.Input, error), output func([]byte) error, waits func(), idles func(bool)) (toolchain.Ended, error) {
	defer p.s.close(nil)
	if err := p.s.send(order{Do: "terminal"}); err != nil {
		return toolchain.Ended{}, err
	}
	go func() {
		for {
			in, err := input()
			if err != nil || p.s.send(in) != nil {
				return
			}
		}
	}()
	for {
		var e event
		if err := p.s.receive(ctx, &e); err != nil {
			return toolchain.Ended{}, err
		}
		switch {
		case e.Ended != nil:
			return *e.Ended, nil
		case e.Waits:
			waits()
		case e.Idle != nil:
			idles(*e.Idle)
		default:
			if err := output(e.Out); err != nil {
				return toolchain.Ended{}, fmt.Errorf("show what the program printed: %w", err)
			}
		}
	}
}

// LiveHere says whether clangd is there, and how much is downloaded for it. Both are unknown before the helper ran.
func (m *Machine) LiveHere() (here bool, bytes int64) {
	m.mu.Lock()
	defer m.mu.Unlock()

	return m.hello.LiveHere, m.hello.LiveBytes
}

// FetchLive downloads clangd there.
func (m *Machine) FetchLive(ctx context.Context, progress func(done int64)) error {
	s, err := m.ask(ctx, "fetch", struct{}{})
	if err != nil {
		return err
	}
	defer s.close(nil)
	for {
		var done int64
		if err := s.receive(ctx, &done); errors.Is(err, io.EOF) {
			m.mu.Lock()
			m.hello.LiveHere = true
			m.mu.Unlock()

			return nil
		} else if err != nil {
			return err
		}
		progress(done)
	}
}

func (m *Machine) live(ctx context.Context, q question) (a answer, err error) {
	s, err := m.ask(ctx, "live", q)
	if err != nil {
		return a, err
	}
	defer s.close(nil)

	return a, s.receive(ctx, &a)
}

// Mistakes is that of live.Help, and so are the next three.
func (m *Machine) Mistakes(ctx context.Context, c live.Code) ([]toolchain.Diagnostic, error) {
	a, err := m.live(ctx, question{Do: "mistakes", Code: c})

	return a.Mistakes, err
}

// About says what a name is.
func (m *Machine) About(ctx context.Context, c live.Code, at live.Place) (live.About, error) {
	a, err := m.live(ctx, question{Do: "about", Code: c, At: at})

	return a.About, err
}

// Takes says what a function takes.
func (m *Machine) Takes(ctx context.Context, c live.Code, at live.Place) (ways []live.Signature, way, parameter int, err error) {
	a, err := m.live(ctx, question{Do: "takes", Code: c, At: at})

	return a.Ways, a.Way, a.Parameter, err
}

// Names lists the names that could stand at a place.
func (m *Machine) Names(ctx context.Context, c live.Code, at live.Place) ([]live.Name, error) {
	a, err := m.live(ctx, question{Do: "names", Code: c, At: at})

	return a.Names, err
}
