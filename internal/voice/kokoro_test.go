package voice

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestMain is a speech server instead of the tests when a test starts it as one. Its graphics are listed and do not work.
func TestMain(m *testing.M) {
	devices := os.Getenv("FAKE_DEVICES")
	if devices == "" {
		os.Exit(m.Run())
	}
	if slices.Contains(os.Args, "--list-devices") {
		fmt.Println(devices)
		os.Exit(0)
	}
	var c struct {
		Port    int
		Backend string
	}
	data, _ := os.ReadFile(os.Args[2])
	_ = json.Unmarshal(data, &c)
	fmt.Println(c.Backend, os.Args[3:], os.Getenv("AUDIOCPP_ESPEAK_DATA")) // into the log
	if c.Backend != "cpu" {
		os.Exit(1)
	}
	_ = http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", c.Port), http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte("RIFF\x28\x00\x00\x00WAVEfmt \x10\x00\x00\x00\x01\x00\x01\x00"))
		_ = binary.Write(w, binary.LittleEndian, []uint32{Rate, Rate * 2, 16<<16 | 2})
		_, _ = w.Write([]byte("data\x04\x00\x00\x00\x00\x00\x00\x00"))
	}))
}

// The voice uses the graphics in the processor and no card, and speaks without them when they do not work.
func TestTheVoiceFallsBackToTheProcessor(t *testing.T) {
	card := `{"backend":"vulkan","name":"Vulkan0","type":"gpu"}`
	inside := `{"backend":"vulkan","name":"Vulkan1","type":"igpu"}`
	for devices, want := range map[string]string{"": "", card: "", card + "," + inside: "Vulkan1"} {
		t.Setenv("FAKE_DEVICES", `{"devices":[`+devices+`]}`)
		if got := graphics(t.Context(), os.Args[0]); got != want {
			t.Errorf("of %s it takes %q, not %q", devices, got, want)
		}
	}
	t.Setenv("FAKE_DEVICES", `{"devices":[`+inside+`]}`)
	dir := t.TempDir()
	if _, err := NewSpeaker(t.Context(), SpeakerFiles{Server: os.Args[0], ESpeak: "/sounds/lib.so", Dir: dir}); err != nil {
		t.Fatal(err)
	}
	if log, _ := os.ReadFile(filepath.Join(dir, "speech.log")); !strings.HasPrefix(string(log), "cpu") || !strings.Contains(string(log), "/sounds/espeak-ng-data") {
		t.Errorf("the server ran with %q", log)
	}
}
