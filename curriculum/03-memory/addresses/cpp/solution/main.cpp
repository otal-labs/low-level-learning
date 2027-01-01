#include <iostream>

void split_time(int total, int* hours, int* minutes, int* seconds) {
    *hours = total / 3600;
    *minutes = total % 3600 / 60;
    if (seconds) {
        *seconds = total % 60;
    }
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
    split_time(total, &hours, &minutes, nullptr);
    std::cout << "short: " << hours << " h " << minutes << " min\n";
}
