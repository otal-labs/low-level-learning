#include <iostream>
#include <string>

#include "meter.hpp"

// This file is finished. It shows how the class is used.
int main() {
    parking::Meter meter;
    std::string command;
    int number = 0;
    while (std::cin >> command >> number) {
        if (command == "coin") {
            std::cout << (meter.insert(number) ? "ok" : "coin returned") << "\n";
        } else if (command == "wait") {
            meter.wait(number);
        }
        std::cout << meter.minutes() << " min\n";
    }
}
