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
    return it.quantity * it.price;
}

enum level level_of(struct item it) {
    if (it.quantity == 0) {
        return EMPTY;
    }
    if (it.quantity < 10) {
        return LOW;
    }
    return FINE;
}

void print_level(enum level l) {
    switch (l) {
    case EMPTY:
        printf("empty\n");
        break;
    case LOW:
        printf("low\n");
        break;
    case FINE:
        printf("fine\n");
        break;
    }
}

int main(void) {
    struct item items[MAX_ITEMS];
    int count = 0;
    while (count < MAX_ITEMS && scanf("%19s %d %lf", items[count].name, &items[count].quantity,
                                      &items[count].price) == 3) {
        count++;
    }
    if (count == 0) {
        printf("No items\n");
        return 0;
    }

    int best = 0;
    for (int i = 0; i < count; i++) {
        printf("%s %.2f ", items[i].name, worth(items[i]));
        print_level(level_of(items[i]));
        if (worth(items[i]) > worth(items[best])) {
            best = i;
        }
    }
    printf("Most valuable: %s\n", items[best].name);
    return 0;
}
