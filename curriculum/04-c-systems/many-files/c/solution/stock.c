#include "stock.h"

static int pieces[STOCK_SHELVES];

static int is_valid(int shelf, int count) {
    return shelf >= 0 && shelf < STOCK_SHELVES && count >= 0;
}

int stock_put(int shelf, int count) {
    if (!is_valid(shelf, count)) {
        return -1;
    }
    pieces[shelf] += count;
    return pieces[shelf];
}

int stock_take(int shelf, int count) {
    if (!is_valid(shelf, count) || count > pieces[shelf]) {
        return -1;
    }
    pieces[shelf] -= count;
    return pieces[shelf];
}

int stock_total(void) {
    int total = 0;
    for (int i = 0; i < STOCK_SHELVES; i++) {
        total += pieces[i];
    }
    return total;
}
