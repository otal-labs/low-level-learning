#include <stdio.h>
#include <string.h>

#define LINE 64
#define PLACES 8

int main(void) {
    char command[8];
    while (scanf("%7s", command) == 1) {
        long address = 0;
        long count = 0;
        long step = 0;
        if (strcmp(command, "read") == 0 && scanf("%ld", &address) == 1) {
            // TODO: hit or miss?
            printf("miss\n");
        } else if (strcmp(command, "walk") == 0 && scanf("%ld %ld %ld", &address, &count, &step) == 3) {
            // TODO: read them all and count the misses
        } else if (strcmp(command, "flush") == 0) {
            // TODO: empty the cache
        }
    }
    return 0;
}
