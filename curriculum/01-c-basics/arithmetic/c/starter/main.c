#include <stdio.h>

int main(void) {
    int tiles = 0;
    int per_box = 0;
    if (scanf("%d %d", &tiles, &per_box) != 2) {
        return 1;
    }

    // TODO: calculate the three results
    int full = 0;
    int loose = 0;
    double boxes = 0;

    printf("Full boxes: %d\n", full);
    printf("Loose tiles: %d\n", loose);
    printf("In boxes: %.2f\n", boxes);
    return 0;
}
