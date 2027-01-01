#include "room.h"

#include <stdio.h>
#include <stdlib.h>

typedef struct {
    int from;
    int to;
    char name[ROOM_NAME_SIZE];
} booking;

// The bookings stand in the order in which they were made.
struct room {
    booking *bookings;
    int count;
    int capacity;
};

room *room_create(void) {
    return calloc(1, sizeof(room));
}

void room_destroy(room *r) {
    if (r != NULL) {
        free(r->bookings);
        free(r);
    }
}

static const booking *booking_at(const room *r, int time) {
    for (int i = 0; i < r->count; i++) {
        if (r->bookings[i].from <= time && time < r->bookings[i].to) {
            return &r->bookings[i];
        }
    }
    return NULL;
}

static bool is_free(const room *r, int from, int to) {
    for (int i = 0; i < r->count; i++) {
        if (from < r->bookings[i].to && r->bookings[i].from < to) {
            return false;
        }
    }
    return true;
}

bool room_book(room *r, int from, int to, const char *name) {
    if (from < 0 || to > 1440 || from >= to || !is_free(r, from, to)) {
        return false;
    }
    if (r->count == r->capacity) {
        int capacity = r->capacity == 0 ? 8 : r->capacity * 2;
        booking *bigger = realloc(r->bookings, capacity * sizeof *bigger);
        if (bigger == NULL) {
            return false;
        }
        r->bookings = bigger;
        r->capacity = capacity;
    }
    booking *b = &r->bookings[r->count++];
    b->from = from;
    b->to = to;
    snprintf(b->name, sizeof b->name, "%s", name);
    return true;
}

const char *room_who(const room *r, int time) {
    const booking *b = booking_at(r, time);
    return b != NULL ? b->name : NULL;
}

int room_free_from(const room *r, int time) {
    const booking *b = booking_at(r, time);
    while (b != NULL) {
        time = b->to;
        b = booking_at(r, time);
    }
    return time;
}
