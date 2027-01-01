#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/wait.h>
#include <unistd.h>

#define MAX_WORDS 30

// Carries out one line. status is that of the last command, and is changed.
static void carry_out(char *line, int *status) {
    // TODO: cut the line into words, and find out what to do
    (void)line;
    (void)status;
}

int main(void) {
    int typing = isatty(STDIN_FILENO);
    int status = 0;
    char line[202];
    for (;;) {
        if (typing) {
            printf("> ");
            fflush(stdout);
        }
        if (fgets(line, sizeof line, stdin) == NULL) {
            break;
        }
        carry_out(line, &status);
    }
    return 0;
}
