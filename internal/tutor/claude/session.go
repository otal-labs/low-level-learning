package claude

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/otal-labs/low-level-learning/internal/chat"
	"github.com/otal-labs/low-level-learning/internal/proc"
	"github.com/otal-labs/low-level-learning/internal/tutor"
)

// Variables only for the tests.
var (
	// interruptTimeout is how long a stopped answer may take to end before its process does.
	interruptTimeout = 3 * time.Second
	// silence is how long the program may say nothing during an answer. It reports even while the model thinks, about every second.
	silence = 45 * time.Second
)

// session is one process with the conversation it knows. Its turns run one at a time.
type session struct {
	instructions, model string
	effort              string // the turn that runs may change it

	stdin  io.WriteCloser
	frames chan frame
	done   chan struct{}
	kill   func()
	said   *tail // beside the protocol, to be read after done

	turnMu sync.Mutex

	mu      sync.Mutex
	asked   []string // what the learner said in it, to tell whether it knows the conversation
	begun   bool     // it was asked something, before which it has to hear what was said until then
	spoke   bool     // it said something to the last of them
	context int      // tokens
	broken  bool
	idle    *time.Timer
}

// questions are the learner's messages.
func questions(messages []chat.Message) []string {
	var out []string
	for _, m := range messages {
		if m.Role == chat.Learner {
			out = append(out, m.Text)
		}
	}

	return out
}

func (p *Provider) session(r tutor.Request) (*session, error) {
	exe, err := p.exe()
	if err != nil {
		return nil, err
	}
	effort := r.Thinks()
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed {
		return nil, errStopped
	}
	if s := p.sessions[r.Thread]; s != nil {
		if s.instructions == r.Instructions && s.model == r.Model && s.knows(r) {
			return s, nil
		}
		delete(p.sessions, r.Thread)
		go s.close()
	}
	// The process outlives this answer. Its input closes with the app, which ends it.
	cmd := p.command(context.Background(), exe,
		"-p", "--model", r.Model, "--effort", effort, "--system-prompt", r.Instructions,
		"--tools", "", "--strict-mcp-config", "--setting-sources", "", "--disable-slash-commands",
		"--permission-mode", "dontAsk", "--no-session-persistence",
		"--input-format", "stream-json", "--output-format", "stream-json", "--include-partial-messages", "--verbose")
	stdin, err1 := cmd.StdinPipe()
	stdout, err2 := cmd.StdoutPipe()
	if err := errors.Join(err1, err2); err != nil {
		return nil, err
	}
	said := &tail{}
	cmd.Stderr = said
	if err := proc.Begin(cmd); err != nil {
		return nil, errors.New("Claude Code did not start: " + startError(err)) //nolint:staticcheck // a sentence for the learner
	}
	s := &session{
		instructions: r.Instructions, model: r.Model, effort: effort,
		stdin: stdin, frames: make(chan frame, 256), done: make(chan struct{}), kill: func() { _ = cmd.Process.Kill() }, said: said,
	}
	go func() {
		read(stdout, s.frames)
		_ = cmd.Wait()
		close(s.done)
	}()
	s.idle = time.AfterFunc(idleTimeout, func() { p.drop(r.Thread, s) })
	p.sessions[r.Thread] = s

	return s, nil
}

// drop ends a process nobody used for a while.
func (p *Provider) drop(thread string, s *session) {
	p.mu.Lock()
	if p.sessions[thread] == s {
		delete(p.sessions, thread)
	}
	p.mu.Unlock()
	s.close()
}

func (s *session) knows(r tutor.Request) bool {
	select {
	case <-s.done:
		return false
	default:
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	before := questions(r.Messages[:len(r.Messages)-1])

	return !s.broken && s.context < maxContext && len(before) >= len(s.asked) && slices.Equal(s.asked, before[:len(s.asked)])
}

// missed is what was said before the question since this process was last asked: what another tutor answered meanwhile, or the
// first half of something the learner said in a call. Its own last answer is not in it. The caller holds mu.
func (s *session) missed(r tutor.Request) string {
	rest, known := r.Messages[:len(r.Messages)-1], len(s.asked)
	for known > 0 && len(rest) > 0 {
		if rest[0].Role == chat.Learner {
			known--
		}
		rest = rest[1:]
	}
	if s.spoke && len(rest) > 0 && rest[0].Role == chat.Tutor && rest[0].Provider == r.By {
		rest = rest[1:]
	}
	if slices.ContainsFunc(rest, func(m chat.Message) bool { return m.Role == chat.Tutor && m.Text != "" }) {
		return transcript("The conversation went on without you, with another model as the tutor. It said what stands at \"You\". Go on from there:", rest)
	}

	return strings.Join(append(questions(rest), ""), "\n\n")
}

// past is the conversation so far for a process that was not part of it, empty without any.
func past(r tutor.Request) string {
	return transcript("The conversation so far, which you go on with:", r.Messages[:len(r.Messages)-1])
}

func transcript(begin string, messages []chat.Message) string {
	var b strings.Builder
	for _, m := range tutor.Handover(messages, maxPast) {
		b.WriteString(map[chat.Role]string{chat.Learner: "Learner: ", chat.Tutor: "You: "}[m.Role] + m.Text + "\n\n")
	}
	if b.Len() == 0 {
		return ""
	}

	return begin + "\n\n<conversation>\n" + b.String() + "</conversation>\n\n"
}

// tail keeps the end of what is written to it.
type tail struct{ data []byte }

func (t *tail) Write(p []byte) (int, error) {
	t.data = append(t.data, p...)
	t.data = t.data[max(0, len(t.data)-1000):]

	return len(p), nil
}

// ended is what it means that the process is gone. One that said nothing but an error never started, such as a version that does
// not know an argument.
func (s *session) ended(silent bool) error {
	<-s.done
	if why := strings.TrimSpace(string(s.said.data)); silent && why != "" {
		return errors.New("Claude Code did not start: " + strings.ToValidUTF8(why, "") + ". A newer version may help: claude update") //nolint:staticcheck // a sentence for the learner
	}

	return errStopped
}

func read(r io.Reader, out chan<- frame) {
	defer close(out)
	lines := bufio.NewReaderSize(r, 64<<10)
	for {
		line, err := lines.ReadBytes('\n')
		var f frame
		if json.Unmarshal(line, &f) == nil && f.Type != "" {
			out <- f
		}
		if err != nil {
			return
		}
	}
}

func (s *session) send(v any) error {
	data, err := json.Marshal(v)
	if err == nil {
		_, err = s.stdin.Write(append(data, '\n'))
	}
	if err != nil {
		return errStopped
	}

	return nil
}

// close ends the process: it exits by itself once its input closes, and is killed when it does not.
func (s *session) close() {
	s.idle.Stop()
	_ = s.stdin.Close()
	go func() { // a turn that is stopped reads no more frames
		for range s.frames { //nolint:revive // only to empty it
		}
	}()
	select {
	case <-s.done:
	case <-time.After(time.Second):
		s.kill()
		<-s.done
	}
}

// think has the process think more or less from the next question on. It keeps what it has read, which another process would read again. A
// version that cannot do it ends with errStopped, and the next process starts with the effort.
func (s *session) think(effort string) error {
	if s.effort == effort {
		return nil
	}
	if err := s.send(map[string]any{
		"type": "control_request", "request_id": "effort",
		"request": map[string]any{"subtype": "apply_flag_settings", "settings": map[string]string{"effortLevel": effort}},
	}); err != nil {
		return err
	}
	giveUp := time.After(interruptTimeout)
	for {
		select {
		case f, ok := <-s.frames:
			if !ok || f.Response.RequestID == "effort" && f.Response.Subtype != "success" {
				return errStopped
			}
			if f.Response.RequestID == "effort" {
				s.effort = effort

				return nil
			}
		case <-giveUp:
			return errStopped
		}
	}
}

// turn sends the question and hands on the answer until it is complete.
func (s *session) turn(ctx context.Context, r tutor.Request, show func(string)) (err error) {
	s.turnMu.Lock()
	defer s.turnMu.Unlock()
	s.idle.Stop()
	defer s.idle.Reset(idleTimeout)
	defer func() {
		s.mu.Lock()
		// After an answer that failed nobody knows what the process still remembers.
		s.broken = s.broken || err != nil && ctx.Err() == nil
		s.mu.Unlock()
	}()
	if err := s.think(r.Thinks()); err != nil {
		return err
	}
	s.mu.Lock()
	before := past(r)
	if s.begun {
		before = s.missed(r)
	}
	text := before + r.Question()
	s.begun, s.spoke, s.asked = true, false, questions(r.Messages)
	s.mu.Unlock()
	err = s.send(map[string]any{
		"type": "user", "parent_tool_use_id": nil, "message": map[string]any{"role": "user", "content": text},
	})
	if err != nil {
		return err
	}
	interrupt := func() {
		_ = s.send(map[string]any{
			"type": "control_request", "request_id": "stop", "request": map[string]string{"subtype": "interrupt"},
		})
	}
	var refused error
	var giveUp, again <-chan time.Time
	whole, open := "", "" // the parts of the answer that are complete, and the one that arrives
	silent := true
	quiet := time.NewTimer(silence)
	defer quiet.Stop()
	stopped := ctx.Done()
	for {
		select {
		case f, ok := <-s.frames:
			if !ok {
				if ctx.Err() != nil {
					return ctx.Err() //nolint:wrapcheck // the caller's own
				}
				if refused != nil {
					return refused
				}

				return s.ended(silent)
			}
			silent = false
			quiet.Reset(silence)
			if f.Type == "result" {
				return s.finish(ctx, f, refused)
			}
			if e := f.refused(); e != nil {
				refused = e
			}
			piece, part := f.text(), f.whole()
			switch {
			case f.Abandoned != nil: // what the learner sees stays until there is something in its place
				open = ""
			case part != "":
				whole, open = whole+part, ""
			}
			if open += piece; piece+part != "" && ctx.Err() == nil {
				s.mu.Lock()
				s.spoke = true
				s.mu.Unlock()
				show(whole + open)
			}
			if f.Type == "control_request" { // nothing it could ask for is allowed
				_ = s.send(map[string]any{"type": "control_response", "response": map[string]any{
					"subtype": "error", "request_id": f.RequestID, "error": "not available",
				}})
			}
		case <-stopped:
			stopped, giveUp, again = nil, time.After(interruptTimeout), time.After(interruptTimeout/10)
			interrupt()
		case <-again: // one that came before the program began with the question was lost
			again = time.After(interruptTimeout / 10)
			interrupt()
		case <-giveUp:
			s.end()

			return ctx.Err() //nolint:wrapcheck // the caller's own
		case <-quiet.C:
			s.end()

			return errSilent
		}
	}
}

// end kills a process that does not react, and has nobody take it for a living one.
func (s *session) end() {
	s.mu.Lock()
	s.broken = true
	s.mu.Unlock()
	s.kill()
}

func (s *session) finish(ctx context.Context, f frame, refused error) error {
	if ctx.Err() != nil {
		return ctx.Err() //nolint:wrapcheck // the caller's own
	}
	if err := f.failed(); err != nil {
		if refused != nil {
			return refused
		}

		return err
	}
	if f.Usage != nil {
		s.mu.Lock()
		s.context = f.Usage.Input + f.Usage.CacheRead + f.Usage.CacheWrite
		s.mu.Unlock()
	}

	return nil
}
