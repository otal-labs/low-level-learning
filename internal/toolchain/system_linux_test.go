package toolchain

import (
	"strconv"
	"strings"
	"testing"

	"github.com/otal-labs/low-level-learning/curriculum"
)

// What else runs on the computer must not count: a sanitizer that gets no thread any more blames a right program.
func TestAProgramCannotFillTheComputerWithProcesses(t *testing.T) {
	t.Parallel()
	if !scopes() {
		// Reaching this limit would hit the other tests, since it counts everything of the user. bash and dash set it in different ways.
		out, err := build(t, curriculum.C, `#include <stdio.h>
#include <sys/resource.h>
int main(void) {
    struct rlimit most;
    getrlimit(RLIMIT_NPROC, &most);
    printf("%ld\n", (long)most.rlim_cur);
}`).Run(t.Context(), "")
		if most, _ := strconv.Atoi(strings.TrimSpace(out.Stdout)); err != nil || most < moreProcesses || most > 20*moreProcesses {
			t.Errorf("the limit is %q, %v", out.Stdout, err)
		}

		return
	}
	out, err := build(t, curriculum.C, `#include <stdio.h>
#include <sys/wait.h>
#include <unistd.h>
int main(void) {
    int made = 0;
    for (int i = 0; i < 600; i++) {
        pid_t child = fork();
        if (child == 0) { sleep(1); _exit(0); }
        if (child > 0) made++;
    }
    while (wait(NULL) > 0) {}
    printf("%d\n", made);
    return 0;
}`).Run(t.Context(), "")
	if made, _ := strconv.Atoi(strings.TrimSpace(out.Stdout)); err != nil || out.ExitCode != 0 || made < maxProcesses/2 || made > maxProcesses {
		t.Errorf("made %d, %v %s", made, err, out.Stderr)
	}
}
