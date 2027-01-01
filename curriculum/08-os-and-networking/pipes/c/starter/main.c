#include <stdio.h>
#include <sys/wait.h>
#include <unistd.h>

int main(int argc, char *argv[]) {
    if (argc < 2) {
        printf("usage: app COMMAND [ARGUMENT...]\n");
        return 0;
    }
    // TODO: a pipe, a child that becomes argv[1], and a loop that numbers the lines
    execvp(argv[1], argv + 1);
    printf("could not be started\n");
    return 0;
}
