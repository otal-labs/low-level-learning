#include "store.h"

#include <stdio.h>
#include <string.h>

struct tool *store_add(struct store *store, const char *name) {
    if (store->count == MAX_TOOLS || store_find(store, name) != NULL) {
        return NULL;
    }
    struct tool *tool = &store->tools[store->count];
    *tool = (struct tool){0};
    snprintf(tool->name, sizeof tool->name, "%s", name);
    store->count++;
    return tool;
}

struct tool *store_find(struct store *store, const char *name) {
    for (int i = 0; i < store->count; i++) {
        if (strcmp(store->tools[i].name, name) == 0) {
            return &store->tools[i];
        }
    }
    return NULL;
}
