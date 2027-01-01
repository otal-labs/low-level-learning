#include <iostream>
#include <vector>

// How many of the sorted values are smaller than limit.
std::size_t count_below(const std::vector<int>& sorted, int limit) {
    // TODO: halve the part that is still possible. Write it yourself this once, without <algorithm>
    return limit > 0 ? sorted.size() : 0;
}

int main() {
    std::size_t count = 0;
    std::cin >> count;
    std::vector<int> minutes(count); // count boxes, all of them 0
    for (int& minute : minutes) {
        std::cin >> minute;
    }

    int from = 0;
    int to = 0;
    while (std::cin >> from >> to) {
        // TODO: how many are at least from and at most to?
        std::cout << count_below(minutes, to) << "\n";
    }
}
