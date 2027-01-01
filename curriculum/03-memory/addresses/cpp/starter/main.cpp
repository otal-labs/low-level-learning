#include <iostream>

void split_time(int total, int* hours, int* minutes, int* seconds) {
    // TODO: store all three parts, and leave out the seconds when nobody wants them
    *hours = 0;
    *minutes = 0;
    *seconds = total;
}

int main() {
    int total = 0;
    if (!(std::cin >> total)) {
        return 1;
    }
    int hours = 0;
    int minutes = 0;
    int seconds = 0;
    split_time(total, &hours, &minutes, &seconds);
    std::cout << "long: " << hours << " h " << minutes << " min " << seconds << " s\n";
    // TODO: call it again with nullptr, and print the short line
}
