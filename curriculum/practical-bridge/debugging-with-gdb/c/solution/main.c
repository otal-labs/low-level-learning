#include <stdio.h>
#include <string.h>

#define BAGS 8

struct bag {
    char tag[6];
    short weight;
};

struct room {
    struct bag bags[BAGS];
    int count;
};

// Returns the bag with this tag, or NULL.
static struct bag *find_bag(struct room *room, const char *tag) {
    for (int i = 0; i < room->count; i++) {
        if (strcmp(room->bags[i].tag, tag) == 0) {
            return &room->bags[i];
        }
    }
    return NULL;
}

static void put_bag(struct room *room, const char *tag, int weight) {
    if (room->count == BAGS) {
        printf("full\n");
        return;
    }
    struct bag *b = &room->bags[room->count];
    b->weight = (short)weight;
    snprintf(b->tag, sizeof b->tag, "%.5s", tag);
    room->count++;
    printf("%s is in\n", b->tag);
}

static void remove_at(struct room *room, int index) {
    for (int i = index; i < room->count - 1; i++) {
        room->bags[i] = room->bags[i + 1];
    }
    room->count--;
}

static void get_bag(struct room *room, const char *tag) {
    struct bag *b = find_bag(room, tag);
    if (b == NULL) {
        printf("no such bag\n");
        return;
    }
    printf("%s weighs %d\n", b->tag, b->weight);
    remove_at(room, (int)(b - room->bags));
}

static void list_bags(const struct room *room) {
    int total = 0;
    for (int i = 0; i < room->count; i++) {
        printf("%s %d\n", room->bags[i].tag, room->bags[i].weight);
        total += room->bags[i].weight;
    }
    printf("total %d\n", total);
}

int main(void) {
    struct room room = {0};
    char command[8];
    while (scanf("%7s", command) == 1) {
        char tag[32];
        int weight = 0;
        if (strcmp(command, "put") == 0 && scanf("%31s %d", tag, &weight) == 2) {
            put_bag(&room, tag, weight);
        } else if (strcmp(command, "get") == 0 && scanf("%31s", tag) == 1) {
            get_bag(&room, tag);
        } else if (strcmp(command, "list") == 0) {
            list_bags(&room);
        }
    }
    return 0;
}
