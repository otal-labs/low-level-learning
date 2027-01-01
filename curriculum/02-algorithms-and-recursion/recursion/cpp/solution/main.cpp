#include <format>
#include <iostream>
#include <string>

// Writes a number that is not negative with ' between groups of three digits.
std::string grouped(int n) {
    if (n < 1000) {
        return std::to_string(n);
    }
    return grouped(n / 1000) + std::format("'{:03}", n % 1000);
}

int main() {
    int n = 0;
    while (std::cin >> n) {
        if (n < 0) {
            std::cout << "-" << grouped(-n) << "\n";
        } else {
            std::cout << grouped(n) << "\n";
        }
    }
}
