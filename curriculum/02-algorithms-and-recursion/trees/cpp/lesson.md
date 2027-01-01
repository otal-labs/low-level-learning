# Trees

A game keeps a list of high scores. New ones come in all the time, and at any moment somebody wants the best ten, or
everybody between 500 and 600 points. A sorted vector finds quickly, but adding means moving half of the rest. A hash
table adds quickly, but has no order. Think about what binary search does: look at one value, then go left or right.
What if every value carried two notes, one for each way? Then nothing has to be moved, and the search simply follows the
notes. That is a **binary search tree**.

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

## A tree in a vector

A node is like one of a linked list, only with two notes in place of one. Again we use indexes, and -1 means that there
is nobody.

Where does a new value go? Search for it, and you end at an empty place. That is exactly where it belongs, because that
is where a later search will look for it.

Now think recursively. A tree is either empty, or a node with a smaller tree on its left and a smaller tree on its
right. So adding to a tree means: if it is empty, the new node **is** the tree. If not, add to one of the two smaller
trees. The function returns the root of the tree after the change, so that the one above can write it down:

```cpp run
#include <iostream>
#include <vector>

struct Node {
    int value = 0;
    int left = -1;
    int right = -1;
};

struct Tree {
    std::vector<Node> nodes;
    int root = -1;
};

int insert(Tree& tree, int at, int value) {
    if (at == -1) {
        tree.nodes.push_back({.value = value});
        return static_cast<int>(tree.nodes.size()) - 1;
    }
    if (value < tree.nodes[at].value) {
        const int left = insert(tree, tree.nodes[at].left, value);
        tree.nodes[at].left = left;
    } else if (value > tree.nodes[at].value) {
        const int right = insert(tree, tree.nodes[at].right, value);
        tree.nodes[at].right = right;
    }
    return at;
}

void print_in_order(const Tree& tree, int at) {
    if (at == -1) {
        return;
    }
    print_in_order(tree, tree.nodes[at].left);
    std::cout << tree.nodes[at].value << " ";
    print_in_order(tree, tree.nodes[at].right);
}

int main() {
    Tree tree;
    for (int score : {50, 30, 70, 20, 40, 60, 30}) {
        tree.root = insert(tree, tree.root, score);
    }
    print_in_order(tree, tree.root);
    std::cout << "\n" << tree.nodes.size() << " nodes\n";
}
```

```output
20 30 40 50 60 70 
6 nodes
```

The two lines about `left` read: my left tree is what comes back when the value has been added to my left tree. Most of
the time the same index comes back, and nothing changes. Only where the tree was empty, a new one appears. That is how
the new node gets connected without a special case, for the root as well.

The second 30 was neither smaller nor larger, so nothing happened. This tree keeps each value once.

## Walking in order

Look at `print_in_order`. It says: first everything smaller, then me, then everything larger. By the rule of the tree,
that is the sorted order. You never called a sort, and the output is sorted.

Other jobs need the children first. How high is a tree? One more than the higher of its two sides, and an empty tree has
height 0:

```cpp
int height(const Tree& tree, int at) {
    if (at == -1) {
        return 0;
    }
    return 1 + std::max(height(tree, tree.nodes[at].left),
        height(tree, tree.nodes[at].right));
}
```

Every function on a tree looks like this. The base case is the empty tree. Do not ask "does this node have a left
child?" before each call. Go there and let the call for -1 answer.

## Leaving out a side

A walk need not go everywhere. How many scores are lower than 35? At 50, you know something about its whole right side
without looking: everything there is larger still. Which nodes will this program look at?

```cpp run
#include <iostream>
#include <vector>

struct Node {
    int value = 0;
    int left = -1;
    int right = -1;
};

int count_below(const std::vector<Node>& nodes, int at, int limit) {
    if (at == -1) {
        return 0;
    }
    std::cout << "at " << nodes[at].value << "\n";
    if (nodes[at].value >= limit) {
        return count_below(nodes, nodes[at].left, limit);
    }
    return count_below(nodes, nodes[at].left, limit) + 1
        + count_below(nodes, nodes[at].right, limit);
}

int main() {
    const std::vector<Node> nodes = {{50, 1, 2}, {30, 3, 4}, {70, 5}, {20},
        {40}, {60}};
    std::cout << count_below(nodes, 0, 35) << " below 35\n";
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

## A reference that goes stale

It is tempting to give the node a short name, `Node& node = tree.nodes[at];`, and to work with that. Here is what can
happen:

```cpp crash
#include <iostream>
#include <vector>

struct Node {
    int value = 0;
    int left = -1;
};

int main() {
    std::vector<Node> nodes = {{50, -1}};
    Node& root = nodes[0];
    nodes.push_back({30, -1});
    root.left = 1;
    std::cout << nodes[0].left << "\n";
}
```

```
ERROR: AddressSanitizer: heap-use-after-free on address 0x502000000014
WRITE of size 4 at 0x502000000014 thread T0
    #0 0x5d567def082c in main main.cpp:13
```

A vector keeps its values side by side. When there is no room for one more, `push_back` finds a larger place, moves
everything there, and gives the old place back. `root` is a second name for a box in the **old** place. "Use after free"
says just that: the memory had been given back, and somebody wrote to it. Line 13 is `root.left = 1;`.

So a reference into a vector is good only until the vector grows. An index has no such problem, because number 0 is
number 0 in the new place too. This is why `insert` above stores the result first and then goes to `tree.nodes[at]`
anew.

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

## `std::set` and `std::map`

The trees in the library repair themselves. When one side gets too high, they turn a few nodes until it is balanced
again. So they are always O(log n), whatever comes in. `std::set` keeps values, and `std::map` goes from a key to a
value:

```cpp run
#include <iostream>
#include <map>
#include <set>
#include <string>

int main() {
    std::set<int> scores = {50, 30, 70, 20, 40, 60, 30};
    std::cout << *scores.begin() << " is the lowest\n";
    for (auto it = scores.lower_bound(35); it != scores.end() && *it <= 60;
            ++it) {
        std::cout << *it << " ";
    }
    std::cout << "\n";

    std::map<std::string, int> best;
    best["Tariq"] = 610;
    best["Ingrid"] = 540;
    best["Tariq"] = 655;
    for (const auto& [name, score] : best) {
        std::cout << name << " " << score << "\n";
    }
}
```

```output
20 is the lowest
40 50 60 
Ingrid 540
Tariq 655
```

`lower_bound(35)` goes down the tree to the first value that is not below 35, and returns the place, an iterator. `*it`
is the value there, and `++it` goes on to the next larger one.

The map is used like `std::unordered_map`, only that the keys come out in order. Which one do you take? The hash table
is usually quicker for "is it there?". Take the tree when order matters: everything sorted, the smallest, all between
two values, the next larger one.

## Remember

- At every node: smaller on the left, larger on the right. So left, me, right gives the sorted order.
- A tree is empty, or a node with two smaller trees. Functions on trees follow this sentence.
- Finding and adding take as many steps as the tree is high: log n at best, n if the values came sorted.
- A reference into a vector goes stale when the vector grows. An index does not.
- `std::set` and `std::map` are balanced trees with everything in order.
