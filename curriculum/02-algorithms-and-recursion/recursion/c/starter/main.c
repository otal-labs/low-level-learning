#include <stdio.h>

// Prints a number that is not negative, with ' between groups of three digits.
void print_grouped(int n) {
    // TODO: what is the base case, and what is the smaller problem?
    printf("%d", n);
}

int main(void) {
    int n = 0;
    while (scanf("%d", &n) == 1) {
        // TODO: negative numbers
        print_grouped(n);
        printf("\n");
    }
    return 0;
}
