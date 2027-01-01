#include <algorithm>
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

// Adds the value, unless it is there, and returns the root of the changed tree.
int insert(Tree& tree, int at, int value) {
    // TODO
    (void)tree;
    (void)value;
    return at;
}

int height(const Tree& tree, int at) {
    // TODO
    return at == tree.root ? 0 : 1;
}

// Prints the values from low to high, both included, in ascending order.
void print_between(const Tree& tree, int at, int low, int high) {
    // TODO: when is there no need to look at the left side at all?
    if (at != -1 && low <= high) {
        std::cout << tree.nodes[at].value << " ";
    }
}

int main() {
    int low = 0;
    int high = 0;
    if (!(std::cin >> low >> high)) {
        return 1;
    }

    Tree tree;
    int value = 0;
    while (std::cin >> value) {
        tree.root = insert(tree, tree.root, value);
    }

    std::cout << "Height: " << height(tree, tree.root) << "\n";
    std::cout << "Between: ";
    print_between(tree, tree.root, low, high);
    std::cout << "\n";
}
