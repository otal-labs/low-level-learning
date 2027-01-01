#include <stdio.h>

// Prints a number that is not negative, with ' between groups of three digits.
void print_grouped(int n) {
    if (n < 1000) {
        printf("%d", n);
        return;
    }
    print_grouped(n / 1000);
    printf("'%03d", n % 1000);
}

int main(void) {
    int n = 0;
    while (scanf("%d", &n) == 1) {
        if (n < 0) {
            printf("-");
            n = -n;
        }
        print_grouped(n);
        printf("\n");
    }
    return 0;
}
