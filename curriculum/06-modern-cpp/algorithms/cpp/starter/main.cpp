#include <algorithm>
#include <iostream>
#include <vector>

int main() {
    std::vector<int> numbers;
    int number = 0;
    while (std::cin >> number && number != 0) {
        numbers.push_back(number);
    }
    // TODO: sort them, and keep each only once

    while (std::cin >> number) {
        // TODO: is it reserved? If not, what is the next reserved one?
        std::cout << number << " is free\n";
    }
}
