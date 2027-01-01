#include <algorithm>
#include <iostream>
#include <vector>

// The fewest pieces that add up to exactly length, or -1 if it cannot be done.
int fewest_pieces(int length, const std::vector<int>& kinds) {
    const int impossible = length + 1;
    std::vector<int> best(length + 1, impossible);
    best[0] = 0;
    for (int part = 1; part <= length; ++part) {
        for (int kind : kinds) {
            if (kind <= part) {
                best[part] = std::min(best[part], best[part - kind] + 1);
            }
        }
    }
    return best[length] == impossible ? -1 : best[length];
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
