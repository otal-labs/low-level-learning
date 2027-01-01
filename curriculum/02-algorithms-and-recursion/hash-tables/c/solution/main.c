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
    unsigned h = 0;
    for (int i = 0; word[i] != '\0'; i++) {
        h = h * 31 + (unsigned char)word[i];
    }
    return h % BUCKETS;
}

void init(struct table *t) {
    t->used = 0;
    for (int i = 0; i < BUCKETS; i++) {
        t->buckets[i] = -1;
    }
}

// Counts the word: a known word once more, a new one for the first time.
void count_word(struct table *t, const char word[]) {
    unsigned bucket = hash(word);
    for (int at = t->buckets[bucket]; at != -1; at = t->entries[at].next) {
        if (strcmp(t->entries[at].word, word) == 0) {
            t->entries[at].count++;
            return;
        }
    }

    int added = t->used;
    t->used++;
    snprintf(t->entries[added].word, sizeof t->entries[added].word, "%s", word);
    t->entries[added].count = 1;
    t->entries[added].next = t->buckets[bucket];
    t->buckets[bucket] = added;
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
