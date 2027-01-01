package distro

import (
	"context"
	"errors"
	"fmt"
	"io"

	"github.com/otal-labs/low-level-learning/curriculum"
	"github.com/otal-labs/low-level-learning/internal/live"
	"github.com/otal-labs/low-level-learning/internal/toolchain"
	"github.com/otal-labs/low-level-learning/internal/tools"
)

// built is a program without its folder, which stays in the helper.
type built struct {
	OK          bool
	Diagnostics []toolchain.Diagnostic
	Log, Plain  string
	At          toolchain.Diagnostic
}

// order is what to do with a program.
type order struct {
	// Do is "run", "check" or "terminal".
	Do     string
	Stdin  string
	Args   []string
	Checks []curriculum.Check
}

// event is something that happened to a program in a terminal.
type event struct {
	Out   []byte
	Waits bool
	Idle  *bool
	Ended *toolchain.Ended
}

// question is for internal/live.
type question struct {
	Do   string
	Code live.Code
	At   live.Place
}

// answer has the field that belongs to the question.
type answer struct {
	Mistakes       []toolchain.Diagnostic
	About          live.About
	Ways           []live.Signature
	Way, Parameter int
	Names          []live.Name
}

// hello is the first thing that the helper says.
type hello struct {
	Missing string
	// LiveHere says that clangd is there, and LiveBytes how much is downloaded for it.
	LiveHere  bool
	LiveBytes int64
}

// helper is what Serve works with.
type helper struct {
	files *tools.Store
	help  *live.Help
}

// Serve is the helper. It answers until its input ends, and leaves nothing running. folder is for its downloads, and log for what
// clangd says.
func Serve(in io.Reader, out io.WriteCloser, folder, log string) {
	toolchain.Clear(false)
	files := &tools.Store{Proven: folder + "/proven.json", Folders: func() []string { return []string{folder} }}
	tools.Clear(folder)
	h := &helper{files: files, help: &live.Help{Log: log, Exe: func(ctx context.Context) (string, error) {
		paths, err := files.Paths(ctx, tools.Live)

		return paths["clangd"], err
	}}}
	l := newLine(in, out, h.serve)
	<-l.gone
	h.help.Close()
	l.working.Wait()
	toolchain.Clear(true)
}

func (h *helper) serve(ctx context.Context, do string, s *stream) error {
	switch do {
	case "hello":
		var ignored struct{}
		if err := s.receive(ctx, &ignored); err != nil {
			return err
		}

		return s.send(hello{Missing: toolchain.Missing(), LiveHere: h.files.Here(tools.Live), LiveBytes: tools.Bytes(tools.Live)})
	case "build":
		return h.program(ctx, s)
	case "live":
		return h.live(ctx, s)
	case "fetch":
		return h.files.Fetch(ctx, tools.Live, func(done int64) { _ = s.send(done) }) //nolint:wrapcheck // a sentence for the learner
	}

	return fmt.Errorf("the helper cannot %q", do)
}

func (h *helper) program(ctx context.Context, s *stream) error {
	var p toolchain.Program
	if err := s.receive(ctx, &p); err != nil {
		return err
	}
	b, err := toolchain.Build(ctx, p)
	if err != nil {
		return err //nolint:wrapcheck // a sentence for the learner
	}
	defer b.Close()
	if err := s.send(built{b.OK, b.Diagnostics, b.Log, b.Plain, b.At}); err != nil {
		return err
	}
	for {
		var o order
		if err := s.receive(ctx, &o); err != nil {
			return nil //nolint:nilerr // nobody wants anything of it any more
		}
		var said any
		switch o.Do {
		case "run":
			said, err = b.Run(ctx, o.Stdin, o.Args...)
		case "check":
			said, err = b.Check(ctx, o.Checks)
		case "terminal":
			return terminal(ctx, s, b)
		default:
			err = fmt.Errorf("the helper cannot %q", o.Do)
		}
		if err == nil {
			err = s.send(said)
		}
		if err != nil {
			return err
		}
	}
}

func terminal(ctx context.Context, s *stream, b *toolchain.Built) error {
	end, err := b.RunInTerminal(ctx, func() (toolchain.Input, error) {
		var in toolchain.Input

		return in, s.receive(ctx, &in)
	}, func(data []byte) error { return s.send(event{Out: data}) },
		func() { _ = s.send(event{Waits: true}) },
		func(idle bool) { _ = s.send(event{Idle: &idle}) })
	if err != nil {
		return err //nolint:wrapcheck // a sentence for the learner
	}

	return s.send(event{Ended: &end})
}

func (h *helper) live(ctx context.Context, s *stream) error {
	var q question
	if err := s.receive(ctx, &q); err != nil {
		return err
	}
	var a answer
	var err error
	switch q.Do {
	case "mistakes":
		a.Mistakes, err = h.help.Mistakes(ctx, q.Code)
	case "about":
		a.About, err = h.help.About(ctx, q.Code, q.At)
	case "takes":
		a.Ways, a.Way, a.Parameter, err = h.help.Takes(ctx, q.Code, q.At)
	case "names":
		a.Names, err = h.help.Names(ctx, q.Code, q.At)
	default:
		err = errors.New("the helper does not know this question")
	}
	if err != nil {
		return err //nolint:wrapcheck // nobody reads it
	}

	return s.send(a)
}
