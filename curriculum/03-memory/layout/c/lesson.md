# Layout

Add up the members of this struct: one byte, four bytes, one byte. Then run it.

```c run
#include <stdio.h>

struct sensor {
    char kind;
    int value;
    char state;
};

int main(void) {
    printf("%zu + %zu + %zu\n", sizeof(char), sizeof(int), sizeof(char));
    printf("= %zu\n", sizeof(struct sensor));
    return 0;
}
```

```output
1 + 4 + 1
= 12
```

Twelve, not six. Half of the struct is empty. With ten sensors nobody cares. With ten million it is 60 megabytes of
nothing, and programs that handle that much data live or die by such things.

## Alignment

The processor does not fetch single bytes from memory. It fetches blocks. An `int` is quickest to read when it does not
lie across the border between two blocks. So every type has an **alignment**: its address has to be a multiple of that
number. `_Alignof` tells you.

```c run
#include <stdio.h>

int main(void) {
    printf("char   size %zu, aligned to %zu\n", sizeof(char),
        _Alignof(char));
    printf("short  size %zu, aligned to %zu\n", sizeof(short),
        _Alignof(short));
    printf("int    size %zu, aligned to %zu\n", sizeof(int), _Alignof(int));
    printf("double size %zu, aligned to %zu\n", sizeof(double),
        _Alignof(double));
    printf("int *  size %zu, aligned to %zu\n", sizeof(int *),
        _Alignof(int *));
    return 0;
}
```

```output
char   size 1, aligned to 1
short  size 2, aligned to 2
int    size 4, aligned to 4
double size 8, aligned to 8
int *  size 8, aligned to 8
```

(A `short` is a small `int`, up to 32767.) For the simple types on this kind of computer, the alignment is the same as
the size. An `int` lives at an address like 1000 or 1004, never at 1001. A `char` can live anywhere.

The compiler takes care of that. In a struct it does so by leaving gaps, which are called **padding**.

## Where the gaps are

`offsetof` from `<stddef.h>` tells you how far a member is from the beginning of its struct. Work out the three numbers
first: the members stay in the order in which you wrote them, and each goes to the next address that fits.

```c run
#include <stddef.h>
#include <stdio.h>

struct sensor {
    char kind;
    int value;
    char state;
};

int main(void) {
    printf("kind  at %zu\n", offsetof(struct sensor, kind));
    printf("value at %zu\n", offsetof(struct sensor, value));
    printf("state at %zu\n", offsetof(struct sensor, state));
    printf("size     %zu\n", sizeof(struct sensor));
    return 0;
}
```

```output
kind  at 0
value at 4
state at 8
size     12
```

```memory
{"title": "one `struct sensor`, 12 bytes", "areas": [
  {"row": true, "cells": [
    {"value": "kind", "bytes": 1},
    {"value": "padding", "bytes": 3, "free": true},
    {"value": "value", "bytes": 4},
    {"value": "state", "bytes": 1},
    {"value": "padding", "bytes": 3, "free": true}]}
]}
```

The first gap is clear: `value` needs a multiple of 4. But why the gap at the end? Think of an array of sensors. The
second begins directly behind the first. If the size were 9, the `value` of the second would be at 9 + 4 = 13, which is
not a multiple of 4. So the size of a struct is rounded up until a whole row of them fits. A struct has the alignment of
its strictest member.

## The order is yours

C never moves members around. You can. Put the large ones first:

```c run
#include <stdio.h>

struct careless {
    char kind;
    double value;
    char state;
    int id;
    char unit;
};

struct tidy {
    double value;
    int id;
    char kind;
    char state;
    char unit;
};

int main(void) {
    printf("careless %zu, tidy %zu\n", sizeof(struct careless),
        sizeof(struct tidy));
    return 0;
}
```

```output
careless 32, tidy 16
```

The same five members, half the memory. In the tidy version, every member fits right behind the one before, and only one
byte is left over at the end. From the largest alignment to the smallest is a simple rule that always works well for the
simple types.

It is not only about how much memory you have. The processor keeps what it used recently in a small and very fast
memory, the cache. Twice as many sensors fit in there when each is half as large, and a loop over all of them gets
faster. The practical bridge has a lesson about that.

Do not turn every struct around because of this. For a struct that exists five times, put the members in the order that
reads best.

## Padding has no value

What is in the gaps? Nobody says. That makes one shortcut dangerous: comparing two structs with `memcmp`, which looks at
every byte. Two sensors with equal members can differ in the padding, and `memcmp` calls them different. Compare the
members.

For the same reason you cannot simply write a struct to a file or send it over a network and expect that another program
reads it. The gaps, and even the sizes, depend on the compiler and the computer.

## An address that does not fit

What if you go to an odd address yourself? It takes a cast to do it. Such casts are common in code that takes apart a
block of bytes, for example a file that was read into memory.

```c crash
#include <stdio.h>

int main(void) {
    _Alignas(4) unsigned char packet[8] = {9, 1, 0, 0, 0, 0, 0, 0};
    int *length = (int *)(packet + 1);
    printf("%d\n", *length);
    return 0;
}
```

```
main.c:6:5: runtime error: load of misaligned address 0x… for type 'int', which requires 4 byte alignment
```

(`_Alignas(4)` asks for an array that begins at a multiple of 4, so that `packet + 1` surely does not.)

Many processors, like the one in an ordinary PC, would do this read without a word. Others stop the program. C calls it
undefined on all of them, and the compiler may assume that it never happens. The right way is to copy the bytes into a
real `int`:

```c run
#include <stdio.h>
#include <string.h>

int main(void) {
    unsigned char packet[8] = {9, 1, 0, 0, 0, 0, 0, 0};
    int length;
    memcpy(&length, packet + 1, sizeof length);
    printf("%d\n", length);
    return 0;
}
```

```output
1
```

`memcpy(to, from, count)` copies bytes, and bytes may be anywhere. The compiler knows `memcpy` and usually turns this
into a single instruction, so it costs nothing.

`malloc` always returns an address that fits every ordinary type. You only have to think about alignment when you divide
a block yourself. The next lesson does that.

## Remember

- The address of a value must be a multiple of its alignment. For simple types that is their size.
- The compiler puts padding between members, and at the end so that arrays work.
- Members keep your order. Large ones first wastes the least.
- `sizeof` and `offsetof` tell you the truth. Do not add up in your head.
- Never compare or store padding. Use `memcpy` to read a value from arbitrary bytes.
