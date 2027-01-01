#include <format>
#include <iostream>
#include <vector>

int coldest(const std::vector<int>& values) {
    int result = values[0];
    for (std::size_t i = 1; i <= values.size(); ++i) {
        if (values[i] < result) {
            result = values[i];
        }
    }
    return result;
}

int warmest(const std::vector<int>& values) {
    int result = 0;
    for (int value : values) {
        if (value > result) {
            result = value;
        }
    }
    return result;
}

double average(const std::vector<int>& values, int count) {
    int total = 0;
    for (int value : values) {
        total += value;
    }
    return total / count;
}

// TODO: find the four mistakes in this program
int main() {
    std::vector<int> degrees;
    int count = 0;
    int next = 0;
    while (std::cin >> next) {
        degrees.push_back(next);
        ++count;
    }
    if (count = 0) {
        std::cout << "No readings\n";
        return 0;
    }

    std::cout << std::format("Coldest: {}\n", coldest(degrees));
    std::cout << std::format("Warmest: {}\n", warmest(degrees));
    std::cout << std::format("Average: {:.1f}\n", average(degrees, count));
}
