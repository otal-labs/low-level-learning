package voice

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"github.com/egoist/mygo/audio"

	"github.com/otal-labs/low-level-learning/internal/proc"
)

// Rate is the sample rate Kokoro speaks at.
const Rate = 24000

// Speaker is Kokoro 82M in audio.cpp's server, on the processor's own graphics or on the processor.
type Speaker struct{ server *proc.Server }

// SpeakerFiles are the absolute paths of what it needs. Dir is where its configuration and log are written.
type SpeakerFiles struct{ Server, Model, ESpeak, Dir string }

// NewSpeaker starts the server and has it say a word, which loads the model. It ends with ctx. Graphics that do not work after all
// leave it to the processor.
func NewSpeaker(ctx context.Context, f SpeakerFiles) (*Speaker, error) {
	if device := graphics(ctx, f.Server); device != "" {
		s, err := newSpeaker(ctx, f, "vulkan", "--device-name", device)
		if err == nil || ctx.Err() != nil {
			return s, err
		}
		log.Printf("the voice goes to the processor: %v", err)
	}

	return newSpeaker(ctx, f, "cpu")
}

// graphics is the name of the graphics in the processor, empty without. They speak three times as fast. A card of its own is left to the
// local tutor, which needs nearly all of its memory.
func graphics(ctx context.Context, server string) string {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, server, "--list-devices", "--json", "--backend", "vulkan").Output()
	var list struct {
		Devices []struct{ Backend, Name, Type string }
	}
	if err != nil || json.Unmarshal(out, &list) != nil {
		return ""
	}
	for _, d := range list.Devices {
		if d.Backend == "vulkan" && d.Type == "igpu" {
			return d.Name
		}
	}

	return ""
}

func newSpeaker(ctx context.Context, f SpeakerFiles, backend string, more ...string) (*Speaker, error) {
	out, err := os.Create(filepath.Join(f.Dir, "speech.log"))
	if err != nil {
		return nil, fmt.Errorf("start the voice: %w", err)
	}
	defer out.Close() // the server has its own copy
	path := filepath.Join(f.Dir, "speech-server.json")
	var written error
	// espeak-ng turns English into sounds, with its data beside the library. The server reads only from here where they are, and would otherwise
	// look for one that the system has.
	env := []string{"AUDIOCPP_ESPEAK_LIBRARY=" + f.ESpeak, "AUDIOCPP_ESPEAK_DATA=" + filepath.Join(filepath.Dir(f.ESpeak), "espeak-ng-data")}
	server, err := proc.Start(ctx, out, env, f.Server, func(port string) []string {
		data, _ := json.Marshal(map[string]any{
			"host": "127.0.0.1", "port": json.Number(port), "backend": backend, "threads": min(4, runtime.NumCPU()), // more make it many times slower while something else is busy
			"models": []any{map[string]any{
				"id": "kokoro", "family": "kokoro_tts", "path": f.Model, "task": "tts", "mode": "offline",
			}},
		})
		written = os.WriteFile(path, data, 0o600)

		return append([]string{"--config", path}, more...)
	})
	if err := errors.Join(written, err); err != nil {
		return nil, fmt.Errorf("start the voice: %w", err)
	}
	s := &Speaker{server: server}
	if _, err := s.Say(ctx, "Hello."); err != nil {
		server.Stop()

		return nil, err
	}

	return s, nil
}

// Done is closed once the server ended.
func (s *Speaker) Done() <-chan struct{} { return s.server.Done() }

// Say gives text as mono sound at Rate.
func (s *Speaker) Say(ctx context.Context, text string) ([]float32, error) {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	body, err := json.Marshal(map[string]any{"model": "kokoro", "input": text, "voice": "bf_emma", "language": "en-gb", "response_format": "wav"})
	if err != nil {
		return nil, fmt.Errorf("speak: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.server.URL+"/v1/audio/speech", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("speak: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("speak: %w", err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return nil, fmt.Errorf("speak: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("speak: %s: %.300s", resp.Status, data)
	}
	d, _, err := audio.NewDecoder(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("speak: %w", err)
	}
	if d.SampleRate() != Rate || d.Channels() != 1 {
		return nil, fmt.Errorf("speak: sound at %d Hz with %d channels, not %d and 1", d.SampleRate(), d.Channels(), Rate)
	}
	var samples []float32
	buf := make([]float32, 8192)
	for {
		n, err := d.Read(buf)
		samples = append(samples, buf[:n]...)
		if errors.Is(err, io.EOF) {
			return samples, nil
		}
		if err != nil {
			return nil, fmt.Errorf("speak: %w", err)
		}
	}
}
