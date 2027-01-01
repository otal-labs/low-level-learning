#include <stdio.h>

#define MAX_ITEMS 50

enum level {
    EMPTY,
    LOW,
    FINE
};

struct item {
    char name[20];
    int quantity;
    double price;
};

double worth(struct item it) {
    // TODO: what all pieces of this item cost together
    return it.price;
}

enum level level_of(struct item it) {
    // TODO
    return it.quantity == 0 ? EMPTY : FINE;
}

void print_level(enum level l) {
    // TODO: print the word for the level
    printf("%d\n", l);
}

int main(void) {
    struct item items[MAX_ITEMS] = {0};
    int count = 0;

    // TODO: read the items

    // TODO: print one line for each item, then the last line
    printf("%d %.2f ", count, worth(items[0]));
    print_level(level_of(items[0]));
    return 0;
}
