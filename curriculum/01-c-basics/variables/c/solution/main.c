#include <stdio.h>

int main(void) {
    int space_a = 417;
    int space_b = 902;
    printf("A: %d B: %d\n", space_a, space_b);

    int driveway = space_a;
    space_a = space_b;
    space_b = driveway;

    printf("A: %d B: %d\n", space_a, space_b);

    const double fee = 3.5;
    printf("Fee: %.2f\n", fee);
    return 0;
}
