#ifndef STORE_H
#define STORE_H

#define MAX_TOOLS 50
#define NAME_SIZE 24

struct tool {
    char name[NAME_SIZE];
    char person[NAME_SIZE]; // who has it, empty when it is free
    int lent_on;            // the day, only meaningful when somebody has it
};

struct store {
    struct tool tools[MAX_TOOLS];
    int count;
};

// Adds a free tool. Returns NULL if there is no room, or if a tool with this name is there already.
struct tool *store_add(struct store *store, const char *name);

// Returns the tool with this name, or NULL.
struct tool *store_find(struct store *store, const char *name);

#endif
