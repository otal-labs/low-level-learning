#include <iostream>
#include <string>

int main() {
    std::string team;
    int points = 0;
    int rounds = 0;
    while (std::cin >> team >> points) {
        // TODO: remember what you need for each team
        rounds++;
    }
    // TODO: one line for each team, in the order of the alphabet
    std::cout << rounds << " answers\n";
}
