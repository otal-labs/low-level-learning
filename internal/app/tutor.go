package app

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/egoist/mygo"

	"github.com/otal-labs/low-level-learning/curriculum"
	"github.com/otal-labs/low-level-learning/internal/chat"
	"github.com/otal-labs/low-level-learning/internal/memories"
	"github.com/otal-labs/low-level-learning/internal/render"
	"github.com/otal-labs/low-level-learning/internal/secret"
	"github.com/otal-labs/low-level-learning/internal/settings"
	"github.com/otal-labs/low-level-learning/internal/tools"
	"github.com/otal-labs/low-level-learning/internal/tutor"
	"github.com/otal-labs/low-level-learning/internal/tutor/anthropic"
	"github.com/otal-labs/low-level-learning/internal/tutor/claude"
	"github.com/otal-labs/low-level-learning/internal/tutor/local"
)

// Tutor is the conversations and the model that answers.
type Tutor struct {
	course   *Course
	chats    *chat.Store
	settings *settings.Store
	memories *memories.Store
	claude   *claude.Provider
	local    *local.Provider
	api      *anthropic.Provider
	key      *secret.Store // for Anthropic's API
	voice    *Voice
	// forget deletes a conversation outside of the database.
	forget func(id string) error

	mu   sync.Mutex
	work Work
	busy map[string]*turn // the answers on their way, by thread
	// onCard counts the answers the local tutor is giving. left is true once the learner went to another one, so that the last of
	// them gives the graphics card back.
	onCard int
	left   bool
	idle   *time.Timer // gives it back too, when nobody asked the local tutor for cardIdle
}

// cardIdle is a variable only for the tests.
var cardIdle = 10 * time.Minute

// turn is an answer on its way.
type turn struct {
	cancel context.CancelFunc
	done   chan struct{}
}

// Work is what the learner has in front of them, which goes with a question while the setting ShowWork is on.
type Work struct {
	LessonID string              `json:"lessonId"`
	Language curriculum.Language `json:"language"`
	Files    map[string]string   `json:"files"`
	// Messages are the compiler's, Terminal the end of what the program printed, Checks the failed ones in words.
	Messages string `json:"messages"`
	Terminal string `json:"terminal"`
	Checks   string `json:"checks"`
	// Again are the questions of finished lessons that just went wrong, when the learner asks from there.
	Again string `json:"again"`
}

// AnswerKind says what an AnswerEvent holds.
type AnswerKind string

// The kinds: the learner's message as it was kept, pieces of the answer, and the whole answer at the end.
const (
	AnswerAsked AnswerKind = "asked"
	AnswerText  AnswerKind = "text"
	AnswerDone  AnswerKind = "done"
)

// AnswerEvent is a step of an answer.
type AnswerEvent struct {
	Kind AnswerKind `json:"kind"`
	// From and Blocks belong to "text": the answer's blocks from that index on, in place of those the page has.
	From   int            `json:"from"`
	Blocks []render.Block `json:"blocks"`
	// Message belongs to "asked" and "done".
	Message Message `json:"message"`
}

// Message is a message ready to show.
type Message struct {
	chat.Message
	Blocks []render.Block `json:"blocks"`
}

// Thread is a conversation ready to show.
type Thread struct {
	chat.Summary
	Messages []Message `json:"messages"`
}

// TutorState is whether the tutor can answer.
type TutorState string

// The states.
const (
	TutorOff      TutorState = "off"
	TutorStarting TutorState = "starting"
	TutorReady    TutorState = "ready"
	TutorFailed   TutorState = "failed"
)

// ProviderStatus is one tutor the learner can pick.
type ProviderStatus struct {
	ID    settings.ProviderID `json:"id"`
	Name  string              `json:"name"`
	State TutorState          `json:"state"`
	// Detail says what is wrong or what it is doing, in words the learner can act on.
	Detail string `json:"detail"`
	// Leaves is true when what the tutor is shown leaves this computer.
	Leaves bool `json:"leaves"`
	// KeySaved is true when the learner saved a key for it. The key itself never comes to the page.
	KeySaved bool `json:"keySaved"`
	// Unfit is true when this computer has no graphics card that can run it, and nothing was given that runs it elsewhere.
	Unfit bool `json:"unfit"`
	// Models are what it can answer with, the recommended one first.
	Models []Model `json:"models"`
	// Efforts are the levels of thinking that a model server of the learner's own has. Without any, the local tutor thinks or does not.
	Efforts []settings.Effort `json:"efforts"`
}

// TutorChanged is sent when a provider's state changed. Fetch the providers again.
var TutorChanged = mygo.NewEvent[struct{}]("tutorChanged")

// ThreadChanged is sent with a thread's ID when something other than the page's own call added to it, such as a call.
var ThreadChanged = mygo.NewEvent[string]("threadChanged")

// Threads returns the conversations, the newest first. An empty lessonID returns all of them.
func (t *Tutor) Threads(lessonID string) ([]chat.Summary, error) { return t.chats.List(lessonID) }

func shown(m chat.Message) Message { return Message{Message: m, Blocks: render.Markdown(m.Text)} }

func ready(v chat.Thread) Thread {
	out := Thread{Summary: v.Summary(), Messages: make([]Message, 0, len(v.Messages))}
	for _, m := range v.Messages {
		out.Messages = append(out.Messages, shown(m))
	}

	return out
}

// Thread returns a conversation.
func (t *Tutor) Thread(id string) (Thread, error) {
	v, err := t.chats.Get(id)

	return ready(v), err
}

// NewThread begins a conversation, or returns the one about the same thing that is still empty. lessonID and language are
// empty for one about nothing in particular.
func (t *Tutor) NewThread(lessonID string, language curriculum.Language) (Thread, error) {
	if lessonID != "" {
		if _, _, err := open(lessonID, language); err != nil {
			return Thread{}, err
		}
	}
	v, err := t.chats.Create(lessonID, language)
	if c := t.voice.current(); err == nil && v.Provider != "" && (c == nil || c.thread != v.ID) {
		v.Choice = chat.Choice{} // picked when it was begun and left empty: now it begins like a new one
		err = t.chats.Choose(v.ID, v.Choice)
	}

	return ready(v), err
}

// RenameThread changes a conversation's title.
func (t *Tutor) RenameThread(id, title string) error { return t.chats.Rename(id, title) }

// DeleteThread removes a conversation for good, also from the copies and from what the version before the database left.
func (t *Tutor) DeleteThread(id string) error {
	if t.voice.in(id) != nil {
		t.voice.End()
	}
	_, end := t.begin(context.Background(), id)
	defer end()
	go t.claude.Forget(id)

	if err := t.chats.Delete(id); err != nil {
		return err
	}

	return t.forget(id)
}

// ShowWork tells the tutor what the learner has in front of them. The page calls it when that changed and it has been quiet
// for a moment, and right before Send.
func (t *Tutor) ShowWork(work Work) {
	work.Files = maps.Clone(work.Files)
	t.mu.Lock()
	defer t.mu.Unlock()
	t.work = work
}

// begin makes room for an answer in a thread: one that is on its way there is stopped first, and what came of it is kept.
func (t *Tutor) begin(ctx context.Context, threadID string) (context.Context, func()) {
	ctx, cancel := context.WithCancel(ctx)
	mine := &turn{cancel: cancel, done: make(chan struct{})}
	for {
		t.mu.Lock()
		other := t.busy[threadID]
		if other == nil {
			t.busy[threadID] = mine
			t.mu.Unlock()

			break
		}
		t.mu.Unlock()
		other.cancel()
		<-other.done
	}

	return ctx, func() {
		cancel()
		t.mu.Lock()
		delete(t.busy, threadID)
		t.mu.Unlock()
		close(mine.done)
	}
}

// stopAll ends every answer and waits until what came of it is kept.
func (t *Tutor) stopAll() {
	t.mu.Lock()
	threads := slices.Collect(maps.Keys(t.busy))
	t.mu.Unlock()
	var wg sync.WaitGroup
	for _, id := range threads {
		wg.Go(func() {
			_, end := t.begin(context.Background(), id)
			end()
		})
	}
	wg.Wait()
}

// maxQuestion is how long a message may be, about 5000 tokens.
const maxQuestion = 20000

// Send asks the tutor and streams the answer. who is the one the page showed when the question was sent: nobody else gets it, whatever is
// picked meanwhile. Canceling the call stops the answer and keeps what came. During a spoken call in the same thread the answer is also spoken.
func (t *Tutor) Send(ctx context.Context, threadID, text string, who chat.Choice, answer *mygo.Channel[AnswerEvent]) error {
	return t.send(ctx, threadID, text, who, answer.Send)
}

func (t *Tutor) send(ctx context.Context, threadID, text string, who chat.Choice, emit func(AnswerEvent) error) error {
	text = strings.TrimSpace(text)
	if text == "" {
		return errors.New("write something first")
	}
	if n := utf8.RuneCountInString(text); n > maxQuestion {
		return fmt.Errorf("this message is too long: %d characters, and %d fit", n, maxQuestion)
	}

	return t.reply(ctx, threadID, who, emit, func() error {
		asked, err := t.question(threadID, who, chat.Message{Role: chat.Learner, Text: text})
		if err != nil {
			return err
		}

		return emit(AnswerEvent{Kind: AnswerAsked, Message: shown(asked)})
	})
}

// question keeps what the learner said with who gets it. The first one is where a conversation gets a tutor of its own.
func (t *Tutor) question(threadID string, who chat.Choice, m chat.Message) (chat.Message, error) {
	thread, err := t.chats.Get(threadID)
	if err != nil {
		return m, err
	}
	_, m.Provider, _ = t.provider(who) // one that does not exist is told in the answer
	if m, err = t.chats.Add(threadID, m); err != nil || thread.Provider != "" {
		return m, err
	}

	return m, t.chats.Choose(threadID, who)
}

// whoIn is the tutor of a conversation now.
func (t *Tutor) whoIn(threadID string) (chat.Choice, error) {
	v, err := t.settings.Get()
	if err != nil {
		return chat.Choice{}, err
	}
	thread, err := t.chats.Get(threadID)

	return whoAnswers(thread, v), err
}

// whoAnswers is the tutor of a conversation: its own, or the one that new conversations begin with.
func whoAnswers(thread chat.Thread, v settings.Settings) chat.Choice {
	switch {
	case thread.Provider != "":
		return thread.Choice
	case v.Provider == settings.Local:
		return chat.Choice{Provider: v.Provider, Effort: v.LocalEffort}
	}

	return chat.Choice{Provider: v.Provider, Model: v.ClaudeModel, Effort: v.ClaudeEffort}
}

// Choose has another tutor answer in a conversation from its next question on. New ones begin with it too. An answer that is on its way
// goes on. threadID is empty where nothing was asked yet.
func (t *Tutor) Choose(threadID string, who chat.Choice) error {
	if _, _, err := t.provider(who); err != nil {
		return err
	}
	if !who.Provider.Has(who.Effort) {
		return fmt.Errorf("this tutor has no effort called %q", who.Effort)
	}
	v, err := t.settings.Get()
	if err != nil {
		return err
	}
	if v.Provider = who.Provider; who.Model != "" {
		v.ClaudeModel, v.ClaudeEffort = who.Model, who.Effort
	} else if who.Effort != settings.Usual {
		v.LocalEffort = who.Effort
	}
	if err := errors.Join(t.chats.Choose(threadID, who), t.settings.Save(v)); err != nil {
		return err
	}
	t.start(who.Provider, false)

	return nil
}

// reply prepares the conversation and answers its last message, aloud during a call in it.
func (t *Tutor) reply(ctx context.Context, threadID string, who chat.Choice, emit func(AnswerEvent) error, prepare func() error) error {
	if c := t.voice.in(threadID); c != nil {
		answered, err := c.typed(ctx, who, emit, prepare)
		if answered || err != nil || ctx.Err() != nil {
			return errors.Join(err, ctx.Err())
		}
		prepare = func() error { return nil } // the call ended before the answer: give it in writing
	}
	ctx, end := t.begin(ctx, threadID)
	defer end()
	if err := prepare(); err != nil {
		return err
	}

	return t.answer(ctx, threadID, who, emit)
}

// Retry has who answer the learner's last message again. The last answer stays until there is another one.
func (t *Tutor) Retry(ctx context.Context, threadID string, who chat.Choice, answer *mygo.Channel[AnswerEvent]) error {
	return t.retry(ctx, threadID, who, answer.Send)
}

func (t *Tutor) retry(ctx context.Context, threadID string, who chat.Choice, emit func(AnswerEvent) error) error {
	return t.reply(ctx, threadID, who, emit, func() error {
		if t.voice.in(threadID) == nil {
			return nil
		}

		return t.chats.DropAnswer(threadID) // a call answers the end of the conversation
	})
}

// answer streams the reply to a conversation's last question into the chat and keeps it in place of what was answered before. A tutor that
// fails is told in the message, with what came until then, unless there is a good answer that would have to go for it.
func (t *Tutor) answer(ctx context.Context, threadID string, who chat.Choice, emit func(AnswerEvent) error) error {
	stream := blocks{emit: emit}
	text, by, err := t.ask(ctx, threadID, who, tutor.How{}, stream.show)
	m := chat.Message{Role: chat.Tutor, Text: strings.TrimSpace(text), Provider: by}
	switch {
	case err != nil && ctx.Err() != nil && m.Text == "":
		return ctx.Err() //nolint:wrapcheck // the page's own
	case err != nil && ctx.Err() != nil:
		m.Error = "Stopped."
	case err != nil:
		m.Error = tutor.Sentence(err)
	case m.Text == "":
		m.Error = "The tutor gave no answer. Try again."
	}
	if m.Text == "" {
		if before, err := t.chats.Get(threadID); err != nil {
			return err
		} else if n := len(before.Messages); n > 0 && before.Messages[n-1].Role == chat.Tutor && before.Messages[n-1].Text != "" {
			return errors.New(m.Error)
		}
	}
	if m, err = t.chats.Answer(threadID, m); err != nil {
		return err
	}

	return emit(AnswerEvent{Kind: AnswerDone, Message: shown(m)})
}

// blocks sends an answer that is still arriving: only what changed, and at most 20 times a second. The end comes whole with
// "done", so a last piece that is held back is not lost.
type blocks struct {
	emit func(AnswerEvent) error
	last time.Time
	sent []render.Block
}

func (b *blocks) show(text string) {
	if time.Since(b.last) < 50*time.Millisecond {
		return
	}
	b.last = time.Now()
	now := render.Markdown(text)
	from := 0
	for from < len(now) && from < len(b.sent) && reflect.DeepEqual(now[from], b.sent[from]) {
		from++
	}
	if from == len(now) && from == len(b.sent) {
		return
	}
	b.sent = now
	_ = b.emit(AnswerEvent{Kind: AnswerText, From: from, Blocks: now[from:]}) // a page that is gone cancels the call
}

// ask has a tutor answer a conversation's last question. show gets the whole answer so far.
func (t *Tutor) ask(ctx context.Context, threadID string, who chat.Choice, how tutor.How, show func(string)) (text, by string, err error) {
	r, by, provider, err := t.request(threadID, who, how)
	if err == nil {
		err = ctx.Err() // one that was stopped while it waited goes to nobody
	}
	if err != nil {
		return "", by, err
	}
	for !how.Call && len(r.Messages) > 0 && r.Messages[len(r.Messages)-1].Role == chat.Tutor {
		r.Messages = r.Messages[:len(r.Messages)-1] // it is answered again
	}
	if len(r.Messages) == 0 || r.Messages[len(r.Messages)-1].Role != chat.Learner {
		return "", by, errors.New("there is no question to answer")
	}
	if provider == tutor.Provider(t.local) {
		t.mu.Lock()
		t.onCard, t.left = t.onCard+1, false
		t.mu.Unlock()
		defer t.leaveCard(1, false)
	}
	err = provider.Answer(ctx, r, func(answer string) {
		text = answer
		show(answer)
	})
	if provider == tutor.Provider(t.local) {
		_, by, _ = t.provider(who) // a model server says what its model is called only when it was asked something
	}

	return text, by, err
}

// leaveCard counts answers of the local tutor that ended, and stops it when nobody needs it any more: at once when the learner went to
// another one, and else after a while, unless new conversations begin with it.
func (t *Tutor) leaveCard(ended int, left bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.onCard, t.left = t.onCard-ended, t.left || left
	if t.onCard > 0 {
		return
	}
	if t.left && !t.calls(settings.Local) {
		go t.local.Stop()

		return
	}
	if t.idle != nil {
		t.idle.Stop()
	}
	t.idle = time.AfterFunc(cardIdle, func() {
		if v, err := t.settings.Get(); err == nil && v.Provider != settings.Local {
			t.leaveCard(0, true)
		}
	})
}

// calls says whether a tutor is the one in a call.
func (t *Tutor) calls(id settings.ProviderID) bool {
	c := t.voice.current()

	return c != nil && c.asked().Provider == id
}

// request is what a tutor is asked, by whom it is answered, and that tutor.
func (t *Tutor) request(threadID string, who chat.Choice, how tutor.How) (tutor.Request, string, tutor.Provider, error) {
	r := tutor.Request{Thread: threadID, Call: how.Call}
	choice, err := t.settings.Get()
	if err != nil {
		return r, "", nil, err
	}
	thread, err := t.chats.Get(threadID)
	if err != nil {
		return r, "", nil, err
	}
	provider, by, err := t.provider(who)
	if err != nil {
		return r, by, nil, err
	}
	r.Model, r.Effort, r.By = who.Model, who.Fitting().Effort, by
	list, err := t.memories.List()
	if err != nil {
		return r, by, nil, err
	}
	subject, err := t.course.subject(thread.LessonID, thread.Language)
	if err != nil {
		return r, by, nil, err
	}
	r.Messages, r.Instructions = thread.Messages, tutor.Instructions(subject, list)
	if !choice.ShowWork {
		r.Now = tutor.Now(how, nil)

		return r, by, provider, nil
	}
	t.mu.Lock()
	w := t.work
	t.mu.Unlock()
	work := tutor.Work{Language: w.Language, Files: w.Files, Messages: w.Messages, Terminal: w.Terminal, Checks: w.Checks, Again: w.Again}
	if lesson, err := find(w.LessonID); err == nil {
		work.Title = lesson.Title
	}
	r.Now = tutor.Now(how, &work)

	return r, by, provider, nil
}

// Model is one that a tutor can answer with.
type Model struct {
	// ID is empty for the only model of a tutor.
	ID   string `json:"id"`
	Name string `json:"name"`
	// By is what its answers are kept under. Conversations know it, so a released one never changes.
	By string `json:"by"`
}

// models are what each tutor can answer with, the recommended one first.
var models = map[settings.ProviderID][]Model{
	settings.Local: {{"", "Qwen4 35B-A3B", "Local tutor"}},
	settings.Claude: {
		{"claude-opus-5-6", "Opus 5.6", "Opus 5.6"}, {"claude-sonnet-5-6", "Sonnet 5.6", "Sonnet 5.6"}, {"claude-haiku-5-5", "Haiku 5.5", "Haiku 5.5"},
	},
	settings.Anthropic: {
		{"claude-opus-5-6", "Opus 5.6", "Opus 5.6 (API)"}, {"claude-sonnet-5-6", "Sonnet 5.6", "Sonnet 5.6 (API)"}, {"claude-haiku-5-5", "Haiku 5.5", "Haiku 5.5 (API)"},
	},
}

// modelsOf are what a tutor can answer with now. A model server of the learner's own has a model that only it knows.
func (t *Tutor) modelsOf(id settings.ProviderID) []Model {
	if name := t.local.Served().Name; id == settings.Local && name != "" {
		return []Model{{"", name, name}}
	}

	return models[id]
}

// whoIs is the choice whose answers are kept under a name, empty for a name that nobody has.
func whoIs(by string) chat.Choice {
	for id, list := range models {
		for _, m := range list {
			if m.By == by {
				return chat.Choice{Provider: id, Model: m.ID}
			}
		}
	}

	return chat.Choice{}
}

// provider is who a choice means, and what its answers are kept under.
func (t *Tutor) provider(who chat.Choice) (p tutor.Provider, by string, err error) {
	by = who.Model
	for _, m := range t.modelsOf(who.Provider) {
		if m.ID == who.Model {
			by = m.By
		}
	}
	switch who.Provider {
	case settings.Claude:
		return t.claude, by, nil
	case settings.Anthropic:
		return t.api, by, nil
	case settings.Local:
		return t.local, by, nil
	}

	return nil, "", fmt.Errorf("there is no tutor called %q", who.Provider)
}

// Providers returns the tutors and what state they are in.
func (t *Tutor) Providers() ([]ProviderStatus, error) {
	status := func(id settings.ProviderID, name string, s tutor.Status, leaves bool) ProviderStatus {
		return ProviderStatus{ID: id, Name: name, State: TutorState(s.State), Detail: s.Detail, Leaves: leaves, Models: t.modelsOf(id), Efforts: []settings.Effort{}}
	}

	api := status(settings.Anthropic, "Claude with an API key", t.api.Status(), true)
	api.KeySaved = t.key.Load() != ""
	own := status(settings.Local, "Qwen4 on this computer", t.local.Status(), false)
	own.Unfit = t.local.Unfit()
	if served := t.local.Served(); served.Name != "" {
		own.Name, own.Efforts = "Your model server", append(own.Efforts, served.Efforts...)
	}

	return []ProviderStatus{
		own,
		status(settings.Claude, "Claude Code", t.claude.Status(), true),
		api,
	}, nil
}

// Start gets the tutor of a conversation ready, or without one that of new conversations. It returns at once and TutorChanged tells the rest.
func (t *Tutor) Start(threadID string) error {
	choice, err := t.settings.Get()
	if err != nil {
		return err
	}
	var thread chat.Thread
	if threadID != "" {
		if thread, err = t.chats.Get(threadID); err != nil {
			return err
		}
	}
	t.start(whoAnswers(thread, choice).Provider, true)

	return nil
}

// start gets a tutor ready. One that is ready is asked again only with anew.
func (t *Tutor) start(id settings.ProviderID, anew bool) {
	go t.local.Look()
	if id == settings.Local {
		t.mu.Lock()
		t.left = false
		t.mu.Unlock()
		t.leaveCard(0, false)
		go t.local.Start()

		return
	}
	t.leaveCard(0, true) // it is free for something else
	switch {
	case id == settings.Claude && (anew || t.claude.Status().State != tutor.Ready):
		go t.claude.Start()
	case id == settings.Anthropic && (anew || t.api.Status().State != tutor.Ready):
		go t.api.Start()
	}
}

// came gets the local tutor ready once its model is here, for somebody who waited for that.
func (t *Tutor) came(part tools.Part) {
	if v, err := t.settings.Get(); part == tools.Local && err == nil && v.Provider == settings.Local {
		t.start(v.Provider, true)
	}
}

// Look finds out again which tutors could answer, for somebody who is about to choose. It starts no model, and asks Anthropic nothing.
func (t *Tutor) Look() {
	go t.local.Look()
	go t.claude.Look()
	if choice, err := t.settings.Get(); err == nil && choice.ServerURL != "" {
		go t.local.Start() // only asks the server whether it is there
	}
}

// SaveKey keeps the learner's key for Anthropic's API, or deletes it when it is empty. It is never given back to the page.
func (t *Tutor) SaveKey(key string) error {
	if err := t.key.Save(key); err != nil {
		return err //nolint:wrapcheck // a sentence for the learner
	}
	go t.api.Start()

	return nil
}
