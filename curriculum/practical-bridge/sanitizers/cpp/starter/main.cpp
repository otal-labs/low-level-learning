#include <iostream>
#include <string>
#include <vector>

constexpr int cells = 200;
constexpr int red_zone = 4;

int main() {
    std::string command;
    std::string name;
    while (std::cin >> command >> name) {
        int number = 0;
        if (command == "alloc" && std::cin >> number) {
            // TODO: hand out a block of number cells
        } else if (command == "free") {
            // TODO: mark the cells of the block as freed
        } else if (command == "use" && std::cin >> number) {
            // TODO: ask the shadow about the cell
        }
    }
    // TODO: report the leaks
}
