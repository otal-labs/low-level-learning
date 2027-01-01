package curriculum_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/otal-labs/low-level-learning/internal/distro"
	"github.com/otal-labs/low-level-learning/internal/toolchain"
)

// On Windows the programs run where the app runs them, in the Linux system that it has set up.
func TestMain(m *testing.M) {
	logs, err := os.MkdirTemp("", "lessons")
	if err != nil {
		panic(err)
	}
	const name = "LowLevelLearning"
	setup := distro.New(name, filepath.Join(os.Getenv("LOCALAPPDATA"), name, "linux"), logs, func() {})
	if state := setup.Status().State; state != distro.Ready {
		fmt.Println("the app has to set up its Linux system first, and it is", state)
		os.Exit(1)
	}
	toolchain.Elsewhere = setup.Machine.Build
	code := m.Run()
	setup.Close()
	_ = os.RemoveAll(logs)
	os.Exit(code)
}
