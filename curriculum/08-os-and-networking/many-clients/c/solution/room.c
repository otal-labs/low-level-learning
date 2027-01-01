#include "room.h"

#include <poll.h>
#include <stdio.h>
#include <string.h>
#include <unistd.h>

void room_add(struct room *room, int fd) {
    room->guests[room->count] = (struct guest){.fd = fd};
    room->count++;
}

static void tell_others(const struct room *room, int speaker, const char *text) {
    for (int i = 0; i < room->count; i++) {
        if (i == speaker || room->guests[i].fd == -1) {
            continue;
        }
        if (write(room->guests[i].fd, text, strlen(text)) == -1) {
            perror("write"); // that guest has left, and the next poll will notice it
        }
    }
}

static void take_bytes(struct room *room, int index, const char *bytes, ssize_t count) {
    struct guest *g = &room->guests[index];
    for (ssize_t i = 0; i < count; i++) {
        if (bytes[i] == '\n') {
            char text[MAX_LINE + 20];
            snprintf(text, sizeof text, "%d: %.*s\n", index + 1, g->length, g->line);
            tell_others(room, index, text);
            g->length = 0;
        } else if (g->length < MAX_LINE) {
            g->line[g->length] = bytes[i];
            g->length++;
        }
    }
}

void room_serve(struct room *room) {
    for (;;) {
        struct pollfd waiting[MAX_GUESTS];
        for (int i = 0; i < room->count; i++) {
            waiting[i] = (struct pollfd){.fd = room->guests[i].fd, .events = POLLIN};
        }
        if (poll(waiting, (nfds_t)room->count, 0) <= 0) {
            return;
        }
        for (int i = 0; i < room->count; i++) {
            if (waiting[i].revents == 0) {
                continue;
            }
            char buffer[100];
            ssize_t count = read(waiting[i].fd, buffer, sizeof buffer);
            if (count > 0) {
                take_bytes(room, i, buffer, count);
                continue;
            }
            close(waiting[i].fd);
            room->guests[i].fd = -1;
            char text[20];
            snprintf(text, sizeof text, "%d left\n", i + 1);
            tell_others(room, i, text);
        }
    }
}

void room_close(struct room *room) {
    for (int i = 0; i < room->count; i++) {
        if (room->guests[i].fd != -1) {
            close(room->guests[i].fd);
            room->guests[i].fd = -1;
        }
    }
}
