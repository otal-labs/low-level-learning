#ifndef ROOM_H
#define ROOM_H

#include <stdbool.h>

// The bookings of one meeting room on one day. Times are minutes since midnight. A booking from
// 540 to 600 includes 540 and not 600, so the next one can begin at 600.
typedef struct room room;

// Room for a name of 15 letters and the ending zero.
#define ROOM_NAME_SIZE 16

// Makes a room without bookings. The caller ends it with room_destroy. NULL when there is no memory.
room *room_create(void);
void room_destroy(room *r);

// Books the room. Returns false, and changes nothing, when it is taken at any moment in between,
// when the times make no sense (from is not before to, or they are not between 0 and 1440), or
// when there is no memory.
bool room_book(room *r, int from, int to, const char *name);

// Who has the room at this time? NULL if nobody has. The text belongs to the room, and is good
// until the next booking.
const char *room_who(const room *r, int time);

// The first moment from this time on at which the room is free. 1440 if it is taken until midnight.
int room_free_from(const room *r, int time);

#endif
