#include <stdio.h>
#include <string.h>

#define BUCKETS 256
#define MAX 1000

struct entry {
    char word[20];
    int count;
    int next;
};

struct table {
    struct entry entries[MAX];
    int used;
    int buckets[BUCKETS];
};

unsigned hash(const char word[]) {
    // TODO
    return (unsigned char)word[0] % BUCKETS;
}

void init(struct table *t) {
    t->used = 0;
    // TODO: what does an empty bucket look like?
}

// Counts the word: a known word once more, a new one for the first time.
void count_word(struct table *t, const char word[]) {
    // TODO: look in the right bucket first
    snprintf(t->entries[t->used].word, sizeof t->entries[t->used].word, "%s", word);
    t->entries[t->used].count = 1;
    t->used++;
}

int main(void) {
    struct table words;
    init(&words);
    char word[20];
    while (words.used < MAX && scanf("%19s", word) == 1) {
        count_word(&words, word);
    }

    for (int i = 0; i < words.used; i++) {
        if (words.entries[i].count > 1) {
            printf("%s %d\n", words.entries[i].word, words.entries[i].count);
        }
    }
    printf("%d different words\n", words.used);
    return 0;
}
