#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/wait.h>
#include <unistd.h>

#define MAX_WORDS 20

// Runs a command and waits for it. Returns the status that waitpid gave.
static int run(char *words[]) {
    // TODO: fork, execvp in the child, waitpid in the parent
    (void)words;
    return 0;
}

int main(void) {
    char line[202];
    int jobs = 0;
    int ok = 0;
    while (fgets(line, sizeof line, stdin) != NULL) {
        // TODO: cut the line into words, run them, and print how it ended
        jobs++;
    }
    printf("%d of %d jobs ok\n", ok, jobs);
    return 0;
}
