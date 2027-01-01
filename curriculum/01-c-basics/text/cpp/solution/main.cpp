#include <cctype>
#include <iostream>
#include <string>

int main() {
    std::string title;
    if (!std::getline(std::cin, title)) {
        return 1;
    }

    std::string address;
    bool gap = false;
    for (unsigned char c : title) {
        if (!std::isalnum(c)) {
            gap = true;
            continue;
        }
        if (gap && !address.empty()) {
            address += '-';
        }
        gap = false;
        address += static_cast<char>(std::tolower(c));
    }

    if (address.empty()) {
        std::cout << "(empty)\n";
    } else {
        std::cout << address << "\n";
    }
}
