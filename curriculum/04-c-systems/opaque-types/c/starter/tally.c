#include "tally.h"

#include <stdlib.h>
#include <string.h>

struct tally {
    // TODO: what does a tally have to know?
    size_t size;
};

tally *tally_create(void) {
    return calloc(1, sizeof(tally));
}

void tally_destroy(tally *t) {
    // TODO: and everything else that it owns
    free(t);
}

int tally_add(tally *t, const char *word) {
    // TODO
    (void)t;
    (void)word;
    return 1;
}

int tally_count(const tally *t, const char *word) {
    // TODO
    (void)t;
    (void)word;
    return 0;
}

size_t tally_size(const tally *t) {
    return t->size;
}

const char *tally_most(const tally *t) {
    // TODO
    (void)t;
    return NULL;
}
