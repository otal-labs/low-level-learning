#include <array>
#include <iostream>
#include <string>

// How many characters each letter takes on an old label printer: i and l are narrow (1), m and w
// are wide (3), and all the others take 2.
constexpr std::array<int, 26> make_widths() {
    std::array<int, 26> widths{};
    // TODO: fill it
    return widths;
}

constexpr auto widths = make_widths();
// TODO: static_assert that a takes 2, that i and l take 1, and that m and w take 3

// The width of a whole text. Characters that are not small letters take 2.
// TODO: make it usable at compile time (std::string_view), and add up the widths. Then add
// static_assert(width("milk") == 7);
int width(const std::string& text) {
    return static_cast<int>(text.size());
}

int main() {
    constexpr int label = 12;
    std::string word;
    while (std::cin >> word) {
        const int needed = width(word);
        std::cout << word << " " << needed << (needed <= label ? " fits" : " is too wide") << "\n";
    }
}
