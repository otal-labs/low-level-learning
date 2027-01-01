#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#define MAX 50

struct offer {
    char shop[20];
    int cents;
    int days;
};

int compare_ints(int a, int b) {
    if (a < b) {
        return -1;
    }
    if (a > b) {
        return 1;
    }
    return 0;
}

// Cheapest first. The same price: the quicker one first. That is the same too: by name.
int compare_offers(const void *left, const void *right) {
    const struct offer *a = left;
    const struct offer *b = right;
    if (a->cents != b->cents) {
        return compare_ints(a->cents, b->cents);
    }
    if (a->days != b->days) {
        return compare_ints(a->days, b->days);
    }
    return strcmp(a->shop, b->shop);
}

int main(void) {
    struct offer offers[MAX];
    int count = 0;
    while (count < MAX && scanf("%19s %d %d", offers[count].shop, &offers[count].cents,
                                &offers[count].days) == 3) {
        count++;
    }

    qsort(offers, (size_t)count, sizeof offers[0], compare_offers);

    for (int i = 0; i < count; i++) {
        printf("%s %d.%02d in %d days\n", offers[i].shop, offers[i].cents / 100, offers[i].cents % 100,
               offers[i].days);
    }
    return 0;
}
