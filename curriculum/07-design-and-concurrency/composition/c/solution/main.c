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

int hourly_price(const tariff *t, int minutes) {
    return (minutes + 59) / 60 * t->number;
}

int capped_price(const tariff *t, int minutes) {
    int price = t->inner->price(t->inner, minutes);
    return price < t->number ? price : t->number;
}

int free_price(const tariff *t, int minutes) {
    return minutes <= t->number ? 0 : t->inner->price(t->inner, minutes - t->number);
}

enum { MAX_TARIFFS = 16 };

// The tariffs of the program. They refer to each other, so they stay where they are.
typedef struct {
    tariff items[MAX_TARIFFS];
    int count;
} tariffs;

static const struct {
    const char *name;
    int (*price)(const tariff *t, int minutes);
    int has_inner;
} kinds[] = {
    {"flat", flat_price, 0},
    {"hourly", hourly_price, 0},
    {"capped", capped_price, 1},
    {"free", free_price, 1},
};

// Reads one tariff, together with the one inside it, and returns it. NULL if it makes no sense.
const tariff *read_tariff(tariffs *all) {
    char kind[8];
    int number = 0;
    if (all->count == MAX_TARIFFS || scanf("%7s %d", kind, &number) != 2) {
        return NULL;
    }
    tariff *t = &all->items[all->count++];
    t->number = number;
    for (size_t i = 0; i < sizeof kinds / sizeof kinds[0]; i++) {
        if (strcmp(kind, kinds[i].name) == 0) {
            t->price = kinds[i].price;
            if (kinds[i].has_inner) {
                t->inner = read_tariff(all);
                if (t->inner == NULL) {
                    return NULL;
                }
            }
            return t;
        }
    }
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
