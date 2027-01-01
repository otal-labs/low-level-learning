# The heap

You have to store the readings of a sensor, and only the user knows how many there are. So far you have written `int
readings[100];` and hoped. With 5 readings that wastes room, and with 101 the program fails. There is a second problem
too: a local array ends with its function. The **heap** solves both. It is the part of memory you ask for a piece at a
time, in any size, for as long as you want.

## Asking and giving back

```c run
#include <stdio.h>
#include <stdlib.h>

int main(void) {
    int n;
    if (scanf("%d", &n) != 1 || n < 1) {
        return 1;
    }
    int *readings = malloc(n * sizeof *readings);
    if (readings == NULL) {
        printf("no memory left\n");
        return 1;
    }
    for (int i = 0; i < n; i++) {
        readings[i] = i * 10;
    }
    printf("the last of %d is %d\n", n, readings[n - 1]);
    free(readings);
    return 0;
}
```

```input
5
```

```output
the last of 5 is 40
```

`malloc` comes from `<stdlib.h>`. It takes a number of **bytes** and returns the address of a piece of memory that is at
least that large. Nobody else gets that piece until you give it back.

`n * sizeof *readings` is the number of bytes: `n` elements, each as large as the thing `readings` points at. You could
write `sizeof(int)`, but then you would have to remember to change it when you change the type. This form cannot go
wrong that way.

`malloc` returns a `void *`, an address without a type. C turns it into an `int *` by itself. You need no cast.

It can also fail and return `NULL`. That is rare on a computer with a lot of memory, but the check costs three lines,
and without it the program stops at a confusing place later.

`free` gives the piece back. After that you must not touch it.

Notice that nothing here is an array to C. `readings` is a pointer. The brackets still work, because `readings[i]` means
`*(readings + i)`, as you know from the last lessons. But `sizeof readings` is the size of a pointer. You have to
remember `n` yourself.

## Two kinds of memory in one picture

```memory
{"areas": [
  {"name": "stack, frame of `main`", "cells": [{"label": "n", "value": "5"}, {"label": "readings", "to": "heap"}], "note": "lives until `main` returns"},
  {"name": "heap", "array": ["0", "10", "20", "30", "40"], "note": "lives until `free(readings)`"}
]}
```

The pointer is a small local variable on the stack. What it points at is on the heap. Those two have different
lifetimes, and most mistakes with the heap come from mixing them up. When a function returns, its pointer goes away. The
piece on the heap does not notice.

This is what you missed in the last lesson. A function may make something on the heap and return its address:

```c run
#include <stdio.h>
#include <stdlib.h>

int *countdown(int from) {
    int *list = malloc((from + 1) * sizeof *list);
    if (list == NULL) {
        return NULL;
    }
    for (int i = 0; i <= from; i++) {
        list[i] = from - i;
    }
    return list;
}

int main(void) {
    int *list = countdown(3);
    if (list == NULL) {
        return 1;
    }
    printf("%d %d %d %d\n", list[0], list[1], list[2], list[3]);
    free(list);
    return 0;
}
```

```output
3 2 1 0
```

`countdown` asked for the memory, and `main` gave it back. There is exactly one `free` for each successful `malloc`, but
they do not have to be in the same function. Who has to do it is a question of agreement, and gets a lesson of its own.

## What if you forget?

Take the `free` out:

```c crash mac=run
#include <stdio.h>
#include <stdlib.h>

int main(void) {
    int *list = malloc(100 * sizeof *list);
    if (list == NULL) {
        return 1;
    }
    list[0] = 7;
    printf("%d\n", list[0]);
    list = NULL;
    return 0;
}
```

The program prints 7 and reaches its end. Then the sanitizer looks at what was never given back:

```
ERROR: LeakSanitizer: detected memory leaks
Direct leak of 400 byte(s) in 1 object(s) allocated from:
  #0 0x… in malloc ../../../../src/libsanitizer/asan/asan_malloc_linux.cpp:69
  #1 0x… in main main.c:5
```

<!-- mac: this program ends without a report. Apple's compiler does not look for memory that was never freed, and a check that passes does not mean that all of it was. -->

That is a **leak**. When a program ends, the system takes all of its memory back, so a small leak in a short program
harms nobody. In a program that runs for weeks and leaks a little with each request, it eats the computer. The report
shows the line of the `malloc`, not the place where the `free` is missing. Nobody but you can know where that should be.

## The memory is not empty

`malloc` does not clean up. The new piece contains whatever was there before. Store into it before you read it, or ask
`calloc` instead, which sets every byte to zero:

```c run
#include <stdio.h>
#include <stdlib.h>

int main(void) {
    int *votes = calloc(4, sizeof *votes);
    if (votes == NULL) {
        return 1;
    }
    votes[2]++;
    printf("%d %d %d %d\n", votes[0], votes[1], votes[2], votes[3]);
    free(votes);
    return 0;
}
```

```output
0 0 1 0
```

## Changing the size

`realloc` takes a piece from `malloc` and gives you one with another size. The old contents are kept.

```c run
#include <stdio.h>
#include <stdlib.h>

int main(void) {
    int *seats = malloc(2 * sizeof *seats);
    if (seats == NULL) {
        return 1;
    }
    seats[0] = 11;
    seats[1] = 12;

    int *more = realloc(seats, 3 * sizeof *seats);
    if (more == NULL) {
        free(seats);
        return 1;
    }
    seats = more;
    seats[2] = 13;
    printf("%d %d %d\n", seats[0], seats[1], seats[2]);
    free(seats);
    return 0;
}
```

```output
11 12 13
```

If there is room behind the old piece, it may simply become longer. If not, `realloc` finds a bigger place, copies
everything, and frees the old piece. You cannot know which happened, so treat the old address as gone and use only the
new one.

Why the extra variable `more`? When `realloc` fails it returns `NULL`, and the old piece is still yours. With `seats =
realloc(seats, ...)` you would have overwritten your only pointer to it. The data would still be there, and you could
never reach it or free it again.

## Remember

- `malloc(n * sizeof *p)` gives you room for `n` elements, or `NULL`. Check it.
- Memory on the heap lives until `free`, no matter which function has returned.
- One `free` for each `malloc`. Too few is a leak.
- New memory has rubbish in it. `calloc` gives zeros.
- Put the result of `realloc` in a new pointer first, check it, then replace the old one.
