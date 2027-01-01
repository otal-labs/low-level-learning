#include <signal.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/socket.h>
#include <sys/wait.h>
#include <unistd.h>

#include "server.h"

// Sends the request in pieces with short pauses.
static void send_pieces(int server, const char *text) {
    size_t left = strlen(text);
    size_t piece = left / 7 + 1;
    while (left > 0) {
        size_t now = left < piece ? left : piece;
        if (write(server, text, now) == -1) {
            return; // the server has hung up
        }
        usleep(1000);
        text += now;
        left -= now;
    }
}

static void send_request(int server, const char *line) {
    static char request[6000];
    if (strcmp(line, "flood") == 0) {
        memset(request, 'x', sizeof request - 1);
    } else if (strncmp(line, "raw ", 4) == 0) {
        snprintf(request, sizeof request, "%s\r\n\r\n", line + 4);
    } else {
        snprintf(request, sizeof request, "%s HTTP/1.1\r\nHost: localhost\r\nAccept: */*\r\n\r\n", line);
    }
    send_pieces(server, request);
}

static void print_answer(int server) {
    char buffer[500];
    ssize_t count = 0;
    int empty = 1;
    while ((count = read(server, buffer, sizeof buffer)) > 0) {
        empty = 0;
        for (ssize_t i = 0; i < count; i++) {
            if (buffer[i] != '\r') {
                putchar(buffer[i]);
            }
        }
    }
    if (empty) {
        printf("no answer\n");
    }
}

// Lets a child send the request and print the answer, while this process is the server.
static void visit(const char *line) {
    int ends[2];
    if (socketpair(AF_UNIX, SOCK_STREAM, 0, ends) == -1) {
        perror("socketpair");
        exit(1);
    }
    fflush(stdout);
    pid_t child = fork();
    if (child == -1) {
        perror("fork");
        exit(1);
    }
    if (child == 0) {
        close(ends[1]);
        signal(SIGPIPE, SIG_IGN);
        send_request(ends[0], line);
        print_answer(ends[0]);
        fflush(stdout);
        _exit(0);
    }
    close(ends[0]);
    handle_request(ends[1]);
    shutdown(ends[1], SHUT_WR);
    // Take what is still on its way, or the browser would lose the answer.
    char rest[500];
    while (read(ends[1], rest, sizeof rest) > 0) {
    }
    close(ends[1]);
    waitpid(child, NULL, 0);
}

int main(void) {
    signal(SIGPIPE, SIG_IGN);
    char line[500];
    while (fgets(line, sizeof line, stdin) != NULL) {
        line[strcspn(line, "\n")] = '\0';
        visit(line);
    }
    return 0;
}
