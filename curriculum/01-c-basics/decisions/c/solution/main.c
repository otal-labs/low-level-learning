#include <stdio.h>

int main(void) {
    int grams = 0;
    char kind = ' ';
    if (scanf("%d %c", &grams, &kind) != 2) {
        return 1;
    }

    int factor = 1;
    if (kind == 'e') {
        factor = 2;
    }

    if (grams <= 0 || grams > 20000) {
        printf("Refused\n");
    } else if (grams <= 100) {
        printf("Letter: %d\n", 2 * factor);
    } else if (grams <= 2000) {
        printf("Packet: %d\n", 5 * factor);
    } else {
        printf("Parcel: %d\n", 12 * factor);
    }
    return 0;
}
