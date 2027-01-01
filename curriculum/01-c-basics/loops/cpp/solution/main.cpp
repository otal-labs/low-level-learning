#include <iostream>

int main() {
    int litres = 0;
    int total = 0;
    int highest = 0;

    while (std::cin >> litres) {
        if (litres < 0) {
            continue;
        }
        std::cout << litres << " ";
        for (int i = 0; i < litres; ++i) {
            std::cout << "#";
        }
        std::cout << "\n";

        total += litres;
        if (litres > highest) {
            highest = litres;
        }
    }

    std::cout << "Total: " << total << "\n";
    std::cout << "Highest: " << highest << "\n";
}
