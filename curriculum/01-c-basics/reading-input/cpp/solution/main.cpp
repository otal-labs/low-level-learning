#include <iostream>

int main() {
    int day = 0;
    int month = 0;
    int year = 0;

    if (!(std::cin >> day >> month >> year)) {
        std::cout << "Not a date\n";
        return 0;
    }

    std::cout << year << "-" << month << "-" << day << "\n";
}
