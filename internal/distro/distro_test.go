//go:build linux

package distro

import (
	"context"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/otal-labs/low-level-learning/curriculum"
	"github.com/otal-labs/low-level-learning/internal/toolchain"
)

// machine talks to a helper in this process, as the app does to the one in its Linux system.
func machine(t *testing.T) *Machine {
	t.Helper()
	folder := t.TempDir()
	m := &Machine{Missing: func() string { return "" }, Start: func(context.Context) (io.Reader, io.WriteCloser, error) {
		theirs, ours := io.Pipe()
		said, say := io.Pipe()
		go func() {
			Serve(theirs, say, folder, folder+"/live.log")
			_ = say.Close()
		}()

		return said, ours, nil
	}}
	t.Cleanup(m.Close)

	return m
}

func TestAProgramRunsElsewhere(t *testing.T) {
	m := machine(t)
	build := func(code string) *toolchain.Built {
		t.Helper()
		b, err := m.Build(t.Context(), toolchain.Program{Language: curriculum.C, Files: map[string]string{"main.c": code}})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(b.Close)

		return b
	}
	if b := build("int main(void) { return 0 }\n"); b.OK || len(b.Diagnostics) == 0 || b.Diagnostics[0].Line != 1 || b.Plain == "" {
		t.Errorf("a mistake is %+v", b)
	}
	sum := build("#include <stdio.h>\nint main(void) { int a, b; if (scanf(\"%d%d\", &a, &b) != 2) return 3; printf(\"%d\\n\", a + b); }\n")
	results, err := sum.Check(t.Context(), []curriculum.Check{{Stdin: "1 2\n", Stdout: "3\n"}, {Stdin: "1 2\n", Stdout: "4\n"}})
	if err != nil || len(results) != 2 || !results[0].Passed || results[1].Passed || results[1].Plain == "" {
		t.Errorf("checked: %+v, %v", results, err)
	}

	typed := make(chan toolchain.Input, 1)
	var printed strings.Builder
	waited := 0
	end, err := sum.RunInTerminal(t.Context(), func() (toolchain.Input, error) {
		in, ok := <-typed
		if !ok {
			return in, io.EOF
		}

		return in, nil
	}, func(data []byte) error { printed.Write(data); return nil }, func() { waited++; typed <- toolchain.Input{Data: "20 22\r"} }, func(bool) {})
	close(typed)
	if err != nil || end.ExitCode != 0 || waited != 1 || !strings.Contains(printed.String(), "42") {
		t.Errorf("ended %+v, %v, seen waiting %d times, printed %q", end, err, waited, printed.String())
	}

	// Stop, while it runs. The next program is not held up by it.
	loop := build("#include <stdio.h>\nint main(void) { puts(\"up\"); fflush(stdout); for (volatile int i = 0;; i = 1) {} }\n")
	ctx, cancel := context.WithCancel(t.Context())
	begun := time.Now()
	if _, err := loop.RunInTerminal(ctx, func() (toolchain.Input, error) { <-ctx.Done(); return toolchain.Input{}, io.EOF }, func([]byte) error { cancel(); return nil }, func() {}, func(bool) {}); err != context.Canceled || time.Since(begun) > 3*time.Second { //nolint:errorlint // it is returned as it is
		t.Errorf("stopped with %v after %s", err, time.Since(begun))
	}
	if out, err := build("int main(void) { return 5; }\n").Run(t.Context(), ""); err != nil || out.ExitCode != 5 {
		t.Errorf("the next one: %+v, %v", out, err)
	}
}

// WSL says itself why nothing starts, in the place where the helper would speak.
func TestWhatWSLSaysIsPassedOn(t *testing.T) {
	m := &Machine{Missing: func() string { return "" }, Start: func(context.Context) (io.Reader, io.WriteCloser, error) {
		unread, in := io.Pipe()
		go func() { _, _ = io.Copy(io.Discard, unread) }()

		return strings.NewReader("WSL2 is unable to start.\r\nError code: Wsl/Service/CreateInstance/CreateVm/HCS/HCS_E_HYPERV_NOT_INSTALLED\r\n"), in, nil
	}}
	if err := m.Connect(t.Context()); err == nil || err.Error() != noVirtual {
		t.Errorf("it says %v", err)
	}
}

// The helper can end, when the learner restarts WSL for example. The app goes on with a new one.
func TestANewHelperTakesOver(t *testing.T) {
	m := machine(t)
	program := toolchain.Program{Language: curriculum.C, Files: map[string]string{"main.c": "int main(void) { return 0; }\n"}}
	if _, err := m.Build(t.Context(), program); err != nil {
		t.Fatal(err)
	}
	gone := m.line.gone
	_ = m.line.out.Close()
	<-gone
	if b, err := m.Build(t.Context(), program); err != nil || !b.OK {
		t.Errorf("after the end: %+v, %v", b, err)
	}
}
