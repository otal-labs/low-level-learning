#include <stdio.h>
#include <string.h>

#define CELLS 200
#define RED_ZONE 4

enum note { FORBIDDEN, USABLE, FREED };

struct block {
    int start;
    int size; // 0 when there is no such block
    int freed;
};

static void mark(enum note shadow[], const struct block *b, enum note note) {
    for (int i = 0; i < b->size; i++) {
        shadow[b->start + i] = note;
    }
}

static const char *look(const enum note shadow[], int cell) {
    if (cell < 0 || cell >= CELLS || shadow[cell] == FORBIDDEN) {
        return "buffer-overflow";
    }
    return shadow[cell] == FREED ? "use-after-free" : "ok";
}

int main(void) {
    enum note shadow[CELLS] = {FORBIDDEN};
    struct block blocks[26] = {0};
    int next = RED_ZONE;

    char command[8];
    char name = 0;
    while (scanf("%7s %c", command, &name) == 2) {
        struct block *b = &blocks[name - 'a'];
        int number = 0;
        if (strcmp(command, "alloc") == 0 && scanf("%d", &number) == 1) {
            if (number > CELLS - next) {
                printf("out of memory\n");
                continue;
            }
            *b = (struct block){.start = next, .size = number};
            mark(shadow, b, USABLE);
            next += number + RED_ZONE;
            printf("%c at %d\n", name, b->start);
        } else if (strcmp(command, "free") == 0) {
            if (b->freed) {
                printf("double-free\n");
            }
            b->freed = 1;
            mark(shadow, b, FREED);
        } else if (strcmp(command, "use") == 0 && scanf("%d", &number) == 1) {
            printf("%s\n", look(shadow, b->start + number));
        }
    }
    for (int i = 0; i < 26; i++) {
        if (blocks[i].size > 0 && !blocks[i].freed) {
            printf("leak of %d cells in %c\n", blocks[i].size, 'a' + i);
        }
    }
    return 0;
}
