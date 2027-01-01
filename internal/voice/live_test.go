package voice

import (
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/otal-labs/low-level-learning/internal/tools"
)

// speech loads the real recognizer and voice, and skips where their files are not.
func speech(t *testing.T) (*Recognizer, *Speaker) {
	t.Helper()
	home, _ := os.UserHomeDir()
	share := filepath.Join(home, ".local/share")
	s := &tools.Store{Folders: func() []string {
		return []string{filepath.Join(share, "low-level-voice")}
	}, Proven: filepath.Join(t.TempDir(), "p.json")}
	if !s.Here(tools.Voice) {
		t.Skip("the speech files are not on this computer")
	}
	p, err := s.Paths(t.Context(), tools.Voice)
	if err != nil {
		t.Fatal(err)
	}
	r, err := NewRecognizer(p["freya-stt"], p["freya-en"], p["freya-en-tokenizer"], p["freya-en-language"])
	if err != nil {
		t.Fatal(err)
	}
	begun := time.Now()
	v, err := NewSpeaker(t.Context(), SpeakerFiles{Server: p["audio-cpp"], Model: p["kokoro"], ESpeak: p["espeak-ng"], Dir: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("the voice was ready after %s", time.Since(begun))

	return r, v
}

// to16k is good enough for a test: it takes two of three samples, smoothed.
func to16k(in []float32) []float32 {
	out := make([]float32, 0, len(in)*2/3)
	for i := 0; i+3 < len(in); i += 3 {
		out = append(out, (in[i]*2+in[i+1])/3, (in[i+1]+in[i+2]*2)/3)
	}

	return out
}

func TestTheEarFindsTheSentences(t *testing.T) {
	r, v := speech(t)
	quiet := func(seconds float64) []float32 { // a room is never silent
		out := make([]float32, int(seconds*hearRate))
		for i := range out {
			out[i] = float32(rand.NormFloat64() * 0.001)
		}

		return out
	}
	sound := quiet(1)
	want := []string{"what is a pointer", "why does my loop skip the first number"}
	for _, text := range want {
		said, err := v.Say(t.Context(), text+"?")
		if err != nil {
			t.Fatal(err)
		}
		sound = append(append(sound, to16k(said)...), quiet(1.5)...)
	}
	e := NewEar(r.Hear)
	var got, partial []string
	done := make(chan struct{})
	go func() {
		defer close(done)
		e.Run(func() {}, func(text string) { partial = append(partial, text) }, func(text string) { got = append(got, text) })
	}()
	for chunk := range slices.Chunk(sound, hearRate/50) {
		e.chunks <- chunk
	}
	e.Close()
	<-done
	if !slices.Equal(got, want) || len(partial) == 0 {
		t.Errorf("heard %q after %q", got, partial)
	}
}
