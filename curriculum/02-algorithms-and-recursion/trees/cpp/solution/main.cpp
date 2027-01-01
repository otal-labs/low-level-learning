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

int height(const Tree& tree, int at) {
    if (at == -1) {
        return 0;
    }
    return 1 + std::max(height(tree, tree.nodes[at].left), height(tree, tree.nodes[at].right));
}

// Prints the values from low to high, both included, in ascending order.
void print_between(const Tree& tree, int at, int low, int high) {
    if (at == -1) {
        return;
    }
    const int value = tree.nodes[at].value;
    if (value > low) {
        print_between(tree, tree.nodes[at].left, low, high);
    }
    if (value >= low && value <= high) {
        std::cout << value << " ";
    }
    if (value < high) {
        print_between(tree, tree.nodes[at].right, low, high);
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
