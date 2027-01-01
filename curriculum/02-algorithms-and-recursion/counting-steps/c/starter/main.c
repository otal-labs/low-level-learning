#include <stdio.h>

#define MAX 1000

// How many of the sorted values are smaller than limit.
int count_below(const int values[], int count, int limit) {
    // TODO: halve the part that is still possible, instead of looking at every value
    return values[0] < limit ? count : 0;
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
        // TODO: how many are at least from and at most to?
        printf("%d\n", count_below(minutes, count, to));
    }
    return 0;
}
