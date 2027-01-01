#include <stdio.h>

#define MAX_LENGTH 10000
#define MAX_KINDS 20

// The fewest pieces that add up to exactly length, or -1 if it cannot be done.
int fewest_pieces(int length, const int kinds[], int kind_count) {
    // TODO: here is the greedy way, and it is wrong. Replace it with a table.
    int pieces = 0;
    for (int i = 0; i < kind_count; i++) {
        pieces += length / kinds[i];
        length = length % kinds[i];
    }
    return length == 0 ? pieces : -1;
}

int main(void) {
    int length = 0;
    if (scanf("%d", &length) != 1 || length < 0 || length > MAX_LENGTH) {
        return 1;
    }
    int kinds[MAX_KINDS];
    int count = 0;
    while (count < MAX_KINDS && scanf("%d", &kinds[count]) == 1) {
        count++;
    }

    int pieces = fewest_pieces(length, kinds, count);
    if (pieces == -1) {
        printf("impossible\n");
    } else {
        printf("%d pieces\n", pieces);
    }
    return 0;
}
