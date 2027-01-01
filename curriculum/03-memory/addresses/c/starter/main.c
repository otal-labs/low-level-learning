#include <stdio.h>

int split_time(int total, int *hours, int *minutes, int *seconds) {
    // TODO: return 0 when total is negative
    // TODO: store all three parts, not only the seconds
    *hours = 0;
    *minutes = 0;
    *seconds = total;
    return 1;
}

int main(void) {
    int total;
    if (scanf("%d", &total) != 1) {
        return 1;
    }
    int hours, minutes, seconds;
    // TODO: look at what split_time returns
    split_time(total, &hours, &minutes, &seconds);
    printf("%d seconds is %d h %d min %d s\n", total, hours, minutes, seconds);
    return 0;
}
