//go:build !windows

package proc

import (
	"bufio"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// The model server holds gigabytes, and an app that was killed cannot end it any more.
func TestAProgramEndsWithAnAppThatWasKilled(t *testing.T) {
	const name = "APP_TO_KILL"
	if os.Getenv(name) != "" {
		cmd := Command(t.Context(), nil, "/bin/sleep", "60")
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		_, _ = os.Stdout.WriteString("runs " + strconv.Itoa(cmd.Process.Pid) + "\n")
		_ = cmd.Wait()

		return
	}
	app := exec.Command(os.Args[0], "-test.run=^TestAProgramEndsWithAnAppThatWasKilled$")
	app.Env = append(os.Environ(), name+"=1")
	out, err := app.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := app.Start(); err != nil {
		t.Fatal(err)
	}
	line, _ := bufio.NewReader(out).ReadString('\n')
	pid, err := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(line, "runs ")))
	if err != nil {
		t.Fatalf("it said %q", line)
	}
	time.Sleep(200 * time.Millisecond) // the shell beside it has begun to look
	if syscall.Kill(pid, 0) != nil {
		t.Fatal("it does not run")
	}
	_ = app.Process.Kill()
	_ = app.Wait()
	for range 60 {
		if syscall.Kill(pid, 0) != nil {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	_ = syscall.Kill(pid, syscall.SIGKILL)
	t.Error("it runs on")
}
