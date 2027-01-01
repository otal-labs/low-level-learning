#include "tally.h"

#include <stdlib.h>
#include <string.h>

struct entry {
    char *word;
    int count;
};

struct tally {
    struct entry *entries;
    size_t size;
    size_t capacity;
};

// find returns the entry of word, or NULL.
static struct entry *find(const tally *t, const char *word) {
    for (size_t i = 0; i < t->size; i++) {
        if (strcmp(t->entries[i].word, word) == 0) {
            return &t->entries[i];
        }
    }
    return NULL;
}

tally *tally_create(void) {
    return calloc(1, sizeof(tally));
}

void tally_destroy(tally *t) {
    if (t == NULL) {
        return;
    }
    for (size_t i = 0; i < t->size; i++) {
        free(t->entries[i].word);
    }
    free(t->entries);
    free(t);
}

int tally_add(tally *t, const char *word) {
    struct entry *known = find(t, word);
    if (known != NULL) {
        known->count++;
        return 1;
    }
    if (t->size == t->capacity) {
        size_t bigger = t->capacity == 0 ? 8 : t->capacity * 2;
        struct entry *entries = realloc(t->entries, bigger * sizeof *entries);
        if (entries == NULL) {
            return 0;
        }
        t->entries = entries;
        t->capacity = bigger;
    }
    char *copy = strdup(word);
    if (copy == NULL) {
        return 0;
    }
    t->entries[t->size] = (struct entry){copy, 1};
    t->size++;
    return 1;
}

int tally_count(const tally *t, const char *word) {
    const struct entry *known = find(t, word);
    return known == NULL ? 0 : known->count;
}

size_t tally_size(const tally *t) {
    return t->size;
}

const char *tally_most(const tally *t) {
    const struct entry *most = NULL;
    for (size_t i = 0; i < t->size; i++) {
        if (most == NULL || t->entries[i].count > most->count) {
            most = &t->entries[i];
        }
    }
    return most == NULL ? NULL : most->word;
}
