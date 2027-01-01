#include <stdio.h>

#include "tally.h"

int main(void) {
    tally *t = tally_create();
    if (t == NULL) {
        return 1;
    }
    char word[50];
    while (scanf("%49s", word) == 1) {
        if (!tally_add(t, word)) {
            tally_destroy(t);
            return 1;
        }
    }
    printf("%zu different\n", tally_size(t));
    const char *most = tally_most(t);
    if (most != NULL) {
        printf("most: %s %d\n", most, tally_count(t, most));
    }
    printf("the: %d\n", tally_count(t, "the"));
    tally_destroy(t);
    return 0;
}
