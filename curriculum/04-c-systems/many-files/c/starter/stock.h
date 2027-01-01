#ifndef STOCK_H
#define STOCK_H

// The shelves have the numbers 0 to STOCK_SHELVES - 1.
#define STOCK_SHELVES 10

// Puts count pieces on a shelf and returns how many are on it now. When the shelf does not exist or count is negative,
// it changes nothing and returns -1.
int stock_put(int shelf, int count);

// Takes count pieces from a shelf and returns how many are left on it. When the shelf does not exist, count is negative
// or there are not enough pieces, it changes nothing and returns -1.
int stock_take(int shelf, int count);

// Returns how many pieces there are on all shelves together.
int stock_total(void);

#endif
