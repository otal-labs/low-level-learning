#include <stdio.h>
#include <string.h>

#define MAX 100

struct node {
    char title[20];
    int next;
};

struct playlist {
    struct node nodes[MAX];
    int used;
    int first;
};

int new_node(struct playlist *p, const char title[]) {
    int at = p->used;
    p->used++;
    snprintf(p->nodes[at].title, sizeof p->nodes[at].title, "%s", title);
    p->nodes[at].next = -1;
    return at;
}

// The node with this title, or -1.
int find(const struct playlist *p, const char title[]) {
    for (int at = p->first; at != -1; at = p->nodes[at].next) {
        if (strcmp(p->nodes[at].title, title) == 0) {
            return at;
        }
    }
    return -1;
}

void add_last(struct playlist *p, const char title[]) {
    // TODO: what if the list is empty?
    p->first = new_node(p, title);
}

void insert_after(struct playlist *p, int before, const char title[]) {
    // TODO
    (void)p;
    (void)before;
    (void)title;
}

// Removes the song and returns 1, or returns 0 if it is not there.
int remove_song(struct playlist *p, const char title[]) {
    // TODO: what if it is the first?
    return find(p, title) != -1;
}

void print(const struct playlist *p) {
    // TODO: with " > " between the songs, and "(empty)" if there are none
    printf("%d\n", p->first);
}

int main(void) {
    struct playlist p = {.first = -1};
    char command[20];
    char a[20];
    char b[20];
    while (scanf("%19s %19s", command, a) == 2) {
        if (strcmp(command, "add") == 0) {
            add_last(&p, a);
        } else if (strcmp(command, "after") == 0 && scanf("%19s", b) == 1) {
            int before = find(&p, a);
            if (before == -1) {
                printf("no %s\n", a);
            } else {
                insert_after(&p, before, b);
            }
        } else if (strcmp(command, "remove") == 0) {
            if (!remove_song(&p, a)) {
                printf("no %s\n", a);
            }
        }
    }
    print(&p);
    return 0;
}
