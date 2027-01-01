#include <stdio.h>

#define MAX 50

struct jumper {
    char name[20];
    int cm;
};

// Sorts by height, the highest first. Equal heights keep their order.
void sort(struct jumper jumpers[], int count) {
    // TODO: insertion sort
    (void)jumpers;
    (void)count;
}

int main(void) {
    struct jumper jumpers[MAX];
    int count = 0;
    while (count < MAX && scanf("%19s %d", jumpers[count].name, &jumpers[count].cm) == 2) {
        count++;
    }

    sort(jumpers, count);

    // TODO: print the place, too. Equal heights share a place.
    for (int i = 0; i < count; i++) {
        printf("%s %d\n", jumpers[i].name, jumpers[i].cm);
    }
    return 0;
}
