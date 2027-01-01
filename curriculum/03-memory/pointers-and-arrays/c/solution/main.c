#include <stdio.h>

// largest returns the address of the first largest number from begin up to, but without, end.
const int *largest(const int *begin, const int *end) {
    if (begin == end) {
        return NULL;
    }
    const int *best = begin;
    for (const int *p = begin + 1; p != end; p++) {
        if (*p > *best) {
            best = p;
        }
    }
    return best;
}

void report(const char *name, const int *all, const int *best) {
    if (best == NULL) {
        printf("%s: none\n", name);
    } else {
        printf("%s: %d at %d\n", name, *best, (int)(best - all));
    }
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
    const int *middle = jumps + n / 2;
    report("first half", jumps, largest(jumps, middle));
    report("second half", jumps, largest(middle, jumps + n));
    return 0;
}
