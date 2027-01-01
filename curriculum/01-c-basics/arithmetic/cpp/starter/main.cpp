#include <format>
#include <iostream>

int main() {
    int tiles = 0;
    int per_box = 0;
    if (!(std::cin >> tiles >> per_box)) {
        return 1;
    }

    // TODO: calculate the three results
    int full = 0;
    int loose = 0;
    double boxes = 0;

    std::cout << std::format("Full boxes: {}\n", full);
    std::cout << std::format("Loose tiles: {}\n", loose);
    std::cout << std::format("In boxes: {:.2f}\n", boxes);
}
