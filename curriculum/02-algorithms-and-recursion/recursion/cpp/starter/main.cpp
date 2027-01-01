#include <format>
#include <iostream>
#include <string>

// Writes a number that is not negative with ' between groups of three digits.
std::string grouped(int n) {
    // TODO: what is the base case, and what is the smaller problem?
    return std::to_string(n);
}

int main() {
    int n = 0;
    while (std::cin >> n) {
        // TODO: negative numbers
        std::cout << grouped(n) << "\n";
    }
}
