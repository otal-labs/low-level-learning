#include <stdio.h>
#include <string.h>

#include "room.h"

// This file is finished. Notice how little it has to know about the room.
int main(void) {
    room *r = room_create();
    if (r == NULL) {
        return 1;
    }
    char command[8];
    while (scanf("%7s", command) == 1) {
        int from = 0;
        int to = 0;
        char name[ROOM_NAME_SIZE];
        if (strcmp(command, "book") == 0 && scanf("%d %d %15s", &from, &to, name) == 3) {
            printf("%s\n", room_book(r, from, to, name) ? "ok" : "not possible");
        } else if (strcmp(command, "who") == 0 && scanf("%d", &from) == 1) {
            const char *who = room_who(r, from);
            printf("%s\n", who != NULL ? who : "nobody");
        } else if (strcmp(command, "free") == 0 && scanf("%d", &from) == 1) {
            printf("%d\n", room_free_from(r, from));
        }
    }
    room_destroy(r);
    return 0;
}
