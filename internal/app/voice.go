package app

import (
	"context"
	"errors"
	"reflect"
	"sync"
	"time"

	"github.com/egoist/mygo"

	"github.com/otal-labs/low-level-learning/internal/chat"
	"github.com/otal-labs/low-level-learning/internal/render"
	"github.com/otal-labs/low-level-learning/internal/settings"
	"github.com/otal-labs/low-level-learning/internal/tools"
	"github.com/otal-labs/low-level-learning/internal/tutor"
)

// Voice is a spoken conversation with the tutor. There is at most one.
type Voice struct {
	tutor  *Tutor
	speech *speech

	mu    sync.Mutex
	now   Call
	call  *call
	later *time.Timer // sends what is being written
}

// CallState is what is going on in a call.
type CallState string

// The states of a call.
const (
	CallOff       CallState = "off"
	CallStarting  CallState = "starting"
	CallListening CallState = "listening"
	CallThinking  CallState = "thinking"
	CallSpeaking  CallState = "speaking"
	CallFailed    CallState = "failed"
)

// Call is the spoken conversation as it is now.
type Call struct {
	State    CallState `json:"state"`
	ThreadID string    `json:"threadId"`
	Muted    bool      `json:"muted"`
	// Hearing is what the learner is saying so far, Saying what of the answer has been spoken.
	Hearing string `json:"hearing"`
	Saying  string `json:"saying"`
	// Writing is what the tutor puts into the chat while it talks. It becomes a message when the answer is complete.
	Writing []render.Block `json:"writing"`
	// Error says why it failed.
	Error string `json:"error"`
	// StartedAt is milliseconds since 1970, 0 before it began.
	StartedAt int64 `json:"startedAt"`
}

// CallChanged is sent when a call changed.
var CallChanged = mygo.NewEvent[Call]("callChanged")

// CallLevel is how loud the learner is, from 0 to 1, about 15 times a second during a call.
var CallLevel = mygo.NewEvent[float64]("callLevel")

// Device is a microphone or a speaker.
type Device struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Devices are what can be picked.
type Devices struct {
	Microphones []Device `json:"microphones"`
	Speakers    []Device `json:"speakers"`
}

// Now returns the call as it is.
func (v *Voice) Now() Call {
	v.mu.Lock()
	defer v.mu.Unlock()

	return v.now
}

// Start begins a call in a thread with who the page showed, which the thread keeps from then on, also while nothing was said. What is said
// becomes messages of it, told by ThreadChanged. It returns at once, and CallChanged tells the rest.
func (v *Voice) Start(threadID string, who chat.Choice) error {
	if blocked := v.Blocker(); blocked != "" {
		return errors.New(blocked)
	}
	choice, err := v.tutor.settings.Get()
	if err != nil {
		return err
	}
	thread, err := v.tutor.chats.Get(threadID)
	if err != nil {
		return err
	}
	v.End()
	if thread.Provider == "" {
		if err := v.tutor.chats.Choose(threadID, who); err != nil {
			return err
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	c := &call{v: v, thread: threadID, who: who, cancel: cancel, done: make(chan struct{})}
	v.mu.Lock()
	if v.call != nil {
		v.mu.Unlock()
		cancel()

		return errors.New("another call just began")
	}
	v.call = c
	v.mu.Unlock()
	v.change(func(now *Call) { *now = Call{State: CallStarting, ThreadID: threadID} })
	go func() {
		defer close(c.done)
		defer cancel()
		err := c.run(ctx, choice)
		v.mu.Lock()
		mine := v.call == c
		if mine {
			v.call = nil
		}
		v.mu.Unlock()
		switch {
		case !mine: // failed already, or another call took its place
		case err != nil && ctx.Err() == nil:
			v.change(func(now *Call) { *now = Call{State: CallFailed, ThreadID: threadID, Error: tutor.Sentence(err)} })
		default:
			v.change(func(now *Call) { *now = Call{State: CallOff} })
		}
	}()

	return nil
}

// fail ends a call that cannot go on.
func (v *Voice) fail(c *call, err error) {
	v.mu.Lock()
	mine := v.call == c
	if mine {
		v.call = nil
	}
	v.mu.Unlock()
	if mine {
		v.change(func(now *Call) { *now = Call{State: CallFailed, ThreadID: c.thread, Error: tutor.Sentence(err)} })
	}
	c.cancel()
}

// current is the call that is going on, nil without one.
func (v *Voice) current() *call {
	v.mu.Lock()
	defer v.mu.Unlock()

	return v.call
}

// in is the conversation of a call in a thread, nil when there is none.
func (v *Voice) in(threadID string) *call {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.call == nil || v.call.thread != threadID || v.now.StartedAt == 0 {
		return nil
	}

	return v.call
}

// change edits the call and tells the page: at once when more than the writing changed, else at most every drawEvery.
func (v *Voice) change(edit func(*Call)) {
	v.mu.Lock()
	defer v.mu.Unlock()
	before := v.now
	edit(&v.now)
	before.Writing = v.now.Writing
	if reflect.DeepEqual(before, v.now) {
		if v.later == nil {
			v.later = time.AfterFunc(drawEvery, func() {
				v.mu.Lock()
				defer v.mu.Unlock()
				if v.later != nil {
					v.tell()
				}
			})
		}

		return
	}
	v.tell()
}

// tell sends the call to the page. The caller holds mu.
func (v *Voice) tell() {
	if v.later != nil {
		v.later.Stop()
		v.later = nil
	}
	_ = CallChanged.Broadcast(v.now)
}

// End hangs up.
func (v *Voice) End() {
	if c := v.current(); c != nil {
		c.cancel()
		<-c.done
	}
}

// Mute turns the learner's microphone off or on.
func (v *Voice) Mute(muted bool) {
	if c := v.current(); c != nil {
		c.muted.Store(muted)
		v.change(func(now *Call) { now.Muted, now.Hearing = muted, "" })
	}
}

// Hush stops the tutor in the middle of what it says.
func (v *Voice) Hush() {
	if c := v.current(); c != nil && v.in(c.thread) != nil {
		c.talk.Hush()
	}
}

// Devices returns the microphones and speakers.
func (v *Voice) Devices() (Devices, error) { return devices() }

// Blocker says why a call is not possible here, empty when it is.
func (v *Voice) Blocker() string {
	if !tools.Runs(tools.Voice) {
		return "Calls do not work on this kind of computer yet. Writing with the tutor does."
	}
	if !v.speech.files.Here(tools.Voice) {
		return "Calls need the speech models, which are not on this computer yet."
	}

	return ""
}

// changed takes over new settings during a call.
func (v *Voice) changed(before, now settings.Settings) {
	c := v.current()
	if c == nil {
		return
	}
	c.apply(now)
	if before.Microphone != now.Microphone && v.in(c.thread) != nil {
		if err := c.listen(&now.Microphone); err != nil {
			v.fail(c, err)
		}
	}
}
