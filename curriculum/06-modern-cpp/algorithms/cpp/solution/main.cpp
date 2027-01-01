#include <algorithm>
#include <iostream>
#include <vector>

int main() {
    std::vector<int> numbers;
    int number = 0;
    while (std::cin >> number && number != 0) {
        numbers.push_back(number);
    }
    std::sort(numbers.begin(), numbers.end());
    numbers.erase(std::unique(numbers.begin(), numbers.end()), numbers.end());

    while (std::cin >> number) {
        const auto place = std::lower_bound(numbers.begin(), numbers.end(), number);
        if (place != numbers.end() && *place == number) {
            std::cout << number << " is reserved, number " << place - numbers.begin() + 1 << " of " << numbers.size()
                      << "\n";
        } else if (place != numbers.end()) {
            std::cout << number << " is free, next reserved " << *place << "\n";
        } else {
            std::cout << number << " is free\n";
        }
    }
}
