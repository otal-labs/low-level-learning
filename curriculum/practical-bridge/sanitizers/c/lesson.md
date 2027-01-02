# Sanitizers

Every program you have run here was guarded. When you left an array, a report told you the line. In your own terminal
nobody does that. The same mistake prints a strange number, or nothing, or it crashes a week later. The guards are
called **sanitizers**. They are part of the compiler, you have to ask for them, and each one sees only its own kind of
mistake. To rely on them, you should know how they look at your program.

## Asking for them

```
gcc -g -fsanitize=address,undefined main.c -o app
```

That is all. The compiler writes extra checks into your program, and links a small library that keeps the books. `-g`
gives the reports their line numbers. There are four that you should know:

| Name | Flag | Finds |
| --- | --- | --- |
| AddressSanitizer | `address` | use of memory that is not yours: overflow, use after free, double free |
| LeakSanitizer | comes with `address` | memory that was never freed, at the end of the program |
| UndefinedBehaviorSanitizer | `undefined` | calculations and accesses that C does not define |
| ThreadSanitizer | `thread` | two threads that touch the same thing without a rule |

<!-- mac: Apple's compiler has all of them but the LeakSanitizer. `gcc` and `g++` are only other names for it there, and its messages have other words than the ones shown here. -->
<!-- windows: `gcc` and `g++` are other names for the compiler clang in the terminal of the app, and its messages have other words than the ones shown here. The LeakSanitizer and the ThreadSanitizer do not exist for Windows. This app has its own in their place: that for memory works in its terminal too, and that for threads only in the lessons. -->

## How the address sanitizer sees

Here is an array of four seats, and a question about the fifth.

```c crash
#include <stdio.h>

int main(void) {
    int seats[4] = {1, 1, 0, 1};
    int row = 4;
    int taken = seats[row];
    printf("%d\n", taken);
    return 0;
}
```

At the end of an address report there is a block of numbers that you have ignored so far, and rightly so. Now look at
one line of it. (Build it yourself with `-fsanitize=address` alone. In the app a second guard is on as well, and it
notices this mistake first.)

```
=>0x7705ead00000: f1 f1 f1 f1 00 00[f3]f3 00 00 00 00 00 00 00 00
```

This is the sanitizer's **shadow memory**. For every 8 bytes of your memory it keeps one byte of notes. `00` means
that all eight may be used. `f1` and `f3` are forbidden zones, the **red zones**, which it puts around every variable.
Your 16 bytes of `seats` are the two `00`:

```memory
{"title": "your memory above, its shadow in the boxes", "areas": [
  {"row": true, "cells": [
    {"label": "red zone", "value": "f1 f1 f1 f1", "bad": true},
    {"label": "seats[0..1]", "value": "00"},
    {"label": "seats[2..3]", "value": "00"},
    {"label": "red zone", "value": "f3 f3", "bad": true}]}
]}
```

Before each read and write, the compiler has added a question: what does the shadow say about this address? `seats[4]`
lies in the first `f3`, so the program stops. It is the same on the heap. `malloc` puts red zones around each piece,
and `free` paints the piece as forbidden and does not hand it out again for a while. That is how a use after free is
noticed.

## Its blind spot

If you know this picture, you know what it cannot see. Predict what happens here. `far_away` is a long way behind the
end of `a`.

```c run
#include <stdio.h>
#include <stdlib.h>

int main(void) {
    int *a = malloc(4 * sizeof *a);
    int *b = malloc(4 * sizeof *b);
    if (a == NULL || b == NULL) {
        return 1;
    }
    b[0] = 7;
    long far_away = b - a;
    printf("%d\n", a[far_away]);
    free(a);
    free(b);
    return 0;
}
```

```output
7
```

No report. The access jumped over the red zone and landed inside of `b`, and `b` may be used. The shadow does not know
which pointer you came with. It only knows whether the **place** is good. The usual mistakes are off by one or two,
and those hit the red zone. An index that is wild and wrong can miss it. In the same way, an overflow inside of one
struct, from one member into the next, is not seen, because there is no red zone between members.

## Undefined behaviour

The second guard does not look at memory. It checks single operations, before they happen:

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

It knows some twenty kinds of mistakes. These are the ones you will meet:

- signed overflow, division by zero, a shift by too many bits
- an index outside of an array, if the compiler knows the array's size
- going through a null pointer, or through a badly aligned one

Two surprises. First, outside of this app **the program goes on** after such a report. It is printed once, and in a
long output it is easily overlooked. `-fno-sanitize-recover=all` makes it stop, and here that is switched on for you.
Second, `undefined` does not include everything. Turning `1e20` into an int is undefined, and you hear nothing until
you add `-fsanitize=float-cast-overflow`.

## Threads

The third kind of guard needs a program with threads, which do two things at the same time. Two gates count visitors
in the same variable. Each lets 100000 people in:

```c
static int visitors = 0;

static void *gate(void *unused) {
    (void)unused;
    for (int i = 0; i < 100000; i++) {
        visitors++;
    }
    return NULL;
}
```

Three runs gave 138875, 113699 and 140452. The address sanitizer says nothing, because the variable is there and may
be used. Built with `-fsanitize=thread`:

```
WARNING: ThreadSanitizer: data race
  Read of size 4 at 0x555555558014 by thread T2:
    #0 gate race.c:9
  Previous write of size 4 at 0x555555558014 by thread T1:
    #0 gate race.c:9
  Location is global 'visitors' of size 4
```

On Ubuntu 24.04 such a program often ends at once with `FATAL: ThreadSanitizer: unexpected memory mapping`. That is
not your mistake. The system places programs at random addresses, and GCC 13 cannot deal with some of them. Start it
with `setarch -R ./app`, which switches that off for one run.

The report always names two places and two threads, since it takes two to make a race. It cannot be used together with
`address`. GCC refuses:

```
error: '-fsanitize=thread' is incompatible with '-fsanitize=address'
```

So a project has two builds for testing, one with `address,undefined` and one with `thread`. There is a whole lesson
about threads in the stage on concurrency.

## What it costs

Sorting 30000 numbers by insertion, on one laptop, with `-O1`:

| Built with | Time | Memory |
| --- | --- | --- |
| nothing | 0.08 s | 2 MB |
| `address` | 0.18 s | 6 MB |
| `undefined` | 0.36 s | 4 MB |
| `address,undefined` | 0.52 s | 8 MB |
| `thread` | 0.76 s | 19 MB |

Your numbers will differ. This program does little but touch an array, so it shows the bad case. The rule to keep: a
few times slower, with several times the memory. That is nothing for a test and too much for a customer. So you use
them in every build that you test with, and not in the one you ship. And never measure speed with a sanitizer on.

## What none of them finds

- **Memory that was never written.** The address sanitizer is silent. Clang has MemorySanitizer for it, and the
  program Valgrind finds it too, slowly and without a special build.
- **What did not run.** They see only what happens in this run. A mistake in the branch for an empty file needs an
  empty file.
- **Wrong answers.** Adding the wrong two numbers is allowed in C. That is what tests are for.

So a run without a report means: with this input, on this path, none of these mistakes. Good tests make the sanitizers
good.

## Remember

- `-g -fsanitize=address,undefined` in every build you test. `thread` needs a build of its own.
- `address` asks for each access whether the place may be used. Wild jumps and overflows between members escape it.
- `undefined` prints and goes on, unless you add `-fno-sanitize-recover=all`.
- They need the right input to find anything, and never find a wrong result.
- Do not ship them and do not measure with them.
