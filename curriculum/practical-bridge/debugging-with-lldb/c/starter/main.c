#include <stdio.h>
#include <stdlib.h>
#include <string.h>

// TODO: three mistakes are hidden in this program.

struct repair {
    char name[16];
    int urgency;
    struct repair *next;
};

// Puts a new repair into its place and returns the first of the queue.
static struct repair *add_repair(struct repair *first, const char *name, int urgency) {
    struct repair *r = malloc(sizeof *r);
    if (r == NULL) {
        exit(1);
    }
    snprintf(r->name, sizeof r->name, "%s", name);
    r->urgency = urgency;

    struct repair *before = NULL;
    struct repair *after = first;
    while (after != NULL && after->urgency > urgency) {
        before = after;
        after = after->next;
    }
    r->next = after;
    if (before == NULL) {
        return r;
    }
    before->next = r;
    return first;
}

// Removes every repair with this name and returns the first of the queue.
static struct repair *cancel_repairs(struct repair *first, const char *name) {
    struct repair *before = NULL;
    struct repair *r = first;
    while (r != NULL) {
        if (strcmp(r->name, name) == 0) {
            if (before == NULL) {
                first = r->next;
            } else {
                before->next = r->next;
            }
            free(r);
        }
        before = r;
        r = r->next;
    }
    return first;
}

static void list_repairs(const struct repair *first) {
    if (first == NULL) {
        printf("empty\n");
    }
    for (const struct repair *r = first; r != NULL; r = r->next) {
        printf("%s %d\n", r->name, r->urgency);
    }
}

int main(void) {
    struct repair *first = NULL;
    char command[8];
    while (scanf("%7s", command) == 1) {
        char name[16];
        int urgency = 0;
        if (strcmp(command, "add") == 0 && scanf("%15s %d", name, &urgency) == 2) {
            first = add_repair(first, name, urgency);
        } else if (strcmp(command, "cancel") == 0 && scanf("%15s", name) == 1) {
            first = cancel_repairs(first, name);
        } else if (strcmp(command, "list") == 0) {
            list_repairs(first);
        }
    }
    while (first != NULL) {
        struct repair *next = first->next;
        free(first);
        first = next;
    }
    return 0;
}
