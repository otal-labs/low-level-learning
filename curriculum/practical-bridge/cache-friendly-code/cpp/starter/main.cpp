#include <iostream>
#include <string>

constexpr long line_size = 64;
constexpr long places = 8;

int main() {
    std::string command;
    while (std::cin >> command) {
        long address = 0;
        long count = 0;
        long step = 0;
        if (command == "read" && std::cin >> address) {
            // TODO: hit or miss?
            std::cout << "miss\n";
        } else if (command == "walk" && std::cin >> address >> count >> step) {
            // TODO: read them all and count the misses
        } else if (command == "flush") {
            // TODO: empty the cache
        }
    }
}
