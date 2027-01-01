//go:build !windows

package live

import (
	"context"
	"os"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/otal-labs/low-level-learning/curriculum"
)

// The app waits for clangd when it quits.
func TestOneThatHangsIsReplaced(t *testing.T) {
	h := help(t)
	ask := func() error {
		ctx, cancel := context.WithTimeout(t.Context(), 300*time.Millisecond)
		defer cancel()
		_, err := h.Mistakes(ctx, one(curriculum.C, strings.Repeat("// long\n", 20_000)))

		return err
	}
	if _, err := h.Mistakes(t.Context(), one(curriculum.C, "int a;\n")); err != nil {
		t.Fatal(err)
	}
	if err := syscall.Kill(h.now.pid, syscall.SIGSTOP); err != nil {
		t.Fatal(err)
	}
	if err := ask(); err == nil { // more than a pipe holds
		t.Fatal("it answered")
	}
	if _, err := h.Mistakes(t.Context(), one(curriculum.C, "int a;\n")); err != nil {
		t.Errorf("the next question: %v", err)
	}
	if err := syscall.Kill(h.now.pid, syscall.SIGSTOP); err != nil {
		t.Fatal(err)
	}
	h.now.heard.Store(0) // silent for long
	ctx, cancel := context.WithTimeout(t.Context(), 300*time.Millisecond)
	defer cancel()
	if _, err := h.Mistakes(ctx, one(curriculum.C, "int a;\n")); err == nil {
		t.Fatal("it answered")
	}
	if _, err := h.Mistakes(t.Context(), one(curriculum.C, "int a;\n")); err != nil {
		t.Errorf("after one that read and said nothing: %v", err)
	}
}

func TestACrashIsNotSeen(t *testing.T) {
	h := help(t)
	wrong := "int main(void) { return x; }\n"
	if _, err := h.Mistakes(t.Context(), one(curriculum.C, wrong)); err != nil {
		t.Fatal(err)
	}
	dir := string(h.now.dir)
	if err := syscall.Kill(h.now.pid, syscall.SIGKILL); err != nil {
		t.Fatal(err)
	}
	<-h.now.done
	begun := time.Now()
	found, err := h.Mistakes(t.Context(), one(curriculum.C, wrong))
	if err != nil || len(found) != 1 || time.Since(begun) > patience {
		t.Errorf("after a crash: %+v %v", found, err)
	}
	if _, err := os.Stat(dir); err == nil {
		t.Error("the folder of the one that crashed stayed")
	}
}
