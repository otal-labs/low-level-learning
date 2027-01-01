#include <stdio.h>

// largest returns the address of the first largest number from begin up to, but without, end.
const int *largest(const int *begin, const int *end) {
    // TODO: return NULL when there are no numbers, and look at all of them otherwise
    (void)end;
    return begin;
}

int main(void) {
    int jumps[100];
    int n;
    if (scanf("%d", &n) != 1 || n < 1 || n > 100) {
        return 1;
    }
    for (int i = 0; i < n; i++) {
        if (scanf("%d", &jumps[i]) != 1) {
            return 1;
        }
    }
    const int *best = largest(jumps, jumps + n);
    // TODO: do this for each half
    printf("first half: %d at %d\n", *best, 0);
    return 0;
}
