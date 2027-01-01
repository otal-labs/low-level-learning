#include <fcntl.h>
#include <signal.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/socket.h>
#include <unistd.h>

#include "room.h"

// Prints what a guest has received, with the number in front of every line.
static void print_received(int number, int fd) {
    char buffer[4000];
    ssize_t count = read(fd, buffer, sizeof buffer);
    int at_start = 1;
    for (ssize_t i = 0; i < count; i++) {
        if (at_start) {
            printf("[%d] ", number);
        }
        putchar(buffer[i]);
        at_start = buffer[i] == '\n';
    }
}

int main(void) {
    signal(SIGPIPE, SIG_IGN);
    struct room room = {0};
    int guests[MAX_GUESTS];
    int count = 0;
    char line[600];
    while (fgets(line, sizeof line, stdin) != NULL) {
        line[strcspn(line, "\n")] = '\0';
        int number = 0;
        int text = 0;
        if (strcmp(line, "join") == 0 && count < MAX_GUESTS) {
            int ends[2];
            if (socketpair(AF_UNIX, SOCK_STREAM, 0, ends) == -1) {
                perror("socketpair");
                return 1;
            }
            fcntl(ends[0], F_SETFL, O_NONBLOCK);
            guests[count] = ends[0];
            count++;
            room_add(&room, ends[1]);
        } else if (sscanf(line, "send %d %n", &number, &text) == 1 && number >= 1 && number <= count && guests[number - 1] != -1) {
            for (char *c = line + text; *c != '\0'; c++) {
                if (*c == '|') {
                    *c = '\n';
                }
            }
            if (write(guests[number - 1], line + text, strlen(line + text)) == -1) {
                printf("guest %d is not connected\n", number);
            }
        } else if (sscanf(line, "leave %d", &number) == 1 && number >= 1 && number <= count && guests[number - 1] != -1) {
            close(guests[number - 1]);
            guests[number - 1] = -1;
        }

        room_serve(&room);
        for (int i = 0; i < count; i++) {
            if (guests[i] != -1) {
                print_received(i + 1, guests[i]);
            }
        }
    }
    room_close(&room);
    for (int i = 0; i < count; i++) {
        if (guests[i] != -1) {
            close(guests[i]);
        }
    }
    return 0;
}
