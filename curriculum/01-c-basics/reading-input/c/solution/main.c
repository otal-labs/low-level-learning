#include <stdio.h>

int main(void) {
    int day = 0;
    int month = 0;
    int year = 0;

    if (scanf("%d %d %d", &day, &month, &year) != 3) {
        printf("Not a date\n");
        return 0;
    }

    printf("%d-%d-%d\n", year, month, day);
    return 0;
}
