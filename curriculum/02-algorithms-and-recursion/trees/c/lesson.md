# Trees

A sorted array finds a value in a few steps, but adding one means moving half of the rest. A hash table adds quickly,
but has no order. Is there something that can do both? Think about what binary search does: look at one value, then go
left or right. What if every value carried two notes, one for each way? Then nothing has to be moved, and the search
simply follows the notes. That is a **binary search tree**.

```
              50
            /    \
          30      70
         /  \    /
       20   40  60
```

The parts have names. 50 is the **root**. 30 and 70 are its **children**. 20, 40 and 60 have none and are
called **leaves**. And there is one rule, which holds at **every** node:

> everything on its left is smaller, everything on its right is larger.

To find 60: 60 is larger than 50, so go right. Smaller than 70, so go left. Found. The whole left half was never looked
at.

## Finding a value

A node is like one of a linked list, only with two notes in place of one. Again we use indexes, and -1 means that there
is nobody.

```c run
#include <stdio.h>

struct node {
    int value;
    int left;
    int right;
};

int main(void) {
    struct node nodes[6] = {
        {50, 1, 2}, {30, 3, 4}, {70, 5, -1},
        {20, -1, -1}, {40, -1, -1}, {60, -1, -1},
    };
    int wanted = 60;
    int at = 0;
    while (at != -1 && nodes[at].value != wanted) {
        printf("%d, go %s\n", nodes[at].value,
            wanted < nodes[at].value ? "left" : "right");
        at = wanted < nodes[at].value ? nodes[at].left : nodes[at].right;
    }
    printf("%s\n", at == -1 ? "not there" : "found");
    return 0;
}
```

```output
50, go right
70, go left
found
```

## Adding one

Where does 45 go? Search for it. 50, left. 30, right. 40, right, and there is nobody: -1. That empty place is exactly
where 45 belongs, because that is where a later search will look for it.

Now think recursively. A tree is either empty, or a node with a smaller tree on its left and a smaller tree on its
right. So adding to a tree means: if it is empty, the new node **is** the tree. If not, add to one of the two smaller
trees. The function returns the root of the tree after the change, so that the one above can write it down:

```c run
#include <stdio.h>

struct node {
    int value;
    int left;
    int right;
};

struct tree {
    struct node nodes[100];
    int used;
    int root;
};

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

void print_in_order(const struct tree *t, int at) {
    if (at == -1) {
        return;
    }
    print_in_order(t, t->nodes[at].left);
    printf("%d ", t->nodes[at].value);
    print_in_order(t, t->nodes[at].right);
}

int main(void) {
    struct tree t = {.root = -1};
    int values[7] = {50, 30, 70, 20, 40, 60, 30};
    for (int i = 0; i < 7; i++) {
        t.root = insert(&t, t.root, values[i]);
    }
    print_in_order(&t, t.root);
    printf("\n%d nodes\n", t.used);
    return 0;
}
```

```output
20 30 40 50 60 70 
6 nodes
```

(`(struct node){value, -1, -1}` makes a struct on the spot, without a name.)

`t->nodes[at].left = insert(t, t->nodes[at].left, value);` reads: my left tree is what comes back when the value has
been added to my left tree. Most of the time the same index comes back, and nothing changes. Only where the tree was
empty, a new one appears. That is how the new node gets connected without a special case, for the root as well.

The second 30 was neither smaller nor larger, so nothing happened. This tree keeps each value once.

## Walking in order

Look at `print_in_order`. It says: first everything smaller, then me, then everything larger. By the rule of the tree,
that is the sorted order. You never called a sort, and the output is sorted.

Move the `printf` to the front, and each node is printed before its children. Move it to the end, and it comes after
them. The three have names: in order, **preorder** and **postorder**. The last is what you need when the children have
to be finished first, for example to calculate how high a tree is:

```c
int height(const struct tree *t, int at) {
    if (at == -1) {
        return 0;
    }
    int left = height(t, t->nodes[at].left);
    int right = height(t, t->nodes[at].right);
    return 1 + (left > right ? left : right);
}
```

An empty tree has height 0. Every other one is one higher than the higher of its two sides.

## Leaving out a side

A walk need not go everywhere. How many values are smaller than 35? At 50, you know something about its whole right side
without looking: everything there is larger still. Which nodes will this program look at?

```c run
#include <stdio.h>

struct node {
    int value;
    int left;
    int right;
};

int count_below(const struct node nodes[], int at, int limit) {
    if (at == -1) {
        return 0;
    }
    printf("at %d\n", nodes[at].value);
    if (nodes[at].value >= limit) {
        return count_below(nodes, nodes[at].left, limit);
    }
    return count_below(nodes, nodes[at].left, limit) + 1
        + count_below(nodes, nodes[at].right, limit);
}

int main(void) {
    struct node nodes[6] = {
        {50, 1, 2}, {30, 3, 4}, {70, 5, -1},
        {20, -1, -1}, {40, -1, -1}, {60, -1, -1},
    };
    printf("%d below 35\n", count_below(nodes, 0, 35));
    return 0;
}
```

```output
at 50
at 30
at 20
at 40
2 below 35
```

70 and 60 were never touched. In a large tree, one such decision leaves out thousands of nodes. The left side has a
question of its own: when can nothing on the left be large enough? You will need it in the exercise.

## No base case

The whole art is in the line `if (at == -1)`. Leave it out, and this happens at the first leaf:

```c crash
#include <stdio.h>

struct node {
    int value;
    int left;
    int right;
};

int sum(const struct node nodes[], int at) {
    return nodes[at].value + sum(nodes, nodes[at].left)
        + sum(nodes, nodes[at].right);
}

int main(void) {
    struct node nodes[3] = {{50, 1, 2}, {30, -1, -1}, {70, -1, -1}};
    printf("%d\n", sum(nodes, 0));
    return 0;
}
```

The compiler warns already: `infinite recursion detected`. Every way through the function calls it again. When it runs,
30 has no left child, so `at` becomes -1. The sanitizer reports a `stack-buffer-underflow`: somebody read in front of
the beginning of the array. With trees, do not ask "does this node have a left child?" before each call. Go there and
let the call for -1 answer.

## The shape decides

Searching takes as many steps as the tree is high. In the tree above, 6 values need at most 3 steps. A tree of a million
values, nicely filled, is 20 high. That is O(log n), like binary search.

But the shape depends on the order in which the values came. Add 10, 20, 30, 40 in this order:

```
10
  \
   20
     \
      30
        \
         40
```

Everything is larger than what came before, so everything goes right. That is a linked list, and searching is O(n)
again. It is the same trap as with quick sort: data that is already sorted is the worst case.

Real programs use trees that repair themselves. When one side gets too high, they turn a few nodes so that it is
balanced again. The best known is the **red-black tree**. You do not have to write one. You have to know that it exists,
and why.

## Tree or hash table?

Both find a key quickly. The hash table is usually quicker. Take a tree when order matters: print everything sorted,
find the smallest, find everything between two values, find the next larger one.

## Remember

- At every node: smaller on the left, larger on the right.
- A tree is empty, or a node with two smaller trees. Functions on trees follow this sentence.
- `-1` is the base case. Go there, and let the call answer.
- Left, me, right gives the sorted order.
- Finding and adding take as many steps as the tree is high: log n at best, n if the values came sorted.
