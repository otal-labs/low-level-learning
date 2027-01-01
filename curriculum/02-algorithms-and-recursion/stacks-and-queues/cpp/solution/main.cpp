#include <iostream>
#include <stack>
#include <string>

// The opening bracket that belongs to a closing one, or 0 for any other character.
char partner(char c) {
    switch (c) {
    case ')':
        return '(';
    case ']':
        return '[';
    case '}':
        return '{';
    default:
        return 0;
    }
}

int main() {
    std::string line;
    if (!std::getline(std::cin, line)) {
        return 1;
    }

    std::stack<char> open;
    for (std::size_t i = 0; i < line.size(); ++i) {
        const char c = line[i];
        if (c == '(' || c == '[' || c == '{') {
            open.push(c);
        } else if (partner(c) != 0) {
            if (open.empty() || open.top() != partner(c)) {
                std::cout << "wrong at " << i + 1 << "\n";
                return 0;
            }
            open.pop();
        }
    }

    if (open.empty()) {
        std::cout << "balanced\n";
    } else {
        std::cout << open.size() << " still open\n";
    }
}
