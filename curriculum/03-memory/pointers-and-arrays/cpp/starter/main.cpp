#include <iostream>
#include <span>
#include <vector>

// largest returns the index of the first largest number, or -1 when there is none.
int largest(std::span<const int> jumps) {
    // TODO: look at every number
    if (jumps.empty()) {
        return -1;
    }
    return 0;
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
    // TODO: do this for each half, and say "none" when it is empty
    int best = largest(all);
    std::cout << "first half: " << all[best] << " at " << best << "\n";
}
