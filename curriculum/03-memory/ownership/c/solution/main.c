#include <stdio.h>
#include <stdlib.h>
#include <string.h>

// A badge owns its name. NULL means that it has none.
struct badge {
    char *name;
};

// rename_badge copies name, which can be NULL, and frees the old one.
void rename_badge(struct badge *b, const char *name) {
    char *copy = NULL;
    if (name != NULL) {
        copy = strdup(name);
        if (copy == NULL) {
            exit(1);
        }
    }
    free(b->name);
    b->name = copy;
}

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
            rename_badge(&a, word);
        } else if (strcmp(command, "copy") == 0) {
            rename_badge(&b, a.name);
        } else if (strcmp(command, "clear") == 0) {
            rename_badge(&a, NULL);
        } else if (strcmp(command, "show") == 0) {
            show(&a, &b);
        }
    }
    rename_badge(&a, NULL);
    rename_badge(&b, NULL);
    return 0;
}
