#include <stdbool.h>
#include <stdio.h>
#include <string.h>

#define LINE 64
#define PLACES 8

struct cache {
    long lines[PLACES]; // -1 is an empty place
};

static void flush(struct cache *c) {
    for (int i = 0; i < PLACES; i++) {
        c->lines[i] = -1;
    }
}

// Reads an address and returns true if it was a miss.
static bool misses(struct cache *c, long address) {
    long line = address / LINE;
    long *place = &c->lines[line % PLACES];
    if (*place == line) {
        return false;
    }
    *place = line;
    return true;
}

int main(void) {
    struct cache cache;
    flush(&cache);
    char command[8];
    while (scanf("%7s", command) == 1) {
        long address = 0;
        long count = 0;
        long step = 0;
        if (strcmp(command, "read") == 0 && scanf("%ld", &address) == 1) {
            printf("%s\n", misses(&cache, address) ? "miss" : "hit");
        } else if (strcmp(command, "walk") == 0 && scanf("%ld %ld %ld", &address, &count, &step) == 3) {
            long missed = 0;
            for (long i = 0; i < count; i++) {
                missed += misses(&cache, address + i * step);
            }
            printf("%ld reads, %ld misses\n", count, missed);
        } else if (strcmp(command, "flush") == 0) {
            flush(&cache);
        }
    }
    return 0;
}
