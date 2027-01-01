#include <stdio.h>

int main(void) {
    int grams = 0;
    char kind = ' ';
    if (scanf("%d %c", &grams, &kind) != 2) {
        return 1;
    }

    // TODO: choose the right line and the right price
    int price = 2;
    printf("Letter: %d\n", price);
    return 0;
}
