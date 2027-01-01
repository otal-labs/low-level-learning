#include <iostream>
#include <stack>
#include <string>

int main() {
    std::string line;
    if (!std::getline(std::cin, line)) {
        return 1;
    }

    std::stack<char> open;
    // TODO: go through the line. Remember opening brackets, and compare closing ones with the last that is open

    if (open.empty()) {
        std::cout << "balanced\n";
    }
}
