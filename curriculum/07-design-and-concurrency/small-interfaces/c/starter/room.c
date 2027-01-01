#include "room.h"

#include <stdlib.h>

// TODO: decide how to store the bookings. Nobody outside of this file will know.
struct room {
    int count;
};

room *room_create(void) {
    return calloc(1, sizeof(room));
}

void room_destroy(room *r) {
    free(r);
}

bool room_book(room *r, int from, int to, const char *name) {
    (void)from;
    (void)to;
    (void)name;
    r->count++;
    return true;
}

const char *room_who(const room *r, int time) {
    (void)r;
    (void)time;
    return NULL;
}

int room_free_from(const room *r, int time) {
    (void)r;
    return time;
}
