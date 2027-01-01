#include <algorithm>
#include <iostream>
#include <optional>
#include <span>
#include <thread>
#include <vector>

// What was found in one part of the values.
struct Result {
    int over = 0;                // how many values are above the limit
    std::optional<int> highest;  // nothing if the part was empty
};

Result measure(std::span<const int> values, int limit) {
    // TODO: go through the values
    (void)values;
    (void)limit;
    return {};
}

int main() {
    int limit = 0;
    std::cin >> limit;
    std::vector<int> values;
    int value = 0;
    while (std::cin >> value) {
        values.push_back(value);
    }

    // TODO: cut the values into four parts, let a thread measure each, wait for all of them, and
    // put the results together. This does everything in one thread.
    const Result all = measure(values, limit);
    std::cout << "over " << limit << ": " << all.over << "\n";
}
