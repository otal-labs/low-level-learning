#include <stdio.h>

#define MAX 1000

// How many of the sorted values are smaller than limit.
int count_below(const int values[], int count, int limit) {
    int low = 0;
    int high = count - 1;
    while (low <= high) {
        int middle = low + (high - low) / 2;
        if (values[middle] < limit) {
            low = middle + 1;
        } else {
            high = middle - 1;
        }
    }
    return low;
}

int main(void) {
    int minutes[MAX] = {0};
    int count = 0;
    if (scanf("%d", &count) != 1 || count < 0 || count > MAX) {
        return 1;
    }
    for (int i = 0; i < count; i++) {
        if (scanf("%d", &minutes[i]) != 1) {
            return 1;
        }
    }

    int from = 0;
    int to = 0;
    while (scanf("%d %d", &from, &to) == 2) {
        printf("%d\n", count_below(minutes, count, to + 1) - count_below(minutes, count, from));
    }
    return 0;
}
