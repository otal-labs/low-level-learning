#include <stdio.h>

int split_time(int total, int *hours, int *minutes, int *seconds) {
    if (total < 0) {
        return 0;
    }
    *hours = total / 3600;
    *minutes = total % 3600 / 60;
    *seconds = total % 60;
    return 1;
}

int main(void) {
    int total;
    if (scanf("%d", &total) != 1) {
        return 1;
    }
    int hours, minutes, seconds;
    if (split_time(total, &hours, &minutes, &seconds)) {
        printf("%d seconds is %d h %d min %d s\n", total, hours, minutes, seconds);
    } else {
        printf("%d is not a time\n", total);
    }
    return 0;
}
