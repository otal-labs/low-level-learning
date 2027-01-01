#ifndef ROOM_H
#define ROOM_H

#define MAX_GUESTS 10
#define MAX_LINE 200

struct room {
    // TODO: what do you need to remember about the guests?
    int count;
};

// Takes a new connection into the room. The room closes it when the guest has left.
void room_add(struct room *room, int fd);

// Deals with everybody who has sent something or left. Does not wait.
void room_serve(struct room *room);

// Closes all connections that are still open.
void room_close(struct room *room);

#endif
