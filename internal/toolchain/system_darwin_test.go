package toolchain

import (
	"strconv"
	"strings"
	"testing"

	"github.com/otal-labs/low-level-learning/curriculum"
)

func TestAProgramCannotFillTheMacWithProcesses(t *testing.T) {
	// Without a sanitizer, which makes each fork many times slower.
	b, err := Build(t.Context(), Program{Language: curriculum.C, Build: "make", Files: map[string]string{
		"Makefile": "app: main.c\n\t$(CC) main.c -o app\n",
		"main.c": `#include <stdio.h>
#include <sys/wait.h>
#include <unistd.h>
int main(void) {
    int made = 0;
    for (int i = 0; i < 600; i++) {
        pid_t child = fork();
        if (child == 0) { sleep(2); _exit(0); }
        if (child > 0) made++;
    }
    while (wait(NULL) > 0) {}
    printf("%d\n", made);
    return 0;
}
`,
	}})
	if err != nil || !b.OK {
		t.Fatal(err, b)
	}
	defer b.Close()
	out, err := b.Run(t.Context(), "")
	made, _ := strconv.Atoi(strings.TrimSpace(out.Stdout))
	t.Logf("made %d, stopped: %q", made, out.stopped)
	if left := inFolder(b.dir); len(left) > 0 {
		t.Errorf("%d run on", len(left))
	}
	if err != nil || out.stopped == "" && (made < 50 || made > maxProcesses+50) {
		t.Errorf("made %d, %v %s", made, err, out.Stderr)
	}
}
