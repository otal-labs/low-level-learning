#include <stdio.h>
#include <stdlib.h>
#include <string.h>

struct guest {
    char *name;
    struct guest *next;
};

struct list {
    struct guest *first;
    int count;
};

// add puts a guest with a copy of the name at the front.
void add(struct list *l, const char *name) {
    struct guest *g = malloc(sizeof *g);
    if (g == NULL) {
        exit(1);
    }
    g->name = malloc(strlen(name) + 1);
    if (g->name == NULL) {
        exit(1);
    }
    strcpy(g->name, name);
    g->next = l->first;
    l->first = g;
    l->count++;
}

// clear gives back every guest.
void clear(struct list *l) {
    struct guest *g = l->first;
    while (g != NULL) {
        struct guest *next = g->next;
        free(g->name);
        free(g);
        g = next;
    }
    l->first = NULL;
}

int main(void) {
    struct list *l = malloc(sizeof *l);
    if (l == NULL) {
        return 1;
    }
    l->first = NULL;
    l->count = 0;

    char name[31];
    while (scanf("%30s", name) == 1) {
        add(l, name);
    }
    for (struct guest *g = l->first; g != NULL; g = g->next) {
        printf("%s\n", g->name);
    }
    printf("%d guests\n", l->count);
    clear(l);
    free(l);
    return 0;
}
