#include <format>
#include <iostream>

int main() {
    int space_a = 417;
    int space_b = 902;
    std::cout << std::format("A: {} B: {}\n", space_a, space_b);

    const int driveway = space_a;
    space_a = space_b;
    space_b = driveway;

    std::cout << std::format("A: {} B: {}\n", space_a, space_b);

    const double fee = 3.5;
    std::cout << std::format("Fee: {:.2f}\n", fee);
}
