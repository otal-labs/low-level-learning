# Integers

An `int` is not a number from mathematics. It has 32 bits, and so there are only so many values it can have. Near zero
you never notice. At the edges, programs have lost money, let strangers in and crashed on the day a counter got too
large. This lesson is about the edges.

## How a negative number is stored

There is no bit for "minus". Instead, the highest place counts as negative. For one byte:

```memory
{"areas": [
  {"row": true, "cells": [
    {"label": "-128", "value": "1"}, {"label": "64", "value": "1"}, {"label": "32", "value": "1"}, {"label": "16", "value": "1"},
    {"label": "8", "value": "1"}, {"label": "4", "value": "1"}, {"label": "2", "value": "1"}, {"label": "1", "value": "1"}], "note": "-128 + 127 = -1"},
  {"below": true, "row": true, "cells": [
    {"label": "-128", "value": "1"}, {"label": "64", "value": "0"}, {"label": "32", "value": "0"}, {"label": "16", "value": "0"},
    {"label": "8", "value": "0"}, {"label": "4", "value": "0"}, {"label": "2", "value": "0"}, {"label": "1", "value": "0"}], "note": "-128"},
  {"below": true, "row": true, "cells": [
    {"label": "-128", "value": "0"}, {"label": "64", "value": "1"}, {"label": "32", "value": "1"}, {"label": "16", "value": "1"},
    {"label": "8", "value": "1"}, {"label": "4", "value": "1"}, {"label": "2", "value": "1"}, {"label": "1", "value": "1"}], "note": "127"}
]}
```

This is called **two's complement**. All ones mean -1. There is one more negative number than there are positive ones,
because zero takes a place among the positive. So -128 has no partner: 128 does not fit. Keep that in mind.

An `unsigned` type uses the highest place as an ordinary one and has no negative numbers at all. The same bits, read in
two ways:

```c run
#include <limits.h>
#include <stdio.h>

int main(void) {
    int number = -1;
    printf("%d, and with the same bits %u\n", number, (unsigned)number);
    printf("int goes from %d to %d\n", INT_MIN, INT_MAX);
    printf("unsigned goes from 0 to %u\n", UINT_MAX);
    return 0;
}
```

```output
-1, and with the same bits 4294967295
int goes from -2147483648 to 2147483647
unsigned goes from 0 to 4294967295
```

`<limits.h>` has the names of the edges.

## Unsigned numbers go round

When an unsigned number gets too large, it begins again at zero. When it goes below zero, it continues from the top. The
language promises that, like a clock that goes from 12 to 1. It is useful sometimes and a trap far more often. How many
times does this loop run?

```c
for (unsigned i = 5; i >= 0; i--) {
    printf("%u\n", i);
}
```

It never ends. An unsigned number is **always** `>= 0`. After 0 comes 4294967295.

The same trap is hidden in every `size_t`, the type of `sizeof` and `strlen`, because it is unsigned:

```c run
#include <stdio.h>
#include <string.h>

int main(void) {
    const char *word = "";
    size_t last = strlen(word) - 1;
    printf("%s\n", last > 1000 ? "a very long word" : "a short word");
    return 0;
}
```

```output
a very long word
```

The length is 0, and 0 minus 1 is the largest number there is. Test for zero before you subtract. For a loop that counts
down, this form is right:

```c
for (size_t i = count; i > 0; i--) {
    // the element is values[i - 1]
}
```

Mixing the two kinds is a trap of its own. When an `int` meets an `unsigned` of the same size, C turns the `int` into an
unsigned one. Then -1 is not smaller than 1:

```c crash
#include <assert.h>

int main(void) {
    int balance = -1;
    unsigned limit = 1;
    assert(balance < limit);
    return 0;
}
```

```
main.c:6:20: warning: comparison of integer expressions of different signedness: 'int' and 'unsigned int' [-Wsign-compare]
app: main.c:6: main: Assertion `balance < limit' failed.
```

The warning is on in this course (`-Wextra`), and you should never leave it standing. As a habit: count and calculate
with `int` or a larger signed type, and use unsigned for bits and for the sizes the library gives you.

## Signed numbers do not go round

You have seen the sanitizer stop an `int` that got too large. It is worth knowing why that is more than a wrong result.

```c crash
#include <limits.h>
#include <stdio.h>

int main(void) {
    int visitors = INT_MAX;
    visitors = visitors + 1;
    printf("%d\n", visitors);
    return 0;
}
```

```
main.c:6:14: runtime error: signed integer overflow: 2147483647 + 1 cannot be represented in type 'int'
```

For signed types, C says that an overflow is **undefined behaviour**. The compiler may assume that it never happens, and
it uses that to make programs faster. So a test like this one is worthless:

```c
if (a + b < a) {            // wrong: too late
    printf("overflow\n");
}
```

The addition has already gone wrong when you look at the result. And the compiler reasons: there is no overflow, so `a +
b < a` can only be true when `b` is negative. If it knows that `b` is positive, it may remove the whole `if`.

## Check before, not after

Turn the question around. Do not ask "was the sum too large?" Ask "is there still room for `b`?" `INT_MAX - b` is the
largest `a` that leaves enough, and that subtraction is safe when `b` is positive.

```c run
#include <limits.h>
#include <stdio.h>

// Stores a + b in sum and returns 1. Returns 0 when the sum does not fit in
// an int.
int add(int a, int b, int *sum) {
    if (b > 0 && a > INT_MAX - b) {
        return 0;
    }
    if (b < 0 && a < INT_MIN - b) {
        return 0;
    }
    *sum = a + b;
    return 1;
}

int main(void) {
    int sum;
    printf("%d\n", add(2000000000, 147483647, &sum));
    printf("%d\n", add(2000000000, 147483648, &sum));
    printf("%d\n", add(-2000000000, -147483649, &sum));
    return 0;
}
```

```output
1
0
0
```

GCC can do that for you: `__builtin_add_overflow(a, b, &sum)` returns true when it did not fit, and there are versions
for subtraction and multiplication. The newest C standard has the same as `ckd_add` in `<stdckdint.h>`. Look for them
when you need them, and write the check by hand once, so that you know what it does.

Three more ways to leave the range are easy to miss:

- `-INT_MIN` and `abs(INT_MIN)` do not fit, because the smallest number has no positive partner.
- `INT_MIN / -1` does not fit, for the same reason. And dividing by zero is undefined too.
- `count * size` in a call of `malloc`. If the product goes round, you get a tiny piece and write far beyond it.
  `calloc(count, size)` checks this.

## Say how many bits you want

C only promises that an `int` has **at least** 16 bits. `long` has 64 bits on Linux and 32 on Windows. When the exact
size matters, in a file format or a network packet, use the types from `<stdint.h>`:

```c run
#include <inttypes.h>
#include <stdint.h>
#include <stdio.h>

int main(void) {
    int32_t seconds = 2000000000;
    int64_t milliseconds = (int64_t)seconds * 1000;
    uint8_t level = 200;
    level += 100;
    printf("%" PRId64 "\n", milliseconds);
    printf("%d\n", level);
    return 0;
}
```

```output
2000000000000
44
```

`PRId64` is a piece of text from `<inttypes.h>` with the right letters for `printf`. Pieces of text beside each other
are joined.

The cast in front of `seconds` has to be there. Without it, `seconds * 1000` would be worked out as an `int`, overflow,
and only then be made larger. The type of the target does not matter for the calculation.

And `level`? 300 does not fit in 8 bits, so 300 - 256 = 44 is stored. Storing into a type that is too small cuts bits
off without a word. Not even the sanitizer complains here.

## Remember

- Signed: two's complement, one more negative number than positive ones. Overflow is undefined.
- Unsigned: goes round. `i >= 0` is always true, and `0 - 1` is huge.
- Do not mix signed and unsigned in a comparison.
- Check for room before you calculate: `a > INT_MAX - b`.
- `int32_t`, `uint8_t` and their relatives when the size matters. Widen before you multiply.
