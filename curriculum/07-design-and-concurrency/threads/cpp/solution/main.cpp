#include <algorithm>
#include <cstddef>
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
    Result result;
    for (int value : values) {
        if (value > limit) {
            result.over++;
        }
        result.highest = std::max(value, result.highest.value_or(value));
    }
    return result;
}

int main() {
    int limit = 0;
    std::cin >> limit;
    std::vector<int> values;
    int value = 0;
    while (std::cin >> value) {
        values.push_back(value);
    }

    constexpr std::size_t parts = 4;
    std::vector<Result> results(parts);
    {
        const std::span<const int> all = values;
        std::vector<std::jthread> threads;
        for (std::size_t i = 0; i < parts; i++) {
            const std::size_t from = all.size() * i / parts;
            const std::size_t to = all.size() * (i + 1) / parts;
            threads.emplace_back([&results, i, limit, part = all.subspan(from, to - from)] {
                results[i] = measure(part, limit);
            });
        }
    }

    Result total;
    for (const Result& result : results) {
        total.over += result.over;
        if (result.highest) {
            total.highest = std::max(*result.highest, total.highest.value_or(*result.highest));
        }
    }
    std::cout << "over " << limit << ": " << total.over << "\n";
    if (total.highest) {
        std::cout << "highest: " << *total.highest << "\n";
    } else {
        std::cout << "nothing measured\n";
    }
}
