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
    // TODO: padding, and the check whether it fits
    (void)align;
    void *piece = a->data + a->used;
    a->used += size;
    return piece;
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
            if (scanf("%zu %zu", &size, &align) != 2) {
                break;
            }
            unsigned char *piece = arena_take(&a, size, align);
            printf("at %d\n", (int)(piece - a.data));
        }
        // TODO: mark and back
    }
    printf("peak %zu\n", a.peak);
    free(a.data);
    return 0;
}
