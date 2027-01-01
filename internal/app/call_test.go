package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/otal-labs/low-level-learning/internal/chat"
	"github.com/otal-labs/low-level-learning/internal/settings"
)

// TestLiveCall holds a real call, with LIVE_MIC the ID of a microphone, LIVE_SPEAKER that of a speaker, and LIVE_SAY WAV files
// that a player puts into the microphone one after the other.
func TestLiveCall(t *testing.T) {
	if os.Getenv("LIVE_MIC") == "" {
		t.Skip("set LIVE_MIC")
	}
	a, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.Close)
	choice := settings.Defaults()
	choice.Provider, choice.Microphone, choice.Speaker = settings.Claude, os.Getenv("LIVE_MIC"), os.Getenv("LIVE_SPEAKER")
	choice.Headphones = os.Getenv("LIVE_ROOM") == ""
	if err := a.Settings.Save(choice); err != nil {
		t.Fatal(err)
	}
	thread, err := a.Tutor.NewThread("first-program", "c")
	if err != nil {
		t.Fatal(err)
	}
	list, err := a.Voice.Devices()
	t.Logf("%+v %v", list, err)
	begun := time.Now()
	if err := a.Voice.Start(thread.ID, whoAnswers(chat.Thread{}, choice)); err != nil {
		t.Fatal(err)
	}
	last := ""
	watch := func(until func(Call) bool) {
		for end := time.Now().Add(25 * time.Second); time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
			now := a.Voice.Now()
			if s := string(now.State) + " hears=" + now.Hearing + " says=" + now.Saying + " " + now.Error; s != last {
				last = s
				t.Logf("%5.1fs %s writes %d blocks", time.Since(begun).Seconds(), s, len(now.Writing))
			}
			if until(now) {
				return
			}
			if now.State == CallFailed || now.State == CallOff {
				t.FailNow()
			}
		}
		t.Error("that took too long")
	}
	watch(func(c Call) bool { return c.State != CallStarting && c.State != CallFailed })
	for _, wav := range strings.Fields(os.Getenv("LIVE_SAY")) {
		t.Logf("%5.1fs plays %s", time.Since(begun).Seconds(), filepath.Base(wav))
		if out, err := exec.Command("/usr/bin/paplay", "--device=vmic_in", wav).CombinedOutput(); err != nil {
			t.Fatal(string(out), err)
		}
		if strings.Contains(wav, "+") { // talked over by the next one
			watch(func(c Call) bool { return c.State == CallSpeaking })
			time.Sleep(time.Second)

			continue
		}
		watch(func(c Call) bool { return c.State != CallListening })
		watch(func(c Call) bool { return c.State == CallListening })
	}
	if os.Getenv("LIVE_TYPE") != "" {
		if err := a.Tutor.send(t.Context(), thread.ID, "and in chat: what does \\n do?", whoAnswers(chat.Thread{}, choice), func(e AnswerEvent) error {
			t.Logf("%5.1fs typed: %s from %d, %d blocks, %q", time.Since(begun).Seconds(), e.Kind, e.From, len(e.Blocks), e.Message.Text)

			return nil
		}); err != nil {
			t.Error(err)
		}
	}
	a.Voice.End()
	v, _ := a.Tutor.Thread(thread.ID)
	for _, m := range v.Messages {
		t.Logf("%s (spoken %v) [%s]: %s", m.Role, m.Spoken, m.Error, m.Text)
	}
}
