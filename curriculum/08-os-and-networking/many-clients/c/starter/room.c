#include "room.h"

#include <poll.h>
#include <stdio.h>
#include <string.h>
#include <unistd.h>

void room_add(struct room *room, int fd) {
    // TODO: remember the guest instead of hanging up
    room->count++;
    close(fd);
}

void room_serve(struct room *room) {
    // TODO: poll, read once from everybody who is ready, and repeat until nobody is
    (void)room;
}

void room_close(struct room *room) {
    // TODO
    (void)room;
}
