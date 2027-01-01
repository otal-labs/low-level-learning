#include <stdio.h>
#include <string.h>

#include "stock.h"

static void report(int shelf, int pieces) {
    if (pieces < 0) {
        printf("no\n");
    } else {
        printf("shelf %d has %d\n", shelf, pieces);
    }
}

int main(void) {
    char command[8];
    while (scanf("%7s", command) == 1) {
        int shelf, count;
        if (strcmp(command, "total") == 0) {
            printf("%d pieces\n", stock_total());
        } else if (scanf("%d %d", &shelf, &count) != 2) {
            return 1;
        } else if (strcmp(command, "put") == 0) {
            report(shelf, stock_put(shelf, count));
        } else if (strcmp(command, "take") == 0) {
            report(shelf, stock_take(shelf, count));
        }
    }
    return 0;
}
