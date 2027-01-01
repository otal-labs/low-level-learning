#include <iostream>
#include <vector>

// The fewest pieces that add up to exactly length, or -1 if it cannot be done.
int fewest_pieces(int length, const std::vector<int>& kinds) {
    // TODO: here is the greedy way, and it is wrong. Replace it with a table.
    int pieces = 0;
    for (int kind : kinds) {
        pieces += length / kind;
        length %= kind;
    }
    return length == 0 ? pieces : -1;
}

int main() {
    int length = 0;
    if (!(std::cin >> length)) {
        return 1;
    }
    std::vector<int> kinds;
    int kind = 0;
    while (std::cin >> kind) {
        kinds.push_back(kind);
    }

    const int pieces = fewest_pieces(length, kinds);
    if (pieces == -1) {
        std::cout << "impossible\n";
    } else {
        std::cout << pieces << " pieces\n";
    }
}
