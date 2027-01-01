// Package voice holds a spoken conversation: it hears sentences, has them answered, and speaks the answer. It knows the
// tutor and the chat only as functions.
package voice

import (
	"encoding/json"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"golang.org/x/sys/cpu"
)

// hearRate is the sample rate Freya hears at.
const hearRate = 16000

// Recognizer is Freya STT Nano, a recognizer of 8 MB for the processor, in its own library inside this process. It writes down
// whole clips, in lowercase and without punctuation, and hears words in any noise.
type Recognizer struct {
	mu     sync.Mutex
	lib    *library
	handle uintptr
}

type library struct {
	load       func(model, tokenizer, options string) uintptr
	transcribe func(handle uintptr, samples *float32, n uintptr, rate uint32) *byte
	freeString func(*byte)
	lastError  func() string
}

// NewRecognizer loads the model from its files' absolute paths. It stays loaded for the life of the process.
func NewRecognizer(lib, model, tokenizer, language string) (*Recognizer, error) {
	if !cpu.X86.HasAVX2 || !cpu.X86.HasFMA {
		lib = strings.Replace(lib, "_v3.", "_v2.", 1) // the build for older processors is beside it
	}
	h, err := openLibrary(lib)
	if err != nil {
		return nil, fmt.Errorf("load the speech recognizer: %w", err)
	}
	l := &library{}
	purego.RegisterLibFunc(&l.load, h, "lct_load_json")
	purego.RegisterLibFunc(&l.transcribe, h, "lct_transcribe_pcm")
	purego.RegisterLibFunc(&l.freeString, h, "lct_free_string")
	purego.RegisterLibFunc(&l.lastError, h, "lct_last_error")
	options, err := json.Marshal(map[string]any{"preset": "en", "lm": language, "threads": min(3, runtime.NumCPU())}) // one for each pass of its decoder
	if err != nil {
		return nil, fmt.Errorf("load the speech recognizer: %w", err)
	}
	runtime.LockOSThread() // the library keeps its error for each thread
	defer runtime.UnlockOSThread()
	handle := l.load(model, tokenizer, string(options))
	if handle == 0 {
		return nil, fmt.Errorf("load the speech recognizer: %s", l.lastError())
	}

	return &Recognizer{lib: l, handle: handle}, nil
}

// Hear writes down a clip of sound at 16 kHz.
func (r *Recognizer) Hear(samples []float32) (string, error) {
	if len(samples) == 0 {
		return "", nil
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	out := r.lib.transcribe(r.handle, unsafe.SliceData(samples), uintptr(len(samples)), hearRate)
	runtime.KeepAlive(samples)
	if out == nil {
		return "", errors.New("write down what was said: " + r.lib.lastError())
	}
	defer r.lib.freeString(out)
	n := 0
	for *(*byte)(unsafe.Add(unsafe.Pointer(out), n)) != 0 {
		n++
	}

	return strings.TrimSpace(strings.Clone(unsafe.String(out, n))), nil
}
