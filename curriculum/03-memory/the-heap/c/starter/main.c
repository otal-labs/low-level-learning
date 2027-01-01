#include <stdio.h>
#include <stdlib.h>

int main(void) {
    int n;
    if (scanf("%d", &n) != 1 || n < 1) {
        return 1;
    }
    // TODO: ask for memory for n weights and read them
    // TODO: read the second count, make room for that many more, and read those
    // TODO: print all weights, the last one first
    printf("%d parcels\n", n);
    // TODO: give the memory back
    return 0;
}
