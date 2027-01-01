# Pointers and arrays

You have written functions that take an array, and each time you also had to hand over its length. Why can C not work
out the length by itself? Here is an attempt. `count` divides the size of the whole array by the size of one element,
and `main` does the same. Predict the two numbers it prints.

```c crash
#include <assert.h>
#include <stdio.h>

int count(int values[]) {
    return sizeof values / sizeof values[0];
}

int main(void) {
    int rain[6] = {4, 0, 7, 1, 0, 3};
    int here = sizeof rain / sizeof rain[0];
    printf("%d in main, %d in count\n", here, count(rain));
    assert(count(rain) == here);
    return 0;
}
```

It prints `6 in main, 2 in count`, and then the `assert` stops it. In `main`, `rain` is six `int`s of four bytes. In
`count`, `sizeof` says 8 bytes, and it would say so for an array of any length. The compiler says what `values` really
is:

```
main.c:5:19: warning: 'sizeof' on array function parameter 'values' will return size of 'int *' [-Wsizeof-array-argument]
```

## An array becomes the address of its first element

`int *` is a pointer. An array is too big to copy for each call, so C does not copy it. When you use an array's name as
a value, you get the address of its first element. People say the array **decays** to a pointer. The length is not part
of an address, and so it is lost.

That means these two lines declare exactly the same function:

```c
int count(int values[]);
int count(int *values);
```

The brackets in a parameter are only a hint for the reader. And because the function has an address, it works on the
caller's array and not on a copy. You have relied on that whenever a function sorted an array for you.

## Adding to a pointer

If `p` holds the address of an `int`, what is `p + 1`? Not the next byte. It is the address of the next `int`.

```c run
#include <stdio.h>

int main(void) {
    int rain[6] = {4, 0, 7, 1, 0, 3};
    int *p = rain;
    printf("%d %d %d\n", *p, *(p + 2), rain[2]);
    printf("%d elements, %d bytes\n", (int)(&rain[2] - p),
        (int)((char *)&rain[2] - (char *)p));
    return 0;
}
```

```output
4 7 7
2 elements, 8 bytes
```

The pointer's type decides the size of a step. For an `int *` it is 4 bytes, for a `double *` it is 8, for a `char *` it
is 1. Subtracting two pointers works the other way round and tells you how many elements lie between them. The second
half of the line looks at the same two addresses as `char *`, and so it counts bytes.

```memory
{"areas": [
  {"name": "`rain`", "row": true, "cells": [
    {"label": "rain", "value": "4"},
    {"label": "rain + 1", "value": "0"},
    {"label": "rain + 2", "value": "7"},
    {"label": "rain + 3", "value": "1"},
    {"label": "rain + 4", "value": "0"},
    {"label": "rain + 5", "value": "3"},
    {"label": "rain + 6", "outside": true}], "note": "`rain + 6` is the place behind the last element. Nothing of yours is there."}
]}
```

Now the brackets have an explanation. `rain[2]` means `*(rain + 2)`: start at the address, go two elements further, and
take what is there. That is why indexes begin with zero. An index is a distance, and the first element has none.

## Walking with two pointers

A piece of an array can be described by two addresses: where it begins, and where it ends. The end is the address **one
past** the last element. In the drawing, that is `rain + 6`.

```c run
#include <stdio.h>

int sum(const int *begin, const int *end) {
    int total = 0;
    for (const int *p = begin; p != end; p++) {
        total += *p;
    }
    return total;
}

int main(void) {
    int rain[6] = {4, 0, 7, 1, 0, 3};
    printf("all days    %d\n", sum(rain, rain + 6));
    printf("first three %d\n", sum(rain, rain + 3));
    printf("last three  %d\n", sum(rain + 3, rain + 6));
    printf("no days     %d\n", sum(rain, rain));
    return 0;
}
```

```output
all days    15
first three 11
last three  4
no days     0
```

`p++` moves the pointer to the next element. When it reaches `end`, the loop is over. C promises that you may
**compute** the address one past the end, and compare with it. You must not go there, because nothing of yours lives
there.

Look at what you got for free. `sum` never knew about "the whole array". It can add up any part, and an empty part needs
no special case, since then `begin` and `end` are equal from the start.

`const int *` says that this function only looks. It cannot write through the pointer, and the compiler checks it. Put
it on every pointer you only read through. A caller can then see that their array is safe.

## Walking past the end

A pointer has no idea where the array ends. Change `!=` to `<=` and it takes one step too many:

```c crash
#include <stdio.h>

int main(void) {
    int rain[6] = {4, 0, 7, 1, 0, 3};
    int total = 0;
    for (int *p = rain; p <= rain + 6; p++) {
        total += *p;
    }
    printf("%d\n", total);
    return 0;
}
```

```
ERROR: AddressSanitizer: stack-buffer-overflow on address 0x…
READ of size 4 at 0x… thread T0
  #0 0x… in main main.c:7
  [32, 56) 'rain' (line 4) <== Memory access at offset 56 overflows this variable
```

The report tells you what (a read of 4 bytes), where (`main.c`, line 7) and beside what: the bytes just after `rain`.
Without the sanitizer this program would most likely have printed a wrong number and looked fine.

## Text is an array, so this is about text too

A C string is an array of `char` with a zero at the end, and you hand it over as the address of its first character. It
needs no length because the zero marks the end. Text in quotes is such an array too. The compiler puts it somewhere, and
nobody may write into it, so a pointer to it is a `const char *`.

A pointer can walk through text until it finds the zero:

```c run
#include <stdio.h>

const char *after(const char *text, char mark) {
    for (const char *p = text; *p != '\0'; p++) {
        if (*p == mark) {
            return p + 1;
        }
    }
    return NULL;
}

int main(void) {
    const char *order = "tea:two sugars";
    printf("%s\n", after(order, ':'));
    return 0;
}
```

```output
two sugars
```

Nothing was copied. `after` returned an address in the middle of the text, and `printf` started to read there. Any
address in a string is the beginning of a shorter string.

## Remember

- An array's name, used as a value, is the address of its first element. The length does not come along.
- `a[i]` means `*(a + i)`. Pointers move by whole elements, not by bytes.
- Hand over an array as address and length, or as begin and end.
- The end is one past the last element. Compare with it, never read it.
- `const int *` promises only to look.
