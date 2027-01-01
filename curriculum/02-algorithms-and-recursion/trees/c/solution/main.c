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
    if (at == -1) {
        int added = t->used;
        t->used++;
        t->nodes[added] = (struct node){value, -1, -1};
        return added;
    }
    if (value < t->nodes[at].value) {
        t->nodes[at].left = insert(t, t->nodes[at].left, value);
    } else if (value > t->nodes[at].value) {
        t->nodes[at].right = insert(t, t->nodes[at].right, value);
    }
    return at;
}

int height(const struct tree *t, int at) {
    if (at == -1) {
        return 0;
    }
    int left = height(t, t->nodes[at].left);
    int right = height(t, t->nodes[at].right);
    return 1 + (left > right ? left : right);
}

// Prints the values from low to high, both included, in ascending order.
void print_between(const struct tree *t, int at, int low, int high) {
    if (at == -1) {
        return;
    }
    int value = t->nodes[at].value;
    if (value > low) {
        print_between(t, t->nodes[at].left, low, high);
    }
    if (value >= low && value <= high) {
        printf("%d ", value);
    }
    if (value < high) {
        print_between(t, t->nodes[at].right, low, high);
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
