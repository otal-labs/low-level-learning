#include <iostream>

int main() {
    int grams = 0;
    char kind = ' ';
    if (!(std::cin >> grams >> kind)) {
        return 1;
    }

    // TODO: choose the right line and the right price
    int price = 2;
    std::cout << "Letter: " << price << "\n";
}
