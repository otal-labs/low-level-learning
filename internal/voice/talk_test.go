package voice

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"
)

// table is a conversation whose tutor and voice are made up. Every word takes 300 ms to say.
type table struct {
	*Talk

	mu     sync.Mutex
	log    []string // what came into the conversation, in order
	said   []string // what was made into sound
	hushed int
}

func (b *table) note(format string, args ...any) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.log = append(b.log, fmt.Sprintf(format, args...))
}

// sit begins a conversation whose tutor takes a second, and then gives the answer for the number of the question.
func sit(t *testing.T, answers ...string) *table {
	b := &table{}
	asked := 0
	b.Talk = NewTalk(Config{
		Keep: func(text string) { b.note("learner: %s", text) },
		Answer: func(ctx context.Context, typed bool, cut string, show func(string)) error {
			if cut != "" {
				b.note("(heard until: %s)", cut)
			}
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Second):
			}
			answer := answers[min(asked, len(answers)-1)]
			asked++
			if answer == "" {
				return errors.New("it broke")
			}
			show(answer)

			return nil
		},
		Split: func(text string, _ bool) (string, string) {
			spoken, chat, _ := strings.Cut(text, "|")

			return spoken, chat
		},
		Say: func(_ context.Context, text string) ([]float32, error) {
			b.mu.Lock()
			defer b.mu.Unlock()
			b.said = append(b.said, text)

			return make([]float32, len(strings.Fields(text))), nil
		},
		Play: func(samples []float32) time.Duration { return time.Duration(len(samples)) * 300 * time.Millisecond },
		Hush: func() { b.hushed++ },
		Now:  func(State, string, string) {},
		Replied: func(r Reply) {
			b.note("tutor: %s|%s (cut %v, %v)", r.Spoken, r.Chat, r.Cut, r.Err)
		},
	})
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() { b.Run(ctx); close(done) }()
	t.Cleanup(func() { cancel(); <-done })

	return b
}

func (b *table) want(t *testing.T, want ...string) {
	t.Helper()
	b.mu.Lock()
	defer b.mu.Unlock()
	if got := strings.Join(b.log, "\n"); got != strings.Join(want, "\n") {
		t.Errorf("the conversation is\n%s\nand not\n%s", got, strings.Join(want, "\n"))
	}
}

const long = "Look at line six of it. The loop begins with one there. Which number is that?"

func TestTheChatIsNotSpoken(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := sit(t, "It is in the chat now.|int x = 1;")
		b.Heard("show me an example")
		time.Sleep(20 * time.Second)
		b.want(t, "learner: show me an example", "tutor: It is in the chat now.|int x = 1; (cut false, <nil>)")
		if len(b.said) != 1 || b.said[0] != "It is in the chat now." {
			t.Errorf("it said %q", b.said)
		}
	})
}

func TestTalkingOverIt(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := sit(t, long, "Yes.")
		b.Heard("what is wrong here")
		time.Sleep(2 * time.Second) // in the first sentence
		b.Hearing("okay")           // only a nod
		if b.hushed != 0 {
			t.Error("a nod stopped it")
		}
		b.Hearing("wait is")
		b.Heard("wait is it the four")
		time.Sleep(20 * time.Second)
		b.want(t, "learner: what is wrong here", "tutor: Look at line six of it.| (cut true, <nil>)",
			"learner: wait is it the four", "(heard until: Look at line six of it.)", "tutor: Yes.| (cut false, <nil>)")
	})
}

func TestAnAnswerThatWasTooEarlyIsDropped(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := sit(t, "Answers both.")
		b.Heard("my loop is")
		time.Sleep(700 * time.Millisecond) // the tutor is still thinking
		b.Hearing("not doing")
		b.Heard("not doing anything")
		time.Sleep(20 * time.Second)
		b.want(t, "learner: my loop is", "learner: not doing anything", "tutor: Answers both.| (cut false, <nil>)")
	})
}

func TestItDoesNotAnswerItself(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := sit(t, long)
		b.Heard("what is wrong here")
		time.Sleep(2 * time.Second)
		b.Hearing("look at")
		b.Heard("look at nine six of it") // as the microphone brings it back, with a word misheard
		time.Sleep(20 * time.Second)
		b.want(t, "learner: what is wrong here", "tutor: "+long+"| (cut false, <nil>)")
	})
}

func TestHushIsNotAnsweredAgain(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := sit(t, long)
		b.Heard("what is wrong here")
		time.Sleep(500 * time.Millisecond)
		b.Hush()
		time.Sleep(20 * time.Second)
		m := &Typed{Show: func(string) {}, Done: make(chan struct{})}
		if err := b.Write(m, func() error { b.note("typed: and here"); return nil }); err != nil {
			t.Fatal(err)
		}
		time.Sleep(500 * time.Millisecond)
		b.Hush()
		if <-m.Done; !m.Answered {
			t.Error("the app would answer it in writing after all")
		}
		b.want(t, "learner: what is wrong here", "typed: and here")
	})
}

func TestTypingDuringACall(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := sit(t, long, "Here.|code")
		b.Heard("what is wrong here")
		time.Sleep(2 * time.Second)
		shown := ""
		m := &Typed{Show: func(text string) { shown = text }, Done: make(chan struct{})}
		if err := b.Write(m, func() error { b.note("typed: show me"); return nil }); err != nil {
			t.Fatal(err)
		}
		<-m.Done
		if !m.Answered {
			t.Error("the app would answer it again in writing")
		}
		b.want(t, "learner: what is wrong here", "tutor: Look at line six of it.| (cut true, <nil>)",
			"typed: show me", "(heard until: Look at line six of it.)", "tutor: Here.|code (cut false, <nil>)")
		if shown != "Here.\n\ncode" {
			t.Errorf("the page showed %q", shown)
		}
	})
}

// A typed question is answered in the chat, and that does not end with the voice.
func TestHangingUpKeepsATypedAnswer(t *testing.T) {
	for _, c := range []struct {
		after    time.Duration
		slow     bool // it says a sentence and is still making the rest
		answered bool
		want     []string
	}{
		{1500 * time.Millisecond, false, true, []string{"typed: show me", "tutor: " + long + "|code (cut false, <nil>)"}}, // it speaks the first sentence
		{1500 * time.Millisecond, true, false, []string{"typed: show me"}},
		{500 * time.Millisecond, false, false, []string{"typed: show me"}}, // the tutor thinks: the app has it answer in writing
	} {
		synctest.Test(t, func(t *testing.T) {
			b := sit(t, long+"|code")
			if c.slow {
				b.cfg.Answer = func(ctx context.Context, _ bool, _ string, show func(string)) error {
					show("Look at line six of it. The loop")
					<-ctx.Done()

					return ctx.Err()
				}
			}
			ctx, hangUp := context.WithCancel(t.Context())
			second := NewTalk(b.cfg)
			over := make(chan struct{})
			go func() { second.Run(ctx); close(over) }()
			m := &Typed{Show: func(string) {}, Done: make(chan struct{})}
			if err := second.Write(m, func() error { b.note("typed: show me"); return nil }); err != nil {
				t.Fatal(err)
			}
			time.Sleep(c.after)
			hangUp()
			<-over
			if <-m.Done; m.Answered != c.answered {
				t.Errorf("answered: %v", m.Answered)
			}
			b.want(t, c.want...)
		})
	}
}

func TestAFailureIsSaidAndKept(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := sit(t, "", "Again.")
		b.Heard("hello there you")
		time.Sleep(20 * time.Second)
		b.Heard("and now")
		time.Sleep(20 * time.Second)
		b.want(t, "learner: hello there you", "tutor: Sorry, I could not answer that. The chat says why.| (cut false, it broke)",
			"learner: and now", "tutor: Again.| (cut false, <nil>)")
	})
}

// The last thing the tutor said is often what the answer to it repeats.
func TestAnAnswerInTheTutorsWordsIsHeard(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := sit(t, "Does it stop at the last one, or one past it?", "Right.")
		b.Heard("what is wrong here")
		time.Sleep(6 * time.Second) // it has spoken
		b.Begins()
		b.Heard("one past it")
		time.Sleep(20 * time.Second)
		b.want(t, "learner: what is wrong here", "tutor: Does it stop at the last one, or one past it?| (cut false, <nil>)",
			"learner: one past it", "tutor: Right.| (cut false, <nil>)")
	})
}

func TestAnAnswerThatBeginsAnewIsSpokenAnew(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		b := sit(t, "")
		b.cfg.Answer = func(_ context.Context, _ bool, _ string, show func(string)) error {
			show("Look at line six of it. The loop begins")
			time.Sleep(time.Second)
			show("Try.")

			return nil
		}
		b.Heard("what is wrong here")
		time.Sleep(20 * time.Second)
		b.want(t, "learner: what is wrong here", "tutor: Look at line six of it. Try.| (cut false, <nil>)")
	})
}

func TestASentenceWithoutAnEndIsCut(t *testing.T) {
	var cutter sentences
	text := strings.Repeat("and then it goes on ", 60)
	got := cutter.add(text)
	got = append(got, cutter.rest()...)
	for _, s := range got {
		if len(s) > 300 {
			t.Errorf("a piece has %d characters", len(s))
		}
	}
	if strings.Join(got, " ") != strings.TrimSpace(text) {
		t.Errorf("it says %q", got)
	}
}
