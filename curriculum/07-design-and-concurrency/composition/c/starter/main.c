#include <stdio.h>
#include <string.h>

// A way to work out a price in cents from the minutes somebody has parked.
typedef struct tariff tariff;
struct tariff {
    int (*price)(const tariff *t, int minutes);
    int number;             // what it means depends on the kind
    const tariff *inner;    // for tariffs around another one
};

int flat_price(const tariff *t, int minutes) {
    (void)minutes;
    return t->number;
}

// TODO: hourly, capped and free. The last two ask t->inner->price(t->inner, ...).

enum { MAX_TARIFFS = 16 };

// The tariffs of the program. They refer to each other, so they stay where they are.
typedef struct {
    tariff items[MAX_TARIFFS];
    int count;
} tariffs;

// Reads one tariff, together with the one inside it, and returns it. NULL if it makes no sense.
const tariff *read_tariff(tariffs *all) {
    char kind[8];
    int number = 0;
    if (all->count == MAX_TARIFFS || scanf("%7s %d", kind, &number) != 2) {
        return NULL;
    }
    tariff *t = &all->items[all->count++];
    t->number = number;
    if (strcmp(kind, "flat") == 0) {
        t->price = flat_price;
        return t;
    }
    // TODO: the other kinds. For capped and free, read the inner tariff with read_tariff.
    return NULL;
}

int main(void) {
    tariffs all = {0};
    const tariff *t = read_tariff(&all);
    if (t == NULL) {
        printf("no such tariff\n");
        return 0;
    }
    int minutes = 0;
    while (scanf("%d", &minutes) == 1) {
        printf("%d min: %d\n", minutes, t->price(t, minutes));
    }
    return 0;
}
