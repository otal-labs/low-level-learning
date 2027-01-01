// Package distro runs the learner's programs in a small Linux system of the app's own, for Windows, which has none of what the lessons
// need. A helper lives there and does with internal/toolchain and internal/live what the app does itself on Linux. The two talk over the
// helper's standard input and output, one JSON object in a line.
package distro

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sync"
)

// frame is one line. Many streams share the connection, and the first frame of each says what it is for.
type frame struct {
	ID  int64           `json:"id"`
	Do  string          `json:"do,omitempty"`
	V   json.RawMessage `json:"v,omitempty"`
	End bool            `json:"end,omitempty"`
	Err string          `json:"err,omitempty"`
}

// errGone is a connection that ended, with the app or the helper at its other end.
var errGone = errors.New("the part that runs your programs stopped. Try again, and it starts anew")

// line is the connection.
type line struct {
	out  io.WriteCloser
	gone chan struct{}
	// serve answers a stream that the other side begins. It is nil in the app, where none do.
	serve func(ctx context.Context, do string, s *stream) error

	write   sync.Mutex
	mu      sync.Mutex
	last    int64
	streams map[int64]*stream
	working sync.WaitGroup
	// noise is the beginning of what came and was no frame: wsl.exe says there why it cannot start anything. It is read after gone.
	noise string
}

// stream is one question with its answers, or a program with what it reads and prints.
type stream struct {
	id   int64
	line *line
	ctx  context.Context //nolint:containedctx // ends with the stream
	end  context.CancelFunc

	mu    sync.Mutex
	queue []json.RawMessage
	came  chan struct{} // holds one: there is something in the queue, or it is over
	over  bool
	err   error
}

func newLine(in io.Reader, out io.WriteCloser, serve func(context.Context, string, *stream) error) *line {
	l := &line{out: out, gone: make(chan struct{}), serve: serve, streams: map[int64]*stream{}}
	go l.read(in)

	return l
}

func (l *line) read(in io.Reader) {
	lines := bufio.NewReaderSize(in, 64<<10)
	for {
		data, err := lines.ReadBytes('\n')
		var f frame
		if json.Unmarshal(data, &f) == nil && f.ID != 0 {
			l.hear(f)
		} else if len(l.noise) < 4000 {
			l.noise += string(data)
		}
		if err != nil {
			break
		}
	}
	close(l.gone)
	l.mu.Lock()
	all := l.streams
	l.streams = map[int64]*stream{}
	l.mu.Unlock()
	for _, s := range all {
		s.finish(errGone)
	}
}

func (l *line) hear(f frame) {
	l.mu.Lock()
	s := l.streams[f.ID]
	if s == nil && f.Do != "" && l.serve != nil {
		s = l.add(f.ID)
		l.working.Go(func() {
			err := l.serve(s.ctx, f.Do, s)
			s.close(err)
		})
	}
	if s != nil && f.End {
		delete(l.streams, f.ID)
	}
	l.mu.Unlock()
	if s == nil {
		return
	}
	if f.V != nil {
		s.mu.Lock()
		s.queue = append(s.queue, f.V)
		s.mu.Unlock()
		s.wake()
	}
	if f.End {
		err := io.EOF
		if f.Err != "" {
			err = errors.New(f.Err)
		}
		s.finish(err)
	}
}

// add makes a stream. The caller holds mu.
func (l *line) add(id int64) *stream {
	s := &stream{id: id, line: l, came: make(chan struct{}, 1)}
	s.ctx, s.end = context.WithCancel(context.Background())
	l.streams[id] = s

	return s
}

func (l *line) send(f frame) error {
	data, err := json.Marshal(f)
	if err != nil {
		return fmt.Errorf("talk to the Linux system: %w", err)
	}
	l.write.Lock()
	defer l.write.Unlock()
	if _, err := l.out.Write(append(data, '\n')); err != nil {
		return errGone
	}

	return nil
}

// open begins a stream.
func (l *line) open(do string, v any) (*stream, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("talk to the Linux system: %w", err)
	}
	l.mu.Lock()
	select {
	case <-l.gone:
		l.mu.Unlock()

		return nil, errGone
	default:
	}
	l.last++
	s := l.add(l.last)
	l.mu.Unlock()
	if err := l.send(frame{ID: s.id, Do: do, V: data}); err != nil {
		s.close(nil)

		return nil, err
	}

	return s, nil
}

func (s *stream) wake() {
	select {
	case s.came <- struct{}{}:
	default:
	}
}

func (s *stream) finish(err error) {
	s.mu.Lock()
	if !s.over {
		s.over, s.err = true, err
	}
	s.mu.Unlock()
	s.end()
	s.wake()
}

// send gives the other side something.
func (s *stream) send(v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("talk to the Linux system: %w", err)
	}

	return s.line.send(frame{ID: s.id, V: data})
}

// receive waits for the next thing. At the end it is io.EOF, or why the other side ended.
func (s *stream) receive(ctx context.Context, v any) error {
	for {
		s.mu.Lock()
		if len(s.queue) > 0 {
			data := s.queue[0]
			s.queue = s.queue[1:]
			s.mu.Unlock()
			if err := json.Unmarshal(data, v); err != nil {
				return fmt.Errorf("understand the Linux system: %w", err)
			}

			return nil
		}
		over, err := s.over, s.err
		s.mu.Unlock()
		if over {
			s.wake() // for whoever asks next
			return err
		}
		select {
		case <-s.came:
		case <-ctx.Done():
			return ctx.Err() //nolint:wrapcheck // the caller's own
		}
	}
}

// close ends it for both sides.
func (s *stream) close(why error) {
	s.line.mu.Lock()
	_, there := s.line.streams[s.id]
	delete(s.line.streams, s.id)
	s.line.mu.Unlock()
	if there {
		f := frame{ID: s.id, End: true}
		if why != nil {
			f.Err = why.Error()
		}
		_ = s.line.send(f)
	}
	s.finish(io.EOF)
}
