#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/wait.h>
#include <unistd.h>

#define MAX_WORDS 30

#define NOT_FOUND 127

static int cut(char *line, char *words[]) {
    int count = 0;
    for (char *word = strtok(line, " \n"); word != NULL && count < MAX_WORDS; word = strtok(NULL, " \n")) {
        words[count] = word;
        count++;
    }
    words[count] = NULL;
    return count;
}

// Starts a program with its input and output at the two descriptors. unused is a descriptor that it must not keep, or -1.
static pid_t start(char *words[], int in, int out, int unused) {
    fflush(stdout);
    pid_t child = fork();
    if (child == -1) {
        perror("fork");
        exit(1);
    }
    if (child == 0) {
        if (in != STDIN_FILENO) {
            dup2(in, STDIN_FILENO);
            close(in);
        }
        if (out != STDOUT_FILENO) {
            dup2(out, STDOUT_FILENO);
            close(out);
        }
        if (unused != -1) {
            close(unused);
        }
        execvp(words[0], words);
        perror(words[0]);
        _exit(NOT_FOUND);
    }
    return child;
}

static int wait_for(pid_t child) {
    int status = 0;
    if (waitpid(child, &status, 0) == -1) {
        perror("waitpid");
        exit(1);
    }
    return WIFSIGNALED(status) ? 128 + WTERMSIG(status) : WEXITSTATUS(status);
}

static int run(char *words[]) {
    return wait_for(start(words, STDIN_FILENO, STDOUT_FILENO, -1));
}

static int run_pipeline(char *left[], char *right[]) {
    int ends[2];
    if (pipe(ends) == -1) {
        perror("pipe");
        return 1;
    }
    pid_t writer = start(left, STDIN_FILENO, ends[1], ends[0]);
    pid_t reader = start(right, ends[0], STDOUT_FILENO, ends[1]);
    close(ends[0]);
    close(ends[1]);
    wait_for(writer);
    return wait_for(reader);
}

static int change_folder(const char *folder) {
    if (folder == NULL || chdir(folder) == -1) {
        printf("cd: cannot go to %s\n", folder == NULL ? "nowhere" : folder);
        return 1;
    }
    return 0;
}

// Carries out one line. status is that of the last command, and is changed.
static void carry_out(char *line, int *status) {
    char *words[MAX_WORDS + 1];
    int count = cut(line, words);
    if (count == 0) {
        return;
    }
    if (strcmp(words[0], "exit") == 0) {
        exit(0);
    }
    if (strcmp(words[0], "status") == 0) {
        printf("%d\n", *status);
        return;
    }
    if (strcmp(words[0], "cd") == 0) {
        *status = change_folder(words[1]);
        return;
    }
    for (int i = 1; i < count - 1; i++) {
        if (strcmp(words[i], "|") == 0) {
            words[i] = NULL;
            *status = run_pipeline(words, &words[i + 1]);
            return;
        }
    }
    *status = run(words);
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
