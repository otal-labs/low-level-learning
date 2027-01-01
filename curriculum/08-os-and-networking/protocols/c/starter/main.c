#include <signal.h>
#include <stdint.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/socket.h>
#include <sys/wait.h>
#include <unistd.h>

#include "receive.h"

struct sender {
    int fd;
    size_t piece;
};

// Sends in pieces with short pauses, so that they arrive one by one.
static void send_bytes(const struct sender *s, const unsigned char *bytes, size_t size) {
    while (size > 0) {
        size_t now = size < s->piece ? size : s->piece;
        if (write(s->fd, bytes, now) == -1) {
            _exit(0); // the receiver has hung up
        }
        usleep(500);
        bytes += now;
        size -= now;
    }
}

static void put_number(unsigned char *bytes, uint32_t value) {
    for (int i = 0; i < 4; i++) {
        bytes[i] = (unsigned char)(value >> (24 - 8 * i));
    }
}

static void send_message(const struct sender *s, char kind, const void *content, size_t size) {
    unsigned char bytes[300];
    bytes[0] = (unsigned char)kind;
    put_number(bytes + 1, (uint32_t)size);
    memcpy(bytes + 5, content, size);
    send_bytes(s, bytes, 5 + size);
}

static void send_all(int fd) {
    struct sender s = {.fd = fd, .piece = 1000};
    char line[250];
    while (fgets(line, sizeof line, stdin) != NULL) {
        line[strcspn(line, "\n")] = '\0';
        if (strncmp(line, "piece ", 6) == 0) {
            s.piece = (size_t)atoi(line + 6);
        } else if (strncmp(line, "text ", 5) == 0) {
            send_message(&s, 't', line + 5, strlen(line + 5));
        } else if (strncmp(line, "number ", 7) == 0) {
            unsigned char content[4];
            put_number(content, (uint32_t)atoi(line + 7));
            send_message(&s, 'n', content, sizeof content);
        } else if (strncmp(line, "raw ", 4) == 0) {
            unsigned char bytes[100];
            size_t count = 0;
            for (char *hex = strtok(line + 4, " "); hex != NULL && count < sizeof bytes; hex = strtok(NULL, " ")) {
                bytes[count] = (unsigned char)strtol(hex, NULL, 16);
                count++;
            }
            send_bytes(&s, bytes, count);
        }
    }
}

int main(void) {
    int ends[2];
    if (socketpair(AF_UNIX, SOCK_STREAM, 0, ends) == -1) {
        perror("socketpair");
        return 1;
    }
    pid_t child = fork();
    if (child == -1) {
        perror("fork");
        return 1;
    }
    if (child == 0) {
        close(ends[1]);
        signal(SIGPIPE, SIG_IGN);
        send_all(ends[0]);
        _exit(0);
    }
    close(ends[0]);
    receive_messages(ends[1]);
    close(ends[1]);
    waitpid(child, NULL, 0);
    return 0;
}
