#include <stdio.h>

// The minutes since midnight at this time of day.
int to_minutes(int hour, int minute) {
    return hour * 60 + minute;
}

// Prints minutes since midnight as a time, like 09:05.
void print_time(int minutes) {
    int today = minutes % (24 * 60);
    printf("%02d:%02d\n", today / 60, today % 60);
}

int main(void) {
    int hour = 0;
    int minute = 0;
    int duration = 0;
    if (scanf("%d %d %d", &hour, &minute, &duration) != 3) {
        return 1;
    }

    int start = to_minutes(hour, minute);
    printf("Leaves ");
    print_time(start);
    printf("Arrives ");
    print_time(start + duration);
    return 0;
}
