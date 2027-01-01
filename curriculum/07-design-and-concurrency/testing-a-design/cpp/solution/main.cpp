#include <iostream>
#include <optional>
#include <string>

#include "candidates.hpp"

// Says whether this version of parse_time does what the task says.
bool is_right(ParseTime parse_time) {
    struct Case {
        std::string_view text;
        std::optional<int> minutes;
    };
    const Case cases[] = {
        {"14:05", 845},          {"14:35", 875},          {"00:00", 0},
        {"00:01", 1},            {"23:59", 1439},         {"24:00", std::nullopt},
        {"12:60", std::nullopt}, {"12:05x", std::nullopt}, {"12.05", std::nullopt},
        {"9:05", std::nullopt},  {"12:5", std::nullopt},  {"ab:cd", std::nullopt},
        {"", std::nullopt},      {"-1:30", std::nullopt}, {" 9:05", std::nullopt},
    };
    for (const Case& c : cases) {
        if (parse_time(c.text) != c.minutes) {
            return false;
        }
    }
    return true;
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
