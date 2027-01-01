package voice

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
)

const (
	// unheard is how long the beginning of a sentence counts as talking when nothing follows it.
	unheard = 4 * time.Second
	// overlap is how early the next sentence is handed to the player, so that there is no hole between two.
	overlap = 120 * time.Millisecond
	// breath is how long after a finished sentence the answer to it may be heard at the earliest.
	breath = 300 * time.Millisecond
	// echoes is how long after the tutor said something the microphone may still bring it back.
	echoes = 3 * time.Second
)

// State is what is going on.
type State string

// The states.
const (
	Listening State = "listening"
	Thinking  State = "thinking"
	Speaking  State = "speaking"
)

// Reply is an answer that came to its end, or as far as it was heard when the learner stopped it.
type Reply struct {
	// Spoken is what was heard of it, and Chat what stands in the chat.
	Spoken, Chat string
	Cut          bool // stopped in the middle
	Err          error
}

// Config is what a conversation is made of.
type Config struct {
	// Keep puts a sentence the learner said into the conversation.
	Keep func(text string)
	// Answer has the tutor answer the end of the conversation. typed is true when it was written and not said. cut is what was
	// heard of the last answer when it was stopped, empty otherwise. show gets the whole answer so far.
	Answer func(ctx context.Context, typed bool, cut string, show func(text string)) error
	// Split takes an answer apart: what is spoken, and what stands in the chat.
	Split func(text string, complete bool) (spoken, chat string)
	// Say makes sound of a sentence at speakRate.
	Say func(ctx context.Context, text string) ([]float32, error)
	// Play is given a sentence when it is to be heard, and says how long that takes. Hush ends it.
	Play func(samples []float32) time.Duration
	Hush func()
	// Now is told what is going on, what of the answer was spoken so far, and what stands in the chat.
	Now func(state State, saying, writing string)
	// Replied gets an answer to put into the conversation.
	Replied func(Reply)
}

// Typed is a message the learner wrote during the call. Show gets the answer as it stands in the chat. Done is closed once it is
// in the conversation or the learner hushed it, with Answered true, or when the call ended before the answer was complete.
type Typed struct {
	Show     func(text string)
	Done     chan struct{}
	Answered bool
}

// Talk is a conversation. Its methods never wait for an answer.
type Talk struct {
	cfg  Config
	wake chan struct{}

	mu      sync.Mutex
	waiting bool     // the learner said something and nobody answered
	typed   []*Typed // likewise written
	quietAt time.Time
	heardAt time.Time
	asking  bool               // the last answer ended in a question
	cut     context.CancelFunc // ends the answer in progress, nil without one
	dropped bool               // that one is not wanted at all
	broken  string             // what was heard of the last answer when it was stopped
	saying  string             // what is being spoken, with the next sentence
	saidAt  time.Time          // when the last of it was heard
	after   bool               // what the learner says now began when the tutor was done, so it is no echo
}

// NewTalk returns a conversation that begins with Run.
func NewTalk(cfg Config) *Talk { return &Talk{cfg: cfg, wake: make(chan struct{}, 1)} }

// hums are what a recognizer makes of a cough or a breath, and what people say while they think. nods are what they say to
// show that they are listening. stops are what they say to be let in.
var (
	hums  = []string{"mm", "mhm", "hmm", "hm", "uh", "um", "huh", "ah", "oh", "eh", "er"}
	stops = []string{"stop", "wait", "no", "hold", "sorry", "hey", "but", "pause"}
	nods  = append([]string{"okay", "ok", "yeah", "yes", "yep", "right", "sure", "i", "see"}, hums...)
)

func words(text string) []string {
	return strings.FieldsFunc(strings.ToLower(text), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}

func only(list, said []string) bool {
	return !slices.ContainsFunc(said, func(w string) bool { return !slices.Contains(list, w) })
}

// ignored says whether what was heard changes nothing: a hum at any time, a nod unless it answers a question, and the tutor's
// own voice when it comes back through the microphone. The caller holds mu.
func (t *Talk) ignored(text string, finished bool) bool {
	said := words(text)
	if only(hums, said) || (t.cut != nil || !t.asking) && only(nods, said) {
		return true
	}
	if t.cut == nil && (t.after || time.Since(t.saidAt) > echoes) {
		return false
	}
	// The beginning of a sentence is often misheard, so it takes three words to stop the tutor, or one that means it.
	if !finished && t.saying != "" && len(said) < 3 && !slices.ContainsFunc(said, func(w string) bool { return slices.Contains(stops, w) }) {
		return true
	}

	return echo(said, words(t.saying), finished)
}

// echo says whether what was heard is only what was being spoken. The recognizer mishears a word now and then, and a learner
// may well repeat a word or two, so a short finished one is theirs.
func echo(said, spoken []string, finished bool) bool {
	if finished && len(said) < 3 {
		return false
	}
	found, from := 0, 0
	for _, w := range said {
		// Near the place where the last word was, since every sentence has a "the" somewhere.
		if from == 0 {
			if i := slices.Index(spoken, w); i >= 0 {
				found, from = found+1, i+1
			}
		} else if i := slices.Index(spoken[from:min(len(spoken), from+4)], w); i >= 0 {
			found, from = found+1, from+i+1
		}
	}

	return found*10 >= len(said)*6
}

// Begins says that somebody begins to speak.
func (t *Talk) Begins() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.after = t.cut == nil
}

// Hearing says what the learner is saying now: an answer in progress stops, unless they only nod along. It is false for what
// changes nothing.
func (t *Talk) Hearing(text string) bool {
	t.mu.Lock()
	if t.ignored(text, false) {
		t.mu.Unlock()

		return false
	}
	t.quietAt = time.Now().Add(unheard)
	t.mu.Unlock()
	t.Interrupt()

	return true
}

// Heard is a sentence the learner finished.
func (t *Talk) Heard(text string) {
	t.mu.Lock()
	if t.ignored(text, true) {
		t.mu.Unlock()

		return
	}
	t.quietAt = time.Now().Add(unheard) // nothing is answered until the sentence is kept
	t.mu.Unlock()
	t.Interrupt() // before the sentence is kept, so that it comes after what was heard of the answer
	t.settle()
	t.cfg.Keep(strings.TrimSpace(text))
	t.mu.Lock()
	t.waiting = true
	// The answer is made at once and heard once they were quiet for long enough: one that was too early is dropped.
	t.quietAt, t.heardAt = time.Now(), time.Now()
	t.mu.Unlock()
	t.nudge()
}

// Write is a message the learner typed. keep puts it into the conversation, after what was heard of an answer that it stops.
func (t *Talk) Write(m *Typed, keep func() error) error {
	t.mu.Lock()
	t.quietAt = time.Now().Add(unheard)
	t.mu.Unlock()
	t.Interrupt()
	t.settle()
	if err := keep(); err != nil {
		return err
	}
	t.mu.Lock()
	t.typed = append(t.typed, m)
	t.quietAt, t.heardAt = time.Now(), time.Time{}
	t.mu.Unlock()
	t.nudge()

	return nil
}

// Hush stops the answer in progress, and what it answers is not taken up again.
func (t *Talk) Hush() {
	t.mu.Lock()
	t.dropped = t.cut != nil
	t.mu.Unlock()
	t.Interrupt()
}

// Interrupt stops the answer in progress, if there is one.
func (t *Talk) Interrupt() {
	t.mu.Lock()
	cut := t.cut
	t.mu.Unlock()
	if cut != nil {
		cut()
		t.cfg.Hush()
	}
	t.nudge()
}

func (t *Talk) nudge() {
	select {
	case t.wake <- struct{}{}:
	default:
	}
}

// settle waits until a stopped answer is in the conversation.
func (t *Talk) settle() {
	for end := time.Now().Add(5 * time.Second); time.Now().Before(end); time.Sleep(5 * time.Millisecond) {
		t.mu.Lock()
		over := t.cut == nil
		t.mu.Unlock()
		if over {
			return
		}
	}
}

// Run answers the learner until ctx ends.
func (t *Talk) Run(ctx context.Context) {
	defer func() { // nobody waits for an answer any more
		t.mu.Lock()
		defer t.mu.Unlock()
		for _, m := range t.typed {
			close(m.Done)
		}
		t.typed = nil
	}()
	for ctx.Err() == nil {
		wait, ready := t.due(time.Now())
		if ready {
			t.reply(ctx)

			continue
		}
		timer := time.NewTimer(wait)
		select {
		case <-ctx.Done():
		case <-t.wake:
		case <-timer.C:
		}
		timer.Stop()
	}
}

// due says whether the learner waits for an answer now, or how long to look again.
func (t *Talk) due(now time.Time) (wait time.Duration, ready bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if !t.waiting && len(t.typed) == 0 {
		return time.Hour, false
	}

	return t.quietAt.Sub(now), !t.quietAt.After(now)
}

// reply answers what the learner said. An answer that was stopped before a word of it was heard is none: the next one answers
// everything. One to a typed message belongs in the chat: hanging up keeps the whole of it, or leaves it to be given in writing.
func (t *Talk) reply(call context.Context) {
	ctx, cancel := context.WithCancel(call)
	defer cancel()
	t.mu.Lock()
	typed, broken := t.typed, t.broken
	t.waiting, t.typed, t.cut, t.broken, t.saying = false, nil, cancel, "", ""
	from := t.heardAt.Add(breath)
	t.mu.Unlock()
	t.cfg.Now(Thinking, "", "")

	r, whole, complete := t.speak(ctx, typed, broken, from)

	r.Cut = ctx.Err() != nil
	hungUp := call.Err() != nil && len(typed) > 0
	if hungUp && complete {
		r = Reply{Spoken: whole, Chat: r.Chat}
	}
	t.mu.Lock()
	again := r.Cut && (r.Spoken == "" || hungUp) && !t.dropped
	t.dropped = false
	t.mu.Unlock()
	if !again && (r.Spoken != "" || r.Chat != "" || r.Err != nil) {
		t.cfg.Replied(r)
	}
	t.mu.Lock()
	t.asking, t.saidAt = strings.HasSuffix(r.Spoken, "?"), time.Now()
	if r.Cut {
		t.broken = r.Spoken
	}
	if again {
		t.waiting, t.typed, t.broken = t.waiting || len(typed) == 0, append(typed, t.typed...), broken
	} else {
		for _, m := range typed {
			m.Answered = true
			close(m.Done)
		}
	}
	t.cut = nil
	t.mu.Unlock()
	t.cfg.Now(Listening, "", "")
}

// piece is a sentence and its sound.
type piece struct {
	text  string
	sound []float32
}

// speak has the tutor answer and speaks the sentences as they come, not before from. whole is all there was to say, and complete
// is true when the answer came to its end.
func (t *Talk) speak(ctx context.Context, typed []*Typed, broken string, from time.Time) (r Reply, whole string, complete bool) {
	lines, sounds := make(chan string, 256), make(chan piece, 2)
	var wg sync.WaitGroup
	var answerErr, sayErr error
	v := &view{now: t.cfg.Now, state: Thinking}
	chat := ""
	wg.Go(func() {
		defer close(lines)
		whole, chat, answerErr = t.write(ctx, typed, broken, v, lines)
	})
	wg.Go(func() {
		defer close(sounds)
		sayErr = t.voice(ctx, lines, sounds)
	})
	r.Spoken = t.play(ctx, sounds, from, v)
	wg.Wait()
	r.Chat = chat
	if ctx.Err() == nil {
		r.Err = errors.Join(answerErr, sayErr)
	}

	return r, whole, answerErr == nil
}

// view joins what two goroutines know for Config.Now.
type view struct {
	now func(State, string, string)

	mu            sync.Mutex
	state         State
	saying, wrote string
}

func (v *view) set(change func()) {
	v.mu.Lock()
	defer v.mu.Unlock()
	change()
	v.now(v.state, v.saying, v.wrote)
}

// write has the tutor answer and hands the sentences on.
func (t *Talk) write(ctx context.Context, typed []*Typed, broken string, v *view, out chan<- string) (spoken, chat string, err error) {
	var cutter sentences
	emit := func(list []string) {
		for _, s := range list {
			select {
			case out <- s:
			case <-ctx.Done():
			}
		}
	}
	text, taken := "", ""
	take := func(complete bool) {
		var spoken, now string
		spoken, now = t.cfg.Split(text, complete)
		more, goesOn := strings.CutPrefix(spoken, taken)
		if !goesOn { // the answer broke off and begins anew
			cutter, more = sentences{}, spoken
		}
		emit(cutter.add(more))
		taken = spoken
		if now != chat {
			chat = now
			emit(cutter.rest()) // nothing more is spoken, so the last sentence need not wait for the code
			v.set(func() { v.wrote = chat })
		}
		for _, m := range typed {
			m.Show(Joined(spoken, chat))
		}
	}
	err = t.cfg.Answer(ctx, len(typed) > 0, broken, func(all string) {
		text = all
		take(false)
	})
	take(true)
	emit(cutter.rest())
	if err == nil && chat != "" && strings.TrimSpace(taken) == "" {
		emit([]string{"It is in the chat."})
	}
	if err != nil && ctx.Err() == nil {
		emit([]string{"Sorry, I could not answer that. The chat says why."})
	}

	return strings.TrimSpace(taken), chat, err
}

// Joined is an answer as one text.
func Joined(spoken, chat string) string {
	return strings.TrimSpace(strings.TrimSpace(spoken) + "\n\n" + chat)
}

// voice makes sound of the sentences, up to the first that fails.
func (t *Talk) voice(ctx context.Context, in <-chan string, out chan<- piece) (err error) {
	for s := range in {
		if err != nil || ctx.Err() != nil {
			continue // the writer must not wait for a reader
		}
		var sound []float32
		if sound, err = t.cfg.Say(ctx, s); err != nil {
			continue
		}
		select {
		case out <- piece{s, sound}:
		case <-ctx.Done():
		}
	}

	return err
}

// play hands each sentence to the player when the one before it ends, and returns what was heard.
func (t *Talk) play(ctx context.Context, in <-chan piece, from time.Time, v *view) (heard string) {
	ends := time.Now()
	if from = from.Add(overlap); from.After(ends) {
		ends = from
	}
	for p := range in {
		if !sleep(ctx, time.Until(ends)-overlap) {
			continue
		}
		heard = strings.TrimSpace(heard + " " + p.text)
		t.mu.Lock()
		t.saying = heard
		t.mu.Unlock()
		length := t.cfg.Play(p.sound)
		if now := time.Now(); ends.Before(now) {
			ends = now
		}
		ends = ends.Add(length)
		v.set(func() { v.state, v.saying = Speaking, heard })
	}
	if heard != "" {
		sleep(ctx, time.Until(ends))
	}

	return heard
}

// sleep waits for d and says whether ctx is still going.
func sleep(ctx context.Context, d time.Duration) bool {
	if d <= 0 {
		return ctx.Err() == nil
	}
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return false
	case <-timer.C:
		return true
	}
}
