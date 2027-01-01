#include <stdio.h>

int main(void) {
    int offset = 0;
    int size;
    int count = 0;
    while (scanf("%d", &size) == 1) {
        // TODO: go forward to an address that fits
        printf("%s%d", count > 0 ? " " : "", offset);
        offset += size;
        count++;
    }
    // TODO: round the size up, and count the padding
    printf("\nsize %d, padding %d\n", offset, 0);
    return 0;
}
