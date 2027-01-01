#include <format>
#include <iostream>

int main() {
    int tiles = 0;
    int per_box = 0;
    if (!(std::cin >> tiles >> per_box)) {
        return 1;
    }

    const int full = tiles / per_box;
    const int loose = tiles % per_box;
    const double boxes = static_cast<double>(tiles) / per_box;

    std::cout << std::format("Full boxes: {}\n", full);
    std::cout << std::format("Loose tiles: {}\n", loose);
    std::cout << std::format("In boxes: {:.2f}\n", boxes);
}
