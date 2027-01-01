# An arena

A program reads an order with two hundred lines. For each line it makes a struct, a copy of the name and a copy of the
address. That is six hundred calls of `malloc`. When the order is done, all of it has to go, so there are six hundred
calls of `free`, each of which you can forget. Yet all these pieces begin at about the same time and end at exactly the
same time. Can they not share one `free`?

They can. The tool is called an **arena**, and it takes about ten lines.

## Slices of one block

Ask for one large block. Keep a number that says how much of it is used. To hand out a piece, return the address where
the free part begins, and move the number forward.

```memory
{"areas": [
  {"name": "the arena", "cells": [
    {"label": "data", "to": "block"},
    {"label": "used", "value": "32"},
    {"label": "size", "value": "64"}]},
  {"name": "block", "row": true, "cells": [
    {"value": "piece 1", "bytes": 16},
    {"value": "piece 2", "bytes": 16},
    {"value": "free", "bytes": 32, "free": true}], "note": "The next piece begins at byte `used`."}
]}
```

This is the first try. It has a flaw, and you know everything you need to find it. Look for it before you read the
report.

```c crash
#include <stdio.h>
#include <stdlib.h>

struct arena {
    unsigned char *data;
    size_t size;
    size_t used;
};

void *arena_take(struct arena *a, size_t size) {
    void *piece = a->data + a->used;
    a->used += size;
    return piece;
}

int main(void) {
    struct arena a = {malloc(100), 100, 0};
    if (a.data == NULL) {
        return 1;
    }
    char *letter = arena_take(&a, sizeof *letter);
    int *number = arena_take(&a, sizeof *number);
    *letter = 'x';
    *number = 42;
    printf("%c %d\n", *letter, *number);
    free(a.data);
    return 0;
}
```

```
main.c:24:13: runtime error: store to misaligned address 0x… for type 'int', which requires 4 byte alignment
```

The letter took one byte, so the number got the address right behind it. That address is odd, and an `int` needs a
multiple of 4. (A **store** is a write to memory.) There is a second flaw that this run does not show: the function
never looks whether the block is full.

## The real thing

The caller has to say which alignment it needs. Then the arena does what the compiler does in a struct: it goes forward
to the next address that fits.

```c run
#include <stdio.h>
#include <stdlib.h>

struct arena {
    unsigned char *data;
    size_t size;
    size_t used;
};

// Returns size bytes at a multiple of align, or NULL when the arena is
// full.
void *arena_take(struct arena *a, size_t size, size_t align) {
    size_t over = a->used % align;
    size_t start = over == 0 ? a->used : a->used + align - over;
    if (start > a->size || size > a->size - start) {
        return NULL;
    }
    a->used = start + size;
    return a->data + start;
}

int main(void) {
    struct arena a = {malloc(100), 100, 0};
    if (a.data == NULL) {
        return 1;
    }
    char *letter = arena_take(&a, sizeof *letter, _Alignof(char));
    int *number = arena_take(&a, sizeof *number, _Alignof(int));
    *letter = 'x';
    *number = 42;
    printf("%c %d, %zu bytes used\n", *letter, *number, a.used);
    void *big = arena_take(&a, 93, 1);
    printf("93 more: %s\n", big == NULL ? "no" : "yes");
    free(a.data);
    return 0;
}
```

```output
x 42, 8 bytes used
93 more: no
```

One byte for the letter, three of padding, four for the number: 8 bytes. From there 92 are left, so 93 do not fit.

The function counts from the beginning of the block and not from address 0. That is enough, because the block comes from
`malloc` and so begins at an address that fits every ordinary type.

Why does the test say `size > a->size - start` and not `start + size > a->size`? They mean the same as long as the
numbers are small. But `size_t` has a largest value, and a sum that goes past it begins again at zero. A gigantic `size`
would then look as if it fitted. The subtraction cannot go wrong, because the first half of the condition has made sure
that `start` is not too large.

## Freeing everything

Giving back a single piece is not possible, and not wanted. There are two ways to give back all of them. `free(a.data)`
ends the arena. Or set `used` to 0, and the same block serves the next order:

```c run
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

struct arena {
    unsigned char *data;
    size_t size;
    size_t used;
};

struct line {
    const char *name;
    struct line *next;
};

void *arena_take(struct arena *a, size_t size, size_t align) {
    size_t over = a->used % align;
    size_t start = over == 0 ? a->used : a->used + align - over;
    if (start > a->size || size > a->size - start) {
        return NULL;
    }
    a->used = start + size;
    return a->data + start;
}

// Adds a line with a copy of name in front of list. NULL when the arena is
// full.
struct line *add_line(struct arena *a, struct line *list,
        const char *name) {
    struct line *l = arena_take(a, sizeof *l, _Alignof(struct line));
    char *copy = arena_take(a, strlen(name) + 1, 1);
    if (l == NULL || copy == NULL) {
        return NULL;
    }
    strcpy(copy, name);
    l->name = copy;
    l->next = list;
    return l;
}

int main(void) {
    struct arena a = {malloc(4096), 4096, 0};
    if (a.data == NULL) {
        return 1;
    }
    const char *names[] = {"nails", "glue", "rope"};
    for (int order = 1; order <= 2; order++) {
        struct line *list = NULL;
        for (int i = 0; i < 3; i++) {
            list = add_line(&a, list, names[i]);
            if (list == NULL) {
                free(a.data);
                return 1;
            }
        }
        printf("order %d:", order);
        for (struct line *l = list; l != NULL; l = l->next) {
            printf(" %s", l->name);
        }
        printf("\n");
        a.used = 0;
    }
    free(a.data);
    return 0;
}
```

```output
order 1: rope glue nails
order 2: rope glue nails
```

Look at what is missing. No loop walks through the list to free it. `add_line` can give up in the middle without
cleaning up, because what it already took goes away with the rest. And `arena_take` is much faster than `malloc`, which
has to search for a piece that fits and keep notes about it.

In terms of ownership: the arena owns everything, and all pointers into it are borrowed.

## What you give up

The pieces end together. One of them cannot live longer than the others. And here is what happens to an address you keep
after a reset:

```c run
#include <stdio.h>
#include <string.h>

int main(void) {
    _Alignas(int) unsigned char block[16];
    size_t used = 0;

    char *old = (char *)block + used;
    used += 6;
    strcpy(old, "nails");

    used = 0;
    char *new = (char *)block + used;
    used += 5;
    strcpy(new, "rope");

    printf("%s\n", old);
    return 0;
}
```

```output
rope
```

This is a use after free, and no sanitizer says a word. To the sanitizer the block is one piece of memory, and it is
still allocated. It does not know about your slices. An overflow from one slice into the next goes unnoticed too. You
take over the work of the allocator, and with it the responsibility. So keep arenas for groups of things with a clear
common end: one request, one file, one frame of a game.

If you want to go further, Ginger Bill's articles about memory allocators, which the optional tracks link to, build
several other kinds.

## Remember

- An arena is a block, its size, and how much is used. Taking a piece moves one number.
- Go forward to a multiple of the alignment first, then check whether it fits.
- Compare with `size > a->size - start`, so that a huge size cannot fool the sum.
- Everything ends at once: `used = 0`, or free the block.
- The sanitizer cannot see mistakes between slices.
