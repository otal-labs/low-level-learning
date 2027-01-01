#include <stdio.h>
#include <stdlib.h>
#include <string.h>

struct arena {
    unsigned char *data;
    size_t size;
    size_t used;
    size_t mark;
    size_t peak;
};

// arena_take returns size bytes at a multiple of align, or NULL when they do not fit.
void *arena_take(struct arena *a, size_t size, size_t align) {
    size_t over = a->used % align;
    size_t start = over == 0 ? a->used : a->used + align - over;
    if (start > a->size || size > a->size - start) {
        return NULL;
    }
    a->used = start + size;
    if (a->used > a->peak) {
        a->peak = a->used;
    }
    return a->data + start;
}

int main(void) {
    struct arena a = {.data = malloc(64), .size = 64};
    if (a.data == NULL) {
        return 1;
    }
    char command[8];
    while (scanf("%7s", command) == 1) {
        if (strcmp(command, "take") == 0) {
            size_t size, align;
            if (scanf("%zu %zu", &size, &align) != 2 || align == 0) {
                break;
            }
            unsigned char *piece = arena_take(&a, size, align);
            if (piece == NULL) {
                printf("full\n");
            } else {
                printf("at %d\n", (int)(piece - a.data));
            }
        } else if (strcmp(command, "mark") == 0) {
            a.mark = a.used;
        } else if (strcmp(command, "back") == 0) {
            a.used = a.mark;
        }
    }
    printf("peak %zu\n", a.peak);
    free(a.data);
    return 0;
}
