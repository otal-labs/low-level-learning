#include <array>
#include <iostream>
#include <string>
#include <string_view>

// How many characters each letter takes on an old label printer: i and l are narrow (1), m and w
// are wide (3), and all the others take 2.
constexpr std::array<int, 26> make_widths() {
    std::array<int, 26> widths{};
    for (int& w : widths) {
        w = 2;
    }
    widths['i' - 'a'] = 1;
    widths['l' - 'a'] = 1;
    widths['m' - 'a'] = 3;
    widths['w' - 'a'] = 3;
    return widths;
}

constexpr auto widths = make_widths();
static_assert(widths[0] == 2);
static_assert(widths['i' - 'a'] == 1 && widths['l' - 'a'] == 1);
static_assert(widths['m' - 'a'] == 3 && widths['w' - 'a'] == 3);

// The width of a whole text. Characters that are not small letters take 2.
constexpr int width(std::string_view text) {
    int total = 0;
    for (char c : text) {
        total += c >= 'a' && c <= 'z' ? widths[c - 'a'] : 2;
    }
    return total;
}
static_assert(width("") == 0);
static_assert(width("milk") == 7);
static_assert(width("A1") == 4);

int main() {
    constexpr int label = 12;
    std::string word;
    while (std::cin >> word) {
        const int needed = width(word);
        std::cout << word << " " << needed << (needed <= label ? " fits" : " is too wide") << "\n";
    }
}
