package app

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/otal-labs/low-level-learning/internal/chat"
	"github.com/otal-labs/low-level-learning/internal/memories"
	"github.com/otal-labs/low-level-learning/internal/settings"
	"github.com/otal-labs/low-level-learning/internal/tutor"
)

// TestSending asks a made up model server through the services.
func TestSending(t *testing.T) {
	shows := make(chan struct{}, 9)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			return
		}
		body, _ := io.ReadAll(r.Body)
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"Half of it\"}}]}\n\n")
		w.(http.Flusher).Flush()
		if strings.Contains(string(body), `slow?\n\u003c/question`) {
			<-r.Context().Done()

			return
		}
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\" and the rest.\"}}]}\n\ndata: [DONE]\n\n")
	}))
	t.Cleanup(srv.Close)
	a, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.Close)
	choice := settings.Defaults()
	choice.ServerURL = srv.URL
	if err := a.Settings.Save(choice); err != nil {
		t.Fatal(err)
	}
	thread, err := a.Tutor.NewThread("", "")
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	send := func(text string) {
		if err := a.Tutor.send(t.Context(), thread.ID, text, chat.Choice{Provider: settings.Local}, func(e AnswerEvent) error {
			if e.Kind == AnswerText {
				shows <- struct{}{}
			}

			return nil
		}); err != nil {
			t.Errorf("%s: %v", text, err)
		}
	}
	wg.Go(func() { send("slow?") })
	<-shows
	send("quick?") // while the first is being answered
	wg.Wait()
	if err := a.Tutor.retry(t.Context(), thread.ID, chat.Choice{Provider: settings.Local}, func(AnswerEvent) error { return nil }); err != nil {
		t.Error(err)
	}
	v, err := a.Tutor.Thread(thread.ID)
	got := ""
	for _, m := range v.Messages {
		got += fmt.Sprintf("%s: %s [%s]\n", m.Role, m.Text, m.Error)
	}
	want := "learner: slow? []\ntutor: Half of it [Stopped.]\nlearner: quick? []\ntutor: Half of it and the rest. []\n"
	if err != nil || got != want {
		t.Errorf("the conversation is\n%s%v", got, err)
	}
}

// A conversation goes from the local tutor to one that is not ready, and back.
func TestSwitchingTheTutor(t *testing.T) {
	var got string // what the local one was sent last
	waits, goOn := make(chan struct{}), make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			return
		}
		body, _ := io.ReadAll(r.Body)
		_, got, _ = strings.Cut(string(body), `"role":"user"`) // what comes before is the same for all
		if strings.Contains(got, "slow?") && !strings.Contains(got, "third?") {
			close(waits)
			<-goOn
		}
		fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"local says\"}}]}\n\ndata: [DONE]\n\n")
	}))
	t.Cleanup(srv.Close)
	a := start(t, t.TempDir())
	choice := settings.Defaults()
	choice.ServerURL, choice.ClaudePath = srv.URL, "/nowhere/claude"
	if err := a.Settings.Save(choice); err != nil {
		t.Fatal(err)
	}
	local, sonnet := chat.Choice{Provider: settings.Local}, chat.Choice{Provider: settings.Claude, Model: "claude-sonnet-5-6", Effort: settings.High}
	begin := func() string {
		v, err := a.Tutor.NewThread("", "")
		if err != nil {
			t.Fatal(err)
		}

		return v.ID
	}
	quiet := func(AnswerEvent) error { return nil }
	send := func(id, text string) {
		who, err := a.Tutor.whoIn(id)
		if err != nil {
			t.Fatal(err)
		}
		if err := a.Tutor.send(t.Context(), id, text, who, func(AnswerEvent) error { return nil }); err != nil {
			t.Errorf("%s: %v", text, err)
		}
	}
	choose := func(id string, who chat.Choice) {
		if err := a.Tutor.Choose(id, who); err != nil {
			t.Fatal(err)
		}
	}
	first := begin()
	choose(first, sonnet)
	choose(first, local)
	send(first, "first?")
	var wg sync.WaitGroup
	wg.Go(func() { send(first, "slow?") })
	<-waits
	choose(first, sonnet) // while it answers, which it goes on with
	close(goOn)
	wg.Wait()
	send(first, "second?") // Claude Code is not there

	other := begin() // with the last choice, which the settings show too
	if v, err := a.Settings.Get(); err != nil || v.Provider != settings.Claude || v.ClaudeModel != sonnet.Model || v.ClaudeEffort != sonnet.Effort {
		t.Errorf("the settings have %+v, %v", v, err)
	}
	send(other, "and here?")
	choose(other, chat.Choice{Provider: settings.Claude, Model: "claude-haiku-5-5"})

	choose(first, local)
	send(first, "third?")
	v, err := a.Tutor.Thread(first)
	said := ""
	for _, m := range v.Messages {
		said += fmt.Sprintf("%s %s %q\n", m.Provider, m.Role, m.Text)
	}
	want := "Local tutor learner \"first?\"\nLocal tutor tutor \"local says\"\nLocal tutor learner \"slow?\"\nLocal tutor tutor \"local says\"\n" +
		"Sonnet 5.6 learner \"second?\"\nSonnet 5.6 tutor \"\"\nLocal tutor learner \"third?\"\nLocal tutor tutor \"local says\"\n"
	if err != nil || said != want || v.Choice != local {
		t.Errorf("the conversation with %+v is\n%s%v", v.Choice, said, err)
	}
	for _, text := range []string{"first?", "slow?", "second?", "third?"} {
		if strings.Count(got, text) != 1 {
			t.Errorf("%q is not there once in %s", text, got)
		}
	}
	if v, err := a.Tutor.Thread(other); err != nil || v.Choice.Model != "claude-haiku-5-5" {
		t.Errorf("the other conversation has %+v, %v", v.Choice, err)
	}

	// Somebody who cannot answer takes no answer away.
	if err := a.Tutor.retry(t.Context(), first, sonnet, quiet); err == nil || !strings.Contains(err.Error(), "/nowhere/claude") {
		t.Errorf("the learner reads %v", err)
	}
	// Another one was picked while the question was on its way: it still goes to the one that stood there.
	choose(first, sonnet)
	if err := a.Tutor.send(t.Context(), first, "fourth?", local, quiet); err != nil {
		t.Error(err)
	}
	v, err = a.Tutor.Thread(first)
	if n := len(v.Messages); err != nil || n != 10 || v.Messages[7].Text != "local says" || v.Messages[9].Provider != "Local tutor" || v.Choice != sonnet || !strings.Contains(got, "fourth?") {
		t.Errorf("the conversation with %+v is %+v, %v", v.Choice, v.Messages, err)
	}
}

// "On" means nothing to Claude, and "high" nothing to the local tutor. Each begins new conversations with its own last one.
func TestAnEffortStaysWithItsTutor(t *testing.T) {
	a := start(t, t.TempDir())
	local, claude := chat.Choice{Provider: settings.Local}, chat.Choice{Provider: settings.Claude, Model: "claude-sonnet-5-6"}
	for _, c := range []struct {
		who  chat.Choice
		e    settings.Effort
		want settings.Effort
	}{{local, settings.Off, settings.Off}, {claude, settings.High, settings.High}, {claude, settings.On, settings.Usual}} {
		v, err := a.Tutor.NewThread("", "")
		if err != nil {
			t.Fatal(err)
		}
		c.who.Effort = c.e
		if err := a.Tutor.Choose(v.ID, c.who); (err == nil) != (c.want == c.e) {
			t.Errorf("%+v was chosen with %v", c.who, err)
		}
		if _, err := a.Tutor.question(v.ID, c.who, chat.Message{Role: chat.Learner, Text: "why?"}); err != nil {
			t.Fatal(err)
		}
		if r, _, _, err := a.Tutor.request(v.ID, c.who, tutor.How{}); err != nil || r.Effort != c.want {
			t.Errorf("%+v is asked with %q, %v", c.who, r.Effort, err)
		}
		if err := a.Tutor.chats.Choose(v.ID, c.who); err != nil {
			t.Fatal(err)
		}
		if kept, err := a.Tutor.Thread(v.ID); err != nil || kept.Effort != c.want {
			t.Errorf("%+v is kept with %q, %v", c.who, kept.Effort, err)
		}
	}
	if v, err := a.Settings.Get(); err != nil || v.LocalEffort != settings.Off || v.ClaudeEffort != settings.High {
		t.Errorf("new ones begin with %q and %q, %v", v.LocalEffort, v.ClaudeEffort, err)
	}
}

// An answer that is on its way when the learner quits is kept as far as it came.
func TestQuittingKeepsHalfAnAnswer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"Half of it\"}}]}\n\n")
			w.(http.Flusher).Flush()
			<-r.Context().Done()
		}
	}))
	t.Cleanup(srv.Close)
	dir := t.TempDir()
	a, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	choice := settings.Defaults()
	choice.ServerURL = srv.URL
	if err := a.Settings.Save(choice); err != nil {
		t.Fatal(err)
	}
	thread, _ := a.Tutor.NewThread("", "")
	shown := make(chan struct{}, 9)
	go func() {
		_ = a.Tutor.send(context.Background(), thread.ID, "why?", chat.Choice{Provider: settings.Local}, func(e AnswerEvent) error {
			if e.Kind == AnswerText {
				shown <- struct{}{}
			}

			return nil
		})
	}()
	<-shown
	a.Close()
	if a, err = New(dir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.Close)
	v, err := a.Tutor.Thread(thread.ID)
	if last := v.Messages[len(v.Messages)-1]; err != nil || last.Text != "Half of it" || last.Error != "Stopped." {
		t.Errorf("%+v, %v", last, err)
	}
}

func TestTheMicrophoneIsNotAlwaysHeard(t *testing.T) {
	now := time.Now()
	for _, c := range []struct {
		muted, headphones, speaking, deaf bool
	}{
		{false, true, true, false}, {true, true, false, true}, {false, false, true, true}, {false, false, false, false},
	} {
		var with call
		with.muted.Store(c.muted)
		with.headphones.Store(c.headphones)
		if c.speaking {
			with.audible.Store(now.UnixNano())
		}
		if with.deaf(now) != c.deaf {
			t.Errorf("%+v is wrong", c)
		}
	}
}

func TestWorkThatIsNotShownStaysHere(t *testing.T) {
	a, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.Close)
	thread, _ := a.Tutor.NewThread("", "")
	a.Tutor.ShowWork(Work{Files: map[string]string{"main.c": "int secret;"}, Terminal: "secret", Again: "secret"})
	for _, show := range []bool{true, false} {
		choice := settings.Defaults()
		choice.ShowWork = show
		if err := a.Settings.store.Save(choice); err != nil {
			t.Fatal(err)
		}
		r, _, _, err := a.Tutor.request(thread.ID, chat.Choice{Provider: settings.Local}, tutor.How{})
		if err != nil || (strings.Count(r.Now, "secret") == 3) != show || !show && strings.Contains(r.Now, "secret") {
			t.Errorf("with the setting %v it is told %q, %v", show, r.Now, err)
		}
	}
}

func TestAQuestionCarriesTheMemoriesAndTheCourse(t *testing.T) {
	a, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.Close)
	if _, err := a.Memories.Save(memories.Memory{Title: "Knows how to cook", Category: memories.Tutor, Enabled: true}); err != nil {
		t.Fatal(err)
	}
	thread, err := a.Tutor.NewThread("variables", "c")
	if err != nil {
		t.Fatal(err)
	}
	r, _, _, err := a.Tutor.request(thread.ID, chat.Choice{Provider: settings.Local}, tutor.How{})
	if err != nil || !strings.Contains(r.Instructions, "Knows how to cook") {
		t.Errorf("the memory is missing, %v", err)
	}
	taught, other, _ := strings.Cut(r.Instructions, "# The other lessons")
	if !strings.Contains(taught, "\n- Your first program: ") || strings.Contains(taught, "\n- Threads: ") || !strings.Contains(other, "Threads") {
		t.Error("what was taught and what comes later are mixed up")
	}
}

// The answer that was on its way ends after the call did, and has nothing to say about it any more.
func TestACallThatFailedStaysFailed(t *testing.T) {
	v := &Voice{}
	c := &call{v: v, thread: "a", cancel: func() {}}
	v.call = c
	v.fail(c, errors.New("the microphone stopped"))
	c.change(func(now *Call) { now.State = CallListening })
	if now := v.Now(); now.State != CallFailed || now.Error == "" {
		t.Errorf("the page shows %+v", now)
	}
}

// TestLive asks the real Claude Code through the services, with LIVE=1. It costs a few short answers of the learner's plan.
func TestLive(t *testing.T) {
	if os.Getenv("LIVE") == "" {
		t.Skip("set LIVE=1")
	}
	a, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.Close)
	choice := settings.Defaults()
	choice.Provider = settings.Claude
	if err := a.Settings.Save(choice); err != nil {
		t.Fatal(err)
	}
	thread, err := a.Tutor.NewThread("first-program", "c")
	if err != nil {
		t.Fatal(err)
	}
	a.Tutor.ShowWork(Work{LessonID: "first-program", Language: "c", Files: map[string]string{"main.c": "#include <stdio.h>\n\nint main(void) {\n    printf(\"+--------+\")\n    return 0;\n}\n"}, Messages: "main.c:4:25: error: expected ';' before 'return'"})
	events := 0
	ask := func(ctx context.Context, text string) {
		if err := a.Tutor.send(ctx, thread.ID, text, whoAnswers(chat.Thread{}, choice), func(e AnswerEvent) error {
			events++
			if e.Kind == AnswerDone {
				t.Logf("%s %q: %s", e.Message.Provider, e.Message.Error, e.Message.Text)
			}

			return nil
		}); err != nil {
			t.Log(err)
		}
	}
	ask(t.Context(), "what does this red message want from me")
	// Two at once: the first is stopped and what came of it is kept.
	go ask(t.Context(), "explain in ten long sentences what a compiler is")
	for {
		if v, _ := a.Tutor.Thread(thread.ID); len(v.Messages) >= 3 {
			break
		}
	}
	ask(t.Context(), "never mind. what did i ask first?")
	v, err := a.Tutor.Thread(thread.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range v.Messages {
		t.Logf("%s: %.80s [%s]", m.Role, strings.ReplaceAll(m.Text, "\n", " "), m.Error)
	}
	p, _ := a.Tutor.Providers()
	t.Logf("%d events, %+v", events, p[1])
	if last := v.Messages[len(v.Messages)-1]; last.Role != chat.Tutor || last.Error != "" || !strings.Contains(last.Text, "red message") {
		t.Errorf("the last is %+v", last.Message)
	}
}

// Without this a key from an earlier start could be neither seen nor deleted.
func TestAKeySavedEarlierIsKnownAfterAStart(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "anthropic-key.json"), []byte(`"made-up"`), 0o600); err != nil {
		t.Fatal(err)
	}
	a, err := New(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	list, err := a.Tutor.Providers()
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range list {
		if saved := p.ID == settings.Anthropic; p.KeySaved != saved || saved && strings.Contains(p.Detail, "Save") {
			t.Errorf("%+v", p)
		}
	}
}

// It would hold 28 GB of the graphics card until the app ends, for somebody who mostly asks another one.
func TestTheLocalTutorLeavesWhenNobodyAsksIt(t *testing.T) {
	cardIdle = 50 * time.Millisecond
	t.Cleanup(func() { cardIdle = 10 * time.Minute })
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			time.Sleep(4 * cardIdle) // not while it answers
			fmt.Fprint(w, "data: {\"choices\":[{\"delta\":{\"content\":\"so\"}}]}\n\ndata: [DONE]\n\n")
		}
	}))
	t.Cleanup(srv.Close)
	a := start(t, t.TempDir())
	choice := settings.Defaults()
	choice.ServerURL, choice.Provider = srv.URL, settings.Claude
	if err := a.Settings.store.Save(choice); err != nil {
		t.Fatal(err)
	}
	thread, _ := a.Tutor.NewThread("", "")
	if err := a.Tutor.send(t.Context(), thread.ID, "why?", chat.Choice{Provider: settings.Local}, func(AnswerEvent) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if s := a.Tutor.local.Status(); s.State != tutor.Ready {
		t.Errorf("after the answer it is %+v", s)
	}
	for end := time.Now().Add(10 * time.Second); a.Tutor.local.Status().State != tutor.Off; time.Sleep(5 * time.Millisecond) {
		if time.Now().After(end) {
			t.Fatal("it is still there")
		}
	}
}
