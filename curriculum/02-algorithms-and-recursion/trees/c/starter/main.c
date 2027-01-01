#include <stdio.h>

#define MAX 1000

struct node {
    int value;
    int left;
    int right;
};

struct tree {
    struct node nodes[MAX];
    int used;
    int root;
};

// Adds the value, unless it is there, and returns the root of the changed tree.
int insert(struct tree *t, int at, int value) {
    // TODO
    (void)t;
    (void)value;
    return at;
}

int height(const struct tree *t, int at) {
    // TODO
    return at == t->root ? 0 : 1;
}

// Prints the values from low to high, both included, in ascending order.
void print_between(const struct tree *t, int at, int low, int high) {
    // TODO: when is there no need to look at the left side at all?
    if (at != -1 && low <= high) {
        printf("%d ", t->nodes[at].value);
    }
}

int main(void) {
    int low = 0;
    int high = 0;
    if (scanf("%d %d", &low, &high) != 2) {
        return 1;
    }

    struct tree t = {.root = -1};
    int value = 0;
    while (t.used < MAX && scanf("%d", &value) == 1) {
        t.root = insert(&t, t.root, value);
    }

    printf("Height: %d\n", height(&t, t.root));
    printf("Between: ");
    print_between(&t, t.root, low, high);
    printf("\n");
    return 0;
}
