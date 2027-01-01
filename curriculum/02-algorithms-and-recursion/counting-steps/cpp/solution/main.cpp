#include <iostream>
#include <vector>

// How many of the sorted values are smaller than limit.
std::size_t count_below(const std::vector<int>& sorted, int limit) {
    std::size_t low = 0;
    std::size_t high = sorted.size();
    while (low < high) {
        const std::size_t middle = low + (high - low) / 2;
        if (sorted[middle] < limit) {
            low = middle + 1;
        } else {
            high = middle;
        }
    }
    return low;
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
        std::cout << count_below(minutes, to + 1) - count_below(minutes, from) << "\n";
    }
}
