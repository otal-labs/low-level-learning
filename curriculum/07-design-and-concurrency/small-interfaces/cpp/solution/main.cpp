#include <iostream>
#include <string>

#include "room.hpp"

// This file is finished. Notice how little it has to know about the room.
int main() {
    Room room;
    std::string command;
    while (std::cin >> command) {
        int from = 0;
        int to = 0;
        std::string name;
        if (command == "book" && std::cin >> from >> to >> name) {
            std::cout << (room.book(from, to, name) ? "ok" : "not possible") << "\n";
        } else if (command == "who" && std::cin >> from) {
            std::cout << room.who(from).value_or("nobody") << "\n";
        } else if (command == "free" && std::cin >> from) {
            std::cout << room.free_from(from) << "\n";
        }
    }
}
