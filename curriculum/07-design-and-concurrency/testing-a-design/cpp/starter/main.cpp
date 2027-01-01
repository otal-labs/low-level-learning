#include <iostream>
#include <optional>
#include <string>

#include "candidates.hpp"

// Says whether this version of parse_time does what the task says.
bool is_right(ParseTime parse_time) {
    // TODO: one ordinary case is not enough
    return parse_time("14:05") == 14 * 60 + 5;
}

int main() {
    std::string name;
    while (std::cin >> name) {
        if (const ParseTime candidate = find_candidate(name)) {
            std::cout << name << ": " << (is_right(candidate) ? "right" : "wrong") << "\n";
        } else {
            std::cout << name << ": no such version\n";
        }
    }
}
