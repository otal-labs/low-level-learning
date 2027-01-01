#include <stdio.h>

// round_up returns the smallest multiple of alignment that is not below offset.
int round_up(int offset, int alignment) {
    int over = offset % alignment;
    if (over == 0) {
        return offset;
    }
    return offset + alignment - over;
}

int main(void) {
    int offset = 0;
    int used = 0;
    int strictest = 1;
    int size;
    int count = 0;
    while (scanf("%d", &size) == 1) {
        offset = round_up(offset, size);
        printf("%s%d", count > 0 ? " " : "", offset);
        offset += size;
        used += size;
        if (size > strictest) {
            strictest = size;
        }
        count++;
    }
    int total = round_up(offset, strictest);
    printf("\nsize %d, padding %d\n", total, total - used);
    return 0;
}
