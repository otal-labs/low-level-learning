#include <stdio.h>
#include <stdlib.h>
#include <string.h>

// A badge owns its name. NULL means that it has none.
struct badge {
    char *name;
};

// name_or_dash borrows the name to print it.
const char *name_or_dash(const struct badge *b) {
    if (b->name == NULL) {
        return "-";
    }
    return b->name;
}

void show(const struct badge *a, const struct badge *b) {
    printf("a=%s b=%s\n", name_or_dash(a), name_or_dash(b));
}

int main(void) {
    struct badge a = {NULL};
    struct badge b = {NULL};
    char command[10];
    while (scanf("%9s", command) == 1) {
        if (strcmp(command, "set") == 0) {
            char word[31];
            if (scanf("%30s", word) != 1) {
                break;
            }
            // TODO: a gets a copy of word
        } else if (strcmp(command, "copy") == 0) {
            // TODO: b gets its own copy of the name of a
        } else if (strcmp(command, "clear") == 0) {
            // TODO
        } else if (strcmp(command, "show") == 0) {
            show(&a, &b);
        }
    }
    // TODO: what do the badges still own here?
    return 0;
}
