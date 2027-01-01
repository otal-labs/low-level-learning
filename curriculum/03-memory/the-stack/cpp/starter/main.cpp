#include <iostream>
#include <span>
#include <vector>

// TODO: totals is gone when this returns, and nothing is added up yet
std::span<const int> running_totals(std::span<const int> changes) {
    std::vector<int> totals;
    for (int change : changes) {
        totals.push_back(change);
    }
    return totals;
}

int main() {
    int n = 0;
    if (!(std::cin >> n)) {
        return 1;
    }
    std::vector<int> changes(n);
    for (int i = 0; i < n; ++i) {
        std::cin >> changes[i];
    }
    // TODO: print the spaces only between the totals, and the highest one below
    for (int total : running_totals(changes)) {
        std::cout << total << " ";
    }
    std::cout << "\n";
}
