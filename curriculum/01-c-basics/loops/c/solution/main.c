#include <stdio.h>

int main(void) {
    int litres = 0;
    int total = 0;
    int highest = 0;

    while (scanf("%d", &litres) == 1) {
        if (litres < 0) {
            continue;
        }
        printf("%d ", litres);
        for (int i = 0; i < litres; i++) {
            printf("#");
        }
        printf("\n");

        total += litres;
        if (litres > highest) {
            highest = litres;
        }
    }

    printf("Total: %d\n", total);
    printf("Highest: %d\n", highest);
    return 0;
}
