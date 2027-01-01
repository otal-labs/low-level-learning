#include <format>
#include <iostream>
#include <vector>

double average(const std::vector<int>& values) {
    // TODO
    return static_cast<double>(values.size());
}

// The index of the largest value, the first one if there are several.
std::size_t index_of_largest(const std::vector<int>& values) {
    // TODO
    return values.size();
}

int main() {
    std::vector<int> rain;

    // TODO: read the values, then print the three lines or "No days"
    std::cout << std::format("{:.2f} {}\n", average(rain), index_of_largest(rain));
}
