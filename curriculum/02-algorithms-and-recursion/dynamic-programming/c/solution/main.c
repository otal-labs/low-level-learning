#include <stdio.h>

#define MAX_LENGTH 10000
#define MAX_KINDS 20

// The fewest pieces that add up to exactly length, or -1 if it cannot be done.
int fewest_pieces(int length, const int kinds[], int kind_count) {
    const int impossible = MAX_LENGTH + 1;
    int best[MAX_LENGTH + 1];
    best[0] = 0;
    for (int part = 1; part <= length; part++) {
        best[part] = impossible;
        for (int i = 0; i < kind_count; i++) {
            if (kinds[i] <= part && best[part - kinds[i]] + 1 < best[part]) {
                best[part] = best[part - kinds[i]] + 1;
            }
        }
    }
    return best[length] == impossible ? -1 : best[length];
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
