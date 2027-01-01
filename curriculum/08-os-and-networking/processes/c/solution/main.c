#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/wait.h>
#include <unistd.h>

#define MAX_WORDS 20
#define NOT_FOUND 127

// Runs a command and waits for it. Returns the status that waitpid gave.
static int run(char *words[]) {
    fflush(stdout);
    pid_t child = fork();
    if (child == -1) {
        perror("fork");
        exit(1);
    }
    if (child == 0) {
        execvp(words[0], words);
        _exit(NOT_FOUND);
    }
    int status = 0;
    if (waitpid(child, &status, 0) == -1) {
        perror("waitpid");
        exit(1);
    }
    return status;
}

static void cut(char *line, char *words[]) {
    int count = 0;
    for (char *word = strtok(line, " \n"); word != NULL && count < MAX_WORDS; word = strtok(NULL, " \n")) {
        words[count] = word;
        count++;
    }
    words[count] = NULL;
}

int main(void) {
    char line[202];
    int jobs = 0;
    int ok = 0;
    while (fgets(line, sizeof line, stdin) != NULL) {
        char *words[MAX_WORDS + 1];
        cut(line, words);
        int status = run(words);
        jobs++;
        if (WIFSIGNALED(status)) {
            printf("[%d] killed by signal %d\n", jobs, WTERMSIG(status));
        } else if (WEXITSTATUS(status) == NOT_FOUND) {
            printf("[%d] not found\n", jobs);
        } else if (WEXITSTATUS(status) != 0) {
            printf("[%d] failed with %d\n", jobs, WEXITSTATUS(status));
        } else {
            printf("[%d] ok\n", jobs);
            ok++;
        }
    }
    printf("%d of %d jobs ok\n", ok, jobs);
    return 0;
}
