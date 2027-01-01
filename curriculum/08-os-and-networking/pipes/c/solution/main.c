#include <stdbool.h>
#include <stdio.h>
#include <sys/wait.h>
#include <unistd.h>

#define NOT_FOUND 127

static void number_lines(int fd) {
    char buffer[4096];
    ssize_t count = 0;
    int number = 0;
    bool in_line = false;
    while ((count = read(fd, buffer, sizeof buffer)) > 0) {
        for (ssize_t i = 0; i < count; i++) {
            if (!in_line) {
                number++;
                printf("%d: ", number);
            }
            putchar(buffer[i]);
            in_line = buffer[i] != '\n';
        }
    }
    if (in_line) {
        printf("\n");
    }
}

int main(int argc, char *argv[]) {
    if (argc < 2) {
        printf("usage: app COMMAND [ARGUMENT...]\n");
        return 0;
    }
    int ends[2];
    if (pipe(ends) == -1) {
        perror("pipe");
        return 1;
    }
    pid_t child = fork();
    if (child == -1) {
        perror("fork");
        return 1;
    }
    if (child == 0) {
        close(ends[0]);
        dup2(ends[1], STDOUT_FILENO);
        close(ends[1]);
        execvp(argv[1], argv + 1);
        _exit(NOT_FOUND);
    }
    close(ends[1]);
    number_lines(ends[0]);
    close(ends[0]);

    int status = 0;
    if (waitpid(child, &status, 0) == -1) {
        perror("waitpid");
        return 1;
    }
    if (WIFEXITED(status) && WEXITSTATUS(status) == NOT_FOUND) {
        printf("could not be started\n");
    } else {
        printf("ended with %d\n", WEXITSTATUS(status));
    }
    return 0;
}
