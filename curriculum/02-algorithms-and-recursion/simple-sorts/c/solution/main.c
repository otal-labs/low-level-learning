#include <stdio.h>

#define MAX 50

struct jumper {
    char name[20];
    int cm;
};

// Sorts by height, the highest first. Equal heights keep their order.
void sort(struct jumper jumpers[], int count) {
    for (int i = 1; i < count; i++) {
        struct jumper current = jumpers[i];
        int gap = i;
        while (gap > 0 && jumpers[gap - 1].cm < current.cm) {
            jumpers[gap] = jumpers[gap - 1];
            gap--;
        }
        jumpers[gap] = current;
    }
}

int main(void) {
    struct jumper jumpers[MAX];
    int count = 0;
    while (count < MAX && scanf("%19s %d", jumpers[count].name, &jumpers[count].cm) == 2) {
        count++;
    }

    sort(jumpers, count);

    int place = 1;
    for (int i = 0; i < count; i++) {
        if (i > 0 && jumpers[i].cm < jumpers[i - 1].cm) {
            place = i + 1;
        }
        printf("%d. %s %d\n", place, jumpers[i].name, jumpers[i].cm);
    }
    return 0;
}
