# A growing array

How do you store numbers when nobody can say how many will come? With `realloc` you could make the array one longer each
time. It works, and with a million numbers it can get painfully slow. One small change makes it fast. You will find that
change inside nearly every program that keeps a list, including Python's lists and C++'s vectors.

## Length and room are two things

The trick is to ask for more room than you need right now. Then there are two numbers: how many elements are in use, and
how many would fit. They are called **count** and **capacity**.

```memory
{"areas": [
  {"name": "the list", "cells": [
    {"label": "data", "to": "heap"},
    {"label": "count", "value": "5"},
    {"label": "capacity", "value": "8"}]},
  {"name": "heap", "array": ["12", "7", "31", "40", "5", "", "", ""]}
]}
```

Adding a sixth number costs nothing but the store. Only when `count` has reached `capacity` is more room needed.

The three values belong together, so they go into a struct, together with functions that keep them right.

```c run
#include <stdio.h>
#include <stdlib.h>

// A list owns data. data has room for capacity numbers, and the first count
// of them are in use.
struct list {
    int *data;
    size_t count;
    size_t capacity;
};

// Adds value at the end. Returns 0 when there is no memory, and then the
// list is unchanged.
int list_push(struct list *l, int value) {
    if (l->count == l->capacity) {
        size_t bigger = l->capacity == 0 ? 4 : l->capacity * 2;
        int *data = realloc(l->data, bigger * sizeof *data);
        if (data == NULL) {
            return 0;
        }
        l->data = data;
        l->capacity = bigger;
    }
    l->data[l->count] = value;
    l->count++;
    return 1;
}

void list_free(struct list *l) {
    free(l->data);
    *l = (struct list){0};
}

int main(void) {
    struct list l = {0};
    for (int i = 0; i < 10; i++) {
        if (!list_push(&l, i * i)) {
            return 1;
        }
        printf("count %zu, capacity %zu\n", l.count, l.capacity);
    }
    printf("the last is %d\n", l.data[l.count - 1]);
    list_free(&l);
    return 0;
}
```

```output
count 1, capacity 4
count 2, capacity 4
count 3, capacity 4
count 4, capacity 4
count 5, capacity 8
count 6, capacity 8
count 7, capacity 8
count 8, capacity 8
count 9, capacity 16
count 10, capacity 16
the last is 81
```

The capacity changed only three times in ten calls. Some details deserve a second look.

- `struct list l = {0};` is an empty list: no data, no elements, no room. It needs no `malloc` until the first number
  comes.
- `realloc(NULL, size)` does the same as `malloc(size)`. So the first call needs no special case.
- An empty list has capacity 0, and twice 0 is still 0. That is why `?` and `:` pick 4 as the first capacity.
- The new pointer goes into a variable of its own first, for the reason you know: if there is no memory, the old piece
  is still ours.
- `(struct list){0}` in `list_free` is a whole struct written as a value. It puts the list back to empty, so the pointer
  does not dangle.

## Why double?

Each time the array moves, all elements have to be copied. Let us count these copies for two ways to grow. Predict the
numbers for 1000 elements before you run it.

```c run
#include <stdio.h>

long copies(long pushes, int doubling) {
    long capacity = 1;
    long copied = 0;
    for (long count = 0; count < pushes; count++) {
        if (count == capacity) {
            copied += count;
            capacity = doubling ? capacity * 2 : capacity + 1;
        }
    }
    return copied;
}

int main(void) {
    printf("%9s %14s %9s\n", "elements", "one more", "doubling");
    for (long n = 10; n <= 100000; n *= 10) {
        printf("%9ld %14ld %9ld\n", n, copies(n, 0), copies(n, 1));
    }
    return 0;
}
```

```output
 elements       one more  doubling
       10             45        15
      100           4950       127
     1000         499500      1023
    10000       49995000     16383
   100000     4999950000    131071
```

(`long` is a whole number like `int`, but on this computer it goes as far as `long long`. Its gap is `%ld`.)

With one more place each time, a hundred thousand elements need five billion copies. The work grows with the square, as
in the simple sorts. With doubling it is about 131 thousand. That is little more than one copy for each element.

Here is why. Doubling copies 1, then 2, then 4, then 8 elements, and so on. Each of these is as large as all the ones
before it together, plus one. So the total is less than twice the last one, and the last one is smaller than the number
of elements. Spread over all calls, one `list_push` costs less than two copies, however long the list gets.

People call this **amortised** constant time: a single call can be expensive, but the expensive ones are so rare that
the average stays small. If you must never wait for a long copy, for example while a sound is playing, the average does
not help you, and you make enough room beforehand.

The price is memory. In the worst case, right after growing, half of the room is empty. Some libraries grow by one and a
half instead of two. That wastes less and copies a little more. Any factor works. Adding a fixed amount does not.

## The address can change

`list_push` may move the data. So a pointer into the list is only good until the next push.

```c crash
#include <stdio.h>
#include <stdlib.h>

int main(void) {
    size_t capacity = 2;
    int *data = malloc(capacity * sizeof *data);
    if (data == NULL) {
        return 1;
    }
    data[0] = 5;
    data[1] = 6;
    int *first = &data[0];

    int *bigger = realloc(data, 100 * sizeof *data);
    if (bigger == NULL) {
        free(data);
        return 1;
    }
    printf("%d\n", *first);
    free(bigger);
    return 0;
}
```

```
ERROR: AddressSanitizer: heap-use-after-free on address 0x…
  #0 0x… in main main.c:19
freed by thread T0 here:
  #0 0x… in realloc ../../../../src/libsanitizer/asan/asan_malloc_linux.cpp:85
  #1 0x… in main main.c:14
```

The `realloc` on line 14 moved the elements and freed the old piece, and `first` still leads there. This would often
work without the sanitizer, whenever the piece can simply become longer. Keep **indexes** into a list that still grows.
Index 0 is the first element, wherever the data lives.

## Text grows the same way

Nothing here depends on `int`. A line of text whose length you do not know is a growing array of `char`. Read one
character at a time with `getchar`, push it, and at the end push the zero:

```c
int c;
while ((c = getchar()) != EOF && c != '\n') {
    // push c
}
```

`getchar` returns an `int` and not a `char`. It has to be able to say `EOF`, which means that the input is over, and
that must be different from every character. Its counterpart `putchar(c)` prints one.

## Remember

- Keep three values together: data, count, capacity.
- Grow when `count == capacity`, and multiply the capacity. Do not add to it.
- With doubling, a push costs less than two copies on average.
- After a push, old pointers into the list may dangle. Keep indexes.
