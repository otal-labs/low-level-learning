#include <limits.h>
#include <stdio.h>

// fits says whether a + b is a value an int can have. It must not calculate a + b.
int fits(int a, int b) {
    // TODO
    (void)a;
    (void)b;
    return 1;
}

int main(void) {
    int total = 0;
    int value;
    while (scanf("%d", &value) == 1) {
        // TODO: count the numbers, and stop at the first that does not fit
        if (fits(total, value)) {
            total += value;
        }
    }
    printf("total %d\n", total);
    return 0;
}
