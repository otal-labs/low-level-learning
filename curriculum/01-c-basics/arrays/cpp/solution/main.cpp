#include <format>
#include <iostream>
#include <vector>

double average(const std::vector<int>& values) {
    int total = 0;
    for (int value : values) {
        total += value;
    }
    return static_cast<double>(total) / values.size();
}

// The index of the largest value, the first one if there are several.
std::size_t index_of_largest(const std::vector<int>& values) {
    std::size_t largest = 0;
    for (std::size_t i = 1; i < values.size(); ++i) {
        if (values[i] > values[largest]) {
            largest = i;
        }
    }
    return largest;
}

int main() {
    std::vector<int> rain;
    int value = 0;
    while (std::cin >> value) {
        rain.push_back(value);
    }
    if (rain.empty()) {
        std::cout << "No days\n";
        return 0;
    }

    const double usual = average(rain);
    int above = 0;
    for (int day : rain) {
        if (day > usual) {
            ++above;
        }
    }

    std::cout << std::format("Average: {:.2f}\n", usual);
    std::cout << std::format("Above average: {}\n", above);
    std::cout << std::format("Wettest day: {}\n", index_of_largest(rain) + 1);
}
