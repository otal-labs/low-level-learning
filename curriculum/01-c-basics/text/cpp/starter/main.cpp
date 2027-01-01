#include <cctype>
#include <iostream>
#include <string>

int main() {
    std::string title;
    if (!std::getline(std::cin, title)) {
        return 1;
    }

    std::string address;
    // TODO: go through title and build address

    std::cout << address << "\n";
}
