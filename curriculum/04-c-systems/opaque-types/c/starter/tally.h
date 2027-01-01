#ifndef TALLY_H
#define TALLY_H

#include <stddef.h>

// A tally counts how often it has seen each word.
typedef struct tally tally;

// Makes an empty tally. The caller ends it with tally_destroy. NULL when there is no memory.
tally *tally_create(void);

// Gives back everything. NULL is allowed and does nothing.
void tally_destroy(tally *t);

// Counts word once more. The tally keeps its own copy. Returns 0 when there is no memory.
int tally_add(tally *t, const char *word);

// Returns how often word was added, 0 when never.
int tally_count(const tally *t, const char *word);

// Returns how many different words there are.
size_t tally_size(const tally *t);

// Returns the most frequent word, the first of them when there are several, or NULL when there is none. It belongs to
// the tally.
const char *tally_most(const tally *t);

#endif
