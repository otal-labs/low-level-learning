#include <iostream>

int main() {
    int grams = 0;
    char kind = ' ';
    if (!(std::cin >> grams >> kind)) {
        return 1;
    }

    int factor = 1;
    if (kind == 'e') {
        factor = 2;
    }

    if (grams <= 0 || grams > 20000) {
        std::cout << "Refused\n";
    } else if (grams <= 100) {
        std::cout << "Letter: " << 2 * factor << "\n";
    } else if (grams <= 2000) {
        std::cout << "Packet: " << 5 * factor << "\n";
    } else {
        std::cout << "Parcel: " << 12 * factor << "\n";
    }
}
