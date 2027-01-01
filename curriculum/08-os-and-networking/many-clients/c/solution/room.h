#ifndef ROOM_H
#define ROOM_H

#define MAX_GUESTS 10
#define MAX_LINE 200

struct guest {
    int fd; // -1 when the guest has left
    char line[MAX_LINE];
    int length; // of what has come of the line so far
};

struct room {
    struct guest guests[MAX_GUESTS]; // number 1 is at index 0
    int count;
};

// Takes a new connection into the room. The room closes it when the guest has left.
void room_add(struct room *room, int fd);

// Deals with everybody who has sent something or left. Does not wait.
void room_serve(struct room *room);

// Closes all connections that are still open.
void room_close(struct room *room);

#endif
