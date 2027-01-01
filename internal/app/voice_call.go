package app

import (
	"context"
	"errors"
	"log"
	"sync"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo/audio"
	"github.com/egoist/mygo/plugins/audiocapture"

	"github.com/otal-labs/low-level-learning/internal/chat"
	"github.com/otal-labs/low-level-learning/internal/render"
	"github.com/otal-labs/low-level-learning/internal/settings"
	"github.com/otal-labs/low-level-learning/internal/tools"
	"github.com/otal-labs/low-level-learning/internal/tutor"
	"github.com/otal-labs/low-level-learning/internal/voice"
)

const (
	// speechIdle is how long the voice stays loaded after a call, for the next one to begin at once.
	speechIdle = 10 * time.Minute
	// roomEcho is how long a room goes on sounding after the tutor's last word.
	roomEcho = 300 * time.Millisecond
	// drawEvery bounds how often a call that is being written in is sent to the page.
	drawEvery = 100 * time.Millisecond
)

// speech is what hears and what speaks. Both stay loaded between calls.
type speech struct {
	files *tools.Store
	dir   string

	mu     sync.Mutex
	hears  *voice.Recognizer
	speaks *voice.Speaker
	stop   context.CancelFunc // of speaks
	calls  int                // that use it. One that failed can still be ending when the next begins
	idle   *time.Timer
}

// load is followed by rest, also when it failed.
func (s *speech) load(ctx context.Context) (*voice.Recognizer, *voice.Speaker, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.calls++
	if s.idle != nil {
		s.idle.Stop()
	}
	paths, err := s.files.Paths(ctx, tools.Voice)
	if errors.Is(err, tools.ErrMissing) {
		_ = DownloadsChanged.Broadcast(struct{}{}) // it looked as if it was here, and is offered from now on
	}
	if err != nil {
		return nil, nil, err
	}
	if s.hears == nil {
		if s.hears, err = voice.NewRecognizer(paths["freya-stt"], paths["freya-en"], paths["freya-en-tokenizer"], paths["freya-en-language"]); err != nil {
			return nil, nil, err
		}
	}
	if s.speaks != nil {
		select {
		case <-s.speaks.Done():
		default:
			return s.hears, s.speaks, nil
		}
	}
	own, stop := context.WithCancel(context.Background()) // it outlives the call
	defer context.AfterFunc(ctx, stop)()                  // but not one that is hung up while it loads
	s.speaks, err = voice.NewSpeaker(own, voice.SpeakerFiles{Server: paths["audio-cpp"], Model: paths["kokoro"], ESpeak: paths["espeak-ng"], Dir: s.dir})
	if err != nil {
		stop()
		s.speaks = nil

		return nil, nil, err
	}
	s.stop = stop

	return s.hears, s.speaks, nil
}

// rest lets the voice go when no call comes for a while.
func (s *speech) rest() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.calls--; s.calls == 0 {
		s.idle = time.AfterFunc(speechIdle, s.close)
	}
}

func (s *speech) close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.speaks != nil && s.calls == 0 {
		s.stop()
		<-s.speaks.Done()
		s.speaks = nil
	}
}

// call is one spoken conversation.
type call struct {
	v      *Voice
	thread string
	cancel context.CancelFunc
	done   chan struct{}
	talk   *voice.Talk
	ear    *voice.Ear

	muted, headphones atomic.Bool
	speed             atomic.Value // float64
	// audible is until when the tutor is heard, in nanoseconds since 1970.
	audible atomic.Int64
	chunks  atomic.Int64

	mu     sync.Mutex
	rec    *audiocapture.Recorder
	player *audio.Player
	who    chat.Choice // who got the last question, and answers it
	by     string      // who answered last
	over   bool        // no microphone is opened any more
}

// change edits what the page sees of the call, unless it failed or another one took its place.
func (c *call) change(edit func(*Call)) {
	c.v.change(func(now *Call) {
		if c.v.call == c {
			edit(now)
		}
	})
}

// run is a call from its beginning to its end. It returns why it could not go on, nil when the learner hung up.
func (c *call) run(ctx context.Context, choice settings.Settings) error {
	defer c.v.speech.rest()
	hears, speaks, err := c.v.speech.load(ctx)
	if err != nil {
		return err
	}
	c.apply(choice)
	c.ear = voice.NewEar(hears.Hear)
	t := c.v.tutor
	c.talk = voice.NewTalk(voice.Config{
		Keep: func(text string) {
			c.change(func(now *Call) { now.Hearing = "" })
			c.keep(chat.Message{Role: chat.Learner, Text: text, Spoken: true})
		},
		Answer: func(ctx context.Context, typed bool, cut string, show func(string)) error {
			ctx, end := t.begin(ctx, c.thread)
			defer end()
			_, by, err := t.ask(ctx, c.thread, c.asked(), tutor.How{Call: true, Heard: !typed, Cut: cut}, show)
			c.mu.Lock()
			c.by = by
			c.mu.Unlock()

			return err
		},
		Split: tutor.Split, Say: speaks.Say, Play: c.play, Hush: c.hush,
		Now: func(state voice.State, saying, writing string) {
			c.change(func(now *Call) {
				now.State, now.Saying, now.Writing = CallState(state), saying, nil
				if writing != "" {
					now.Writing = render.Markdown(writing)
				}
			})
		},
		Replied: func(r voice.Reply) {
			c.mu.Lock()
			m := chat.Message{Role: chat.Tutor, Text: voice.Joined(r.Spoken, r.Chat), Spoken: true, Provider: c.by}
			c.mu.Unlock()
			if r.Err != nil {
				m.Error = tutor.Sentence(r.Err)
			}
			c.keep(m)
		},
	})
	var ears sync.WaitGroup
	ears.Go(func() {
		c.ear.Run(c.talk.Begins, func(text string) {
			if c.talk.Hearing(text) {
				c.change(func(now *Call) { now.Hearing = text })
			}
		}, c.talk.Heard)
	})
	defer ears.Wait()
	defer c.ear.Close()
	defer c.listen(nil)
	if err := c.listen(&choice.Microphone); err != nil {
		return err
	}
	if r, _, provider, err := t.request(c.thread, c.asked(), tutor.How{Call: true}); err != nil {
		return err
	} else if provider == tutor.Provider(t.claude) {
		go func() { _ = t.claude.Warm(r) }() // the first answer says what is wrong, if anything
	} else if provider == tutor.Provider(t.local) {
		t.start(settings.Local, false) // it may have left the graphics card, and takes seconds to come back
	}
	c.change(func(now *Call) { now.State, now.StartedAt = CallListening, time.Now().UnixMilli() })
	talking := make(chan struct{})
	go func() {
		defer close(talking)
		c.talk.Run(ctx)
	}()
	defer func() { <-talking }()
	defer c.cancel()
	defer c.hush()
	select {
	case <-ctx.Done():
		return nil
	case <-speaks.Done():
		c.v.fail(c, errors.New("the voice stopped working. Call again")) // here, since what ends the call looks like hanging up

		return nil
	}
}

func (c *call) asked() chat.Choice {
	c.mu.Lock()
	defer c.mu.Unlock()

	return c.who
}

func (c *call) asks(who chat.Choice) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.who = who
}

func (c *call) keep(m chat.Message) {
	t := c.v.tutor
	var err error
	if m.Role == chat.Learner {
		var who chat.Choice
		if who, err = t.whoIn(c.thread); err == nil {
			c.asks(who)
			_, err = t.question(c.thread, who, m)
		}
	} else {
		_, err = t.chats.Add(c.thread, m)
	}
	if err != nil {
		c.v.fail(c, err)

		return
	}
	_ = ThreadChanged.Broadcast(c.thread)
}

// typed answers a message the learner wrote during the call. It is false when the call ended before the answer.
func (c *call) typed(ctx context.Context, who chat.Choice, emit func(AnswerEvent) error, prepare func() error) (answered bool, err error) {
	stream := blocks{emit: emit}
	m := &voice.Typed{Show: stream.show, Done: make(chan struct{})}
	if err := c.talk.Write(m, func() error { c.asks(who); return prepare() }); err != nil {
		return false, err
	}
	select {
	case <-ctx.Done():
		c.talk.Hush()
		<-c.after(m.Done)
	case <-c.after(m.Done):
	}
	if !m.Answered {
		return false, nil
	}
	thread, err := c.v.tutor.chats.Get(c.thread)
	if err != nil {
		return false, err
	}
	last := thread.Messages[len(thread.Messages)-1]
	if last.Role != chat.Tutor {
		return true, nil // hushed before a word of it was heard
	}

	return true, emit(AnswerEvent{Kind: AnswerDone, Message: shown(last)})
}

// after is closed with done, or with the call.
func (c *call) after(done chan struct{}) <-chan struct{} {
	either := make(chan struct{})
	go func() {
		defer close(either)
		select {
		case <-done:
		case <-c.done:
		}
	}()

	return either
}

// apply takes over settings that can change during a call.
func (c *call) apply(choice settings.Settings) {
	c.headphones.Store(choice.Headphones)
	c.speed.Store(choice.SpeakSpeed)
	pick("PULSE_SINK", choice.Speaker)
}

// listen opens a microphone in place of the one that is open. nil closes it for good.
func (c *call) listen(device *string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.rec != nil {
		_ = c.rec.Close()
		c.rec = nil
	}
	if c.over = c.over || device == nil; c.over {
		return nil
	}
	pick("PULSE_SOURCE", *device)
	rec, err := audiocapture.Open(audiocapture.Options{
		Format: audiocapture.PresetSpeech, FrameDuration: 20 * time.Millisecond, HighPass: true, OnSamples: c.heard,
		OnError: func(err error) {
			log.Print(err)
			c.v.fail(c, errors.New("the microphone stopped. If it was unplugged, plug it in or pick another in the settings, and call again"))
		},
	})
	if err == nil {
		err = rec.Start()
	}
	switch {
	case errors.Is(err, audiocapture.ErrNoDevice), errors.Is(err, audiocapture.ErrDeviceNotFound):
		return errors.New("there is no microphone. Plug one in, or pick another in the settings")
	case errors.Is(err, audiocapture.ErrPermissionDenied):
		return errors.New("this app may not use the microphone. Allow it in the system's settings")
	case err != nil:
		log.Print(err) // about sources and formats, which say nothing to a learner

		return errors.New("the microphone could not be opened. Plug one in, or pick another in the settings")
	}
	c.rec = rec

	return nil
}

// deaf says whether the microphone is not to be heard: while it is muted, and with speakers while the tutor sounds.
func (c *call) deaf(now time.Time) bool {
	return c.muted.Load() || !c.headphones.Load() && now.Add(-roomEcho).UnixNano() < c.audible.Load()
}

func (c *call) heard(samples []float32, info audiocapture.FrameInfo) {
	level := 0.0
	if c.deaf(time.Now()) {
		samples = nil
	} else {
		level = min(max((float64(info.Level.RMSDB)+55)/40, 0), 1) // from a quiet room to somebody close
	}
	c.ear.Listen(samples)
	if c.chunks.Add(1)%3 == 0 { // of 20 ms each
		_ = CallLevel.Broadcast(level)
	}
}

func (c *call) play(samples []float32) time.Duration {
	speed, _ := c.speed.Load().(float64)
	sound := audio.NewSound(voice.Rate, 1, samples)
	length := time.Duration(float64(sound.Duration()) / speed)
	c.mu.Lock()
	defer c.mu.Unlock()
	c.player = sound.NewPlayer().SetPreservesPitch(true).SetSpeed(speed)
	c.audible.Store(max(c.audible.Load(), time.Now().UnixNano()) + int64(length))
	c.player.Play()

	return length
}

func (c *call) hush() {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.player != nil {
		c.player.Stop()
	}
	c.audible.Store(time.Now().UnixNano())
}
