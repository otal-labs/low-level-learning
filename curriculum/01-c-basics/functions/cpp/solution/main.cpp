#include <format>
#include <iostream>

// The minutes since midnight at this time of day.
int to_minutes(int hour, int minute) {
    return hour * 60 + minute;
}

// Prints minutes since midnight as a time, like 09:05.
void print_time(int minutes) {
    const int today = minutes % (24 * 60);
    std::cout << std::format("{:02}:{:02}\n", today / 60, today % 60);
}

int main() {
    int hour = 0;
    int minute = 0;
    int duration = 0;
    if (!(std::cin >> hour >> minute >> duration)) {
        return 1;
    }

    const int start = to_minutes(hour, minute);
    std::cout << "Leaves ";
    print_time(start);
    std::cout << "Arrives ";
    print_time(start + duration);
}
