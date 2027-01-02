package toolchain

import (
	"context"
	"errors"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/otal-labs/low-level-learning/curriculum"
)

// session runs a program and types each answer once the program printed what stands before it.
func session(t *testing.T, sanitizer, code string, steps [][2]string) (string, Ended) {
	t.Helper()
	b, err := Build(t.Context(), Program{Language: curriculum.C, Sanitizer: sanitizer, Files: map[string]string{"main.c": code}})
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()
	typed := make(chan Input, len(steps))
	defer close(typed)
	var out strings.Builder
	end, err := b.RunInTerminal(t.Context(), func() (Input, error) {
		in, ok := <-typed
		if !ok {
			return in, io.EOF
		}

		return in, nil
	}, func(data []byte) error {
		out.Write(data)
		for len(steps) > 0 && strings.Contains(shown(out.String()), steps[0][0]) {
			typed <- Input{Data: steps[0][1], Cols: 100, Rows: 30}
			steps = steps[1:]
		}

		return nil
	}, func() {}, func(bool) {})
	if err != nil {
		t.Fatal(err)
	}

	return shown(out.String()), end
}

func TestATerminalIsARealOne(t *testing.T) {
	t.Parallel()
	out, end := session(t, "", `#include <signal.h>
#include <stdio.h>
#include <string.h>
#include <sys/ioctl.h>
#include <unistd.h>
static volatile sig_atomic_t stopped;
static void stop(int s) { (void)s; stopped = 1; }
int main(void) {
    struct sigaction a = {0};
    a.sa_handler = stop;
    sigaction(SIGINT, &a, 0);
    char name[20];
    printf("name? ");
    if (!isatty(0) || !fgets(name, sizeof name, stdin)) return 1;
    struct winsize w;
    ioctl(0, TIOCGWINSZ, &w);
    printf("hello %s%dx%d, press ctrl c", name, w.ws_col, w.ws_row);
    fflush(stdout);
    while (!stopped) usleep(1000);
    puts("caught, press ctrl d");
    clearerr(stdin);
    return fgets(name, sizeof name, stdin) ? 2 : 7;
}`, [][2]string{{"name? ", "Ada\r"}, {"ctrl c", "\x03"}, {"ctrl d", "\x04"}})
	if !strings.Contains(out, "hello Ada\r\n100x30") || end.ExitCode != 7 || end.Stopped != "" {
		t.Errorf("%+v after %q", end, out)
	}
}

// The page says that a program reads, and it must not say so of one that only takes long.
func TestAProgramThatWaitsIsNoticed(t *testing.T) {
	t.Parallel()
	const busy = "#include <stdio.h>\n#include <time.h>\nint main(void) { clock_t end = clock() + CLOCKS_PER_SEC / 2; while (clock() < end) {} "
	for code, reads := range map[string]bool{
		busy + "int n = 0; return scanf(\"%d\", &n) == 1 && n == 7 ? 3 : 1; }": true,
		busy + "return 3; }": false,
	} {
		ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
		defer cancel()
		typed := make(chan Input, 1)
		defer close(typed)
		waits := 0
		end, err := build(t, curriculum.C, code).RunInTerminal(ctx, func() (Input, error) {
			in, ok := <-typed
			if !ok {
				return in, io.EOF
			}

			return in, nil
		}, func([]byte) error { return nil }, func() {
			waits++
			typed <- Input{Data: "7\r"}
		}, func(bool) {})
		if err != nil || end.ExitCode != 3 || (waits == 1) != reads {
			t.Errorf("%+v, %v: %d times seen waiting, and it reads: %v", end, err, waits, reads)
		}
	}
}

func TestTerminalLimits(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct{ sanitizer, code, stopped string }{
		"prints without end":       {"", "#include <stdio.h>\nint main(void) { for (;;) puts(\"again\"); }", "loop"},
		"eats memory":              {"", "#include <stdlib.h>\n#include <string.h>\nint main(void) { for (;;) memset(malloc(1 << 24), 1, 1 << 24); }", "memory"},
		"eats memory with threads": {"thread", "#include <stdlib.h>\n#include <string.h>\nint main(void) { for (int i = 0; i < 200; i++) memset(malloc(1 << 24), 1, 1 << 24); }", "memory"},
		"fills the disk":           {"", "#include <stdio.h>\nint main(void) { static char b[1 << 20]; FILE *f = fopen(\"x\", \"w\"); for (int i = 0; i < 100; i++) fwrite(b, 1, sizeof b, f); }", "file"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if _, end := session(t, c.sanitizer, c.code, nil); !strings.Contains(end.Stopped, c.stopped) {
				t.Errorf("ended with %+v", end)
			}
		})
	}
}

func TestCancelingEndsTheWholeGroup(t *testing.T) {
	t.Parallel()
	b := build(t, curriculum.C, "#include <stdio.h>\n#include <unistd.h>\nint main(void) { fork(); puts(\"up\"); for (;;) sleep(1); }")
	ctx, cancel := context.WithCancel(t.Context())
	begun := time.Now()
	_, err := b.RunInTerminal(ctx, func() (Input, error) { return Input{}, io.EOF }, func([]byte) error { cancel(); return nil }, func() {}, func(bool) {})
	if !errors.Is(err, context.Canceled) || time.Since(begun) > 5*time.Second {
		t.Errorf("%v after %s", err, time.Since(begun))
	}
	if left := inFolder(b.dir); len(left) > 0 {
		t.Errorf("still running: %v", left)
	}
}

func TestMemoryIsLimitedWithoutASanitizer(t *testing.T) {
	t.Parallel()
	b, err := Build(t.Context(), Program{Language: curriculum.C, Build: "make", Files: map[string]string{
		"Makefile": "app: main.c\n\t$(CC) main.c -o app\n",
		"main.c":   "#include <stdlib.h>\n#include <string.h>\nint main(void) { for (;;) { char *p = malloc(1 << 24); if (!p) return 3; memset(p, 1, 1 << 24); } }\n",
	}})
	if err != nil || !b.OK {
		t.Fatal(err, b)
	}
	defer b.Close()
	if out, err := b.Run(t.Context(), ""); err != nil || out.ExitCode != 3 && out.stopped == "" {
		t.Errorf("%+v, %v", out, err)
	}
}

func TestAProgramThatDoesNothingIsToldFromABusyOne(t *testing.T) {
	t.Parallel()
	for code, want := range map[string]bool{
		"#include <unistd.h>\nint main(void) { for (;;) pause(); }\n": true,
		"int main(void) { for (volatile int i = 0;; i = 1) { } }\n":   false,
	} {
		ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
		said := make(chan bool, 1)
		_, _ = build(t, curriculum.C, code).RunInTerminal(ctx, func() (Input, error) { return Input{}, io.EOF }, func([]byte) error { return nil }, func() {}, func(idle bool) {
			if idle == want { // the first second of a program is also its start
				select {
				case said <- idle:
				default:
				}
				cancel()
			}
		})
		cancel()
		select {
		case <-said:
		default:
			t.Errorf("nothing said that this is idle: %v\n%s", want, code)
		}
	}
}
