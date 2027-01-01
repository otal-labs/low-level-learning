#include <limits.h>
#include <stdio.h>

// fits says whether a + b is a value an int can have. It must not calculate a + b.
int fits(int a, int b) {
    if (b > 0) {
        return a <= INT_MAX - b;
    }
    return a >= INT_MIN - b;
}

int main(void) {
    int total = 0;
    int number = 0;
    int value;
    while (scanf("%d", &value) == 1) {
        number++;
        if (!fits(total, value)) {
            printf("number %d does not fit after %d\n", number, total);
            return 0;
        }
        total += value;
    }
    printf("total %d\n", total);
    return 0;
}
