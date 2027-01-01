#include <iostream>
#include <span>
#include <string>
#include <vector>

// largest returns the index of the first largest number, or -1 when there is none.
int largest(std::span<const int> jumps) {
    int best = -1;
    int index = 0;
    for (int jump : jumps) {
        if (best == -1 || jump > jumps[best]) {
            best = index;
        }
        ++index;
    }
    return best;
}

void report(std::string name, std::span<const int> half, int offset) {
    int best = largest(half);
    if (best == -1) {
        std::cout << name << ": none\n";
    } else {
        std::cout << name << ": " << half[best] << " at " << best + offset << "\n";
    }
}

int main() {
    int n = 0;
    if (!(std::cin >> n) || n < 1) {
        return 1;
    }
    std::vector<int> jumps(n);
    for (int i = 0; i < n; ++i) {
        std::cin >> jumps[i];
    }
    std::span<const int> all = jumps;
    report("first half", all.first(n / 2), 0);
    report("second half", all.subspan(n / 2), n / 2);
}
