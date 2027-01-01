# Hash tables

A coat check gives you a number. When you come back, nobody searches the rack: number 47 hangs on hook 47. An array is
quick for the same reason. If you know the index, you are there in one step. But your keys are often not numbers. They
are names, words, part codes. A **hash table** calculates a number out of the word itself, and uses it as the hook.

## From a word to a number

The function that does this is called a **hash function**. It has to give the same number for the same word every time,
and it should spread different words well. A first try: take the first letter.

```c run
#include <stdio.h>

#define BUCKETS 8

int first_letter(const char word[]) {
    return word[0] % BUCKETS;
}

unsigned hash(const char word[]) {
    unsigned h = 0;
    for (int i = 0; word[i] != '\0'; i++) {
        h = h * 31 + (unsigned char)word[i];
    }
    return h % BUCKETS;
}

int main(void) {
    char words[6][10] = {"salt", "sugar", "soup", "sage", "sesame",
        "saffron"};
    for (int i = 0; i < 6; i++) {
        printf("%-8s %d %u\n", words[i], first_letter(words[i]),
            hash(words[i]));
    }
    return 0;
}
```

```output
salt     3 6
sugar    3 6
soup     3 7
sage     3 4
sesame   3 0
saffron  3 3
```

(`char words[6][10]` is an array of six strings with ten boxes each. `words[i]` is one of them.)

The first number shows that everything in this kitchen lands on hook 3. The second function uses all letters, and their
order as well: multiply what you have by 31 and add the next letter. Any odd number of about that size works. In the end
`%` brings the big number into the range of the hooks, 0 to 7.

## Why `unsigned`

With a long word that number becomes huge. Try it with an `int`:

```c crash
#include <stdio.h>

int hash(const char word[]) {
    int h = 0;
    for (int i = 0; word[i] != '\0'; i++) {
        h = h * 31 + word[i];
    }
    return h % 8;
}

int main(void) {
    printf("%d\n", hash("tea"));
    printf("%d\n", hash("mushroom"));
    return 0;
}
```

```
main.c:6:15: runtime error: signed integer overflow: 104263189 * 31 cannot be represented in type 'int'
```

For an `int`, overflow is an error. **unsigned** is a whole number without a minus sign, from 0 to about four billion,
and here the language makes a promise: if the result does not fit, it goes on at 0, like a car's odometer. For a hash
that is fine, since any number will do as long as it is always the same. `%u` prints it.

## Two words, one hook

There are 8 hooks and any number of words. So two different words will get the same hook sooner or later. This is called
a **collision**, and it is not a mistake. It is normal, and the table has to live with it.

The usual answer: a hook holds not one coat but a short list of them. You know lists. Every hook, called a **bucket**,
stores the index of the first entry, and every entry says who comes next.

```memory
{"areas": [
  {"name": "buckets", "cells": [
    {"label": "5", "value": "-1"},
    {"label": "6", "value": "1", "to": "entries[1]"},
    {"label": "7", "value": "2", "to": "entries[2]"}]},
  {"name": "entries", "cells": [
    {"label": "0", "value": "salt, next -1"},
    {"label": "1", "value": "sugar, next 0", "to": "entries[0]"},
    {"label": "2", "value": "soup, next -1"}]}
]}
```

To find a word: calculate its bucket, walk that short list, and compare. Words in other buckets are never looked at.

```c run
#include <stdio.h>
#include <string.h>

#define BUCKETS 8
#define MAX 100

struct entry {
    char word[20];
    int price;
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

int find(const struct table *t, const char word[]) {
    for (int at = t->buckets[hash(word)]; at != -1;
            at = t->entries[at].next) {
        if (strcmp(t->entries[at].word, word) == 0) {
            return at;
        }
    }
    return -1;
}

void put(struct table *t, const char word[], int price) {
    int at = find(t, word);
    if (at == -1) {
        at = t->used;
        t->used++;
        struct entry *e = &t->entries[at];
        snprintf(e->word, sizeof e->word, "%s", word);
        unsigned bucket = hash(word);
        t->entries[at].next = t->buckets[bucket];
        t->buckets[bucket] = at;
    }
    t->entries[at].price = price;
}

int main(void) {
    struct table menu;
    init(&menu);
    put(&menu, "soup", 6);
    put(&menu, "salad", 9);
    put(&menu, "bread", 2);
    put(&menu, "soup", 7);

    printf("soup costs %d\n", menu.entries[find(&menu, "soup")].price);
    printf("pizza: %d\n", find(&menu, "pizza"));
    printf("%d dishes\n", menu.used);
    return 0;
}
```

```output
soup costs 7
pizza: -1
3 dishes
```

`put` does two jobs. If the word is there already, it gets the new price. If not, a new entry goes to the front of its
bucket, which costs two notes, as you saw with the linked list. The word itself is stored in the entry. It has to be,
because the hash alone cannot tell "salt" from another word in the same bucket.

Note `init`: an empty bucket is -1 and not 0. An array of zeros would claim that every bucket begins with entry 0.

## How full is too full?

With 8 buckets and 8 words, each list has about one entry, and finding costs one or two steps. With 8 buckets and
8000 words, each list has about 1000. That is linear search again, only divided by 8. So the number of buckets has
to **grow** with the number of entries.

A good rule: when there are as many entries as buckets, double the buckets. Every word then needs a new bucket, because
`% 8` has become `% 16`. The entries stay where they are. Only the notes are written anew:

```c
void rebuild(struct table *t, int bucket_count) {
    t->bucket_count = bucket_count;
    for (int i = 0; i < bucket_count; i++) {
        t->buckets[i] = -1;
    }
    for (int at = 0; at < t->used; at++) {
        unsigned code = hash(t->entries[at].word);
        unsigned bucket = code % (unsigned)bucket_count;
        t->entries[at].next = t->buckets[bucket];
        t->buckets[bucket] = at;
    }
}
```

One rebuild costs O(n). But it happens at 8, 16, 32 and so on, less and less often. Spread over all the words, it is a
small constant cost for each. So finding, adding and removing all take O(1) on average.

On average, because there is no promise. If all words land in one bucket, it is O(n). With a decent hash function that
does not happen by accident.

## What it cannot do

Walk through the buckets, and the words come out in an order that means nothing. Ask for the smallest, for all words
between "ka" and "ke", or for a sorted list, and a hash table is no help. For that you need the structure of the next
lesson.

It answers one question, and nearly nothing beats it: **is this key there, and what belongs to it?** That question is
everywhere: user names, words in a dictionary, pages you have visited.

## Remember

- A hash function turns a key into a number, always the same one, spread as evenly as possible.
- `% bucket_count` turns that number into an index. Use `unsigned`, because it may overflow.
- Collisions are normal. Each bucket is a short linked list, and you compare the keys themselves.
- Double the buckets when the table gets full, and put every entry into its new bucket.
- O(1) on average for find and add, but no order.
