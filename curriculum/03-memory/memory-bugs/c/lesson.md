# Memory bugs

A mistake with memory rarely shows itself where it is made. The program goes on, and something unrelated breaks later.
That is why these bugs have a bad name. But there are only about five of them, and each leaves a report with the same
shape. Once you can read the shape, most of them take minutes.

## How to read any report

Here is the first bug, with the parts of its report that matter. What is wrong with it?

```c crash
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

int main(void) {
    const char *city = "Lisbon";
    char *copy = malloc(strlen(city));
    if (copy == NULL) {
        return 1;
    }
    strcpy(copy, city);
    printf("%s\n", copy);
    free(copy);
    return 0;
}
```

```
ERROR: AddressSanitizer: heap-buffer-overflow on address 0x…
WRITE of size 7 at 0x… thread T0
  #1 0x… in main main.c:11
0x… is located 0 bytes after 6-byte region [0x…,0x…)
allocated by thread T0 here:
  #1 0x… in main main.c:7
```

Ask the report four questions, always in this order.

1. **What kind?** `heap-buffer-overflow`: somebody went past the edge of a piece from `malloc`.
2. **What happened?** A write of 7 bytes. "Lisbon" has 6 letters, so the seventh byte is the ending zero.
3. **Where?** The first line that names your own file: `main.c:11`, the `strcpy`. Lines above it are inside the library.
4. **Which memory?** A region of 6 bytes, which was allocated on line 7.

Now the cause is clear, and it is on line 7 and not on line 11: `strlen` does not count the ending zero. The repair is
`malloc(strlen(city) + 1)`. The report shows where the program tripped, and with the fourth answer it leads you to where
the mistake is.

This is an **overflow**. It happens with arrays on the stack too, and then the report says `stack-buffer-overflow`.

## Use after free

This is a linked list, now with pointers: `next` is the address of the next ticket and no longer an index, and `NULL`
takes the place of -1. Each ticket is a piece from `malloc`. Predict which line will be reported.

```c crash
#include <stdio.h>
#include <stdlib.h>

struct ticket {
    int number;
    struct ticket *next;
};

int main(void) {
    struct ticket *first = malloc(sizeof *first);
    if (first == NULL) {
        return 1;
    }
    first->number = 1;
    first->next = NULL;
    for (struct ticket *t = first; t != NULL; t = t->next) {
        printf("ticket %d\n", t->number);
        free(t);
    }
    return 0;
}
```

```
ERROR: AddressSanitizer: heap-use-after-free on address 0x…
READ of size 8 at 0x… thread T0
  #0 0x… in main main.c:16
freed by thread T0 here:
  #1 0x… in main main.c:18
```

The loop frees `t`, and then its step `t = t->next` reads from it. The report has two places: where the memory was used
(line 16) and where it had been freed (line 18). One of the two is the mistake. Here you have to save `t->next` in a
variable before the `free`.

After `free(t)`, the pointer `t` still holds the same address. `free` cannot change it, because it only gets a copy. The
address looks as good as before, but the memory may already belong to somebody else. Without the sanitizer this loop
often works, until a day when it does not.

GCC warns about this loop when it compiles, because the `free` and the use are so close together. With the two in
different functions it stays silent, and only the report is left.

## Double free

```c crash
#include <stdlib.h>

int main(void) {
    int *list = malloc(8 * sizeof *list);
    if (list == NULL) {
        return 1;
    }
    list[0] = 1;
    int *same = list;
    free(list);
    free(same);
    return 0;
}
```

```
ERROR: AddressSanitizer: attempting double-free on 0x… in thread T0:
  #1 0x… in main main.c:11
freed by thread T0 here:
  #1 0x… in main main.c:10
```

Two pointers, one piece of memory. The first `free` was right, and the second hands back something that is not yours any
more. The allocator keeps notes about every piece, and a second `free` damages them. In real programs the two `free`s
are usually in two functions, and each believes that it is the one in charge.

A habit helps with both of these bugs: set a pointer to `NULL` when you have freed it. `free(NULL)` does nothing, and
going through a null pointer is reported at once. It only helps for that one variable, though. A second pointer like
`same` keeps the old address.

## Leak

```c crash mac=run
#include <stdio.h>
#include <stdlib.h>

int main(void) {
    int *best = malloc(sizeof *best);
    if (best == NULL) {
        return 1;
    }
    *best = 10;
    best = malloc(sizeof *best);
    if (best == NULL) {
        return 1;
    }
    *best = 20;
    printf("%d\n", *best);
    free(best);
    return 0;
}
```

```
ERROR: LeakSanitizer: detected memory leaks
Direct leak of 4 byte(s) in 1 object(s) allocated from:
  #1 0x… in main main.c:5
SUMMARY: AddressSanitizer: 4 byte(s) leaked in 1 allocation(s).
```

<!-- mac: this program ends without a report. Apple's compiler does not look for memory that was never freed, and a check that passes does not mean that all of it was. -->

You can count one `free` for two `malloc`s. The pointer got a new address while it was the only one that knew the old
piece. A leak report comes at the very end of the program, and names the `malloc`. Follow the pointer from there and
look for the moment when the last copy of the address is overwritten or goes out of scope.

## Reading what was never written

The fifth is the quiet one.

```c run
#include <stdio.h>
#include <stdlib.h>

int main(void) {
    int days = 7;
    int *visitors = malloc(days * sizeof *visitors);
    if (visitors == NULL) {
        return 1;
    }
    for (int i = 0; i < 3; i++) {
        visitors[i % days]++;
    }
    printf("%d\n", visitors[0]);
    free(visitors);
    return 0;
}
```

It should print 1. Run it. There is no report at all, only a strange number. `malloc` gives you memory as it is, and
`++` added one to whatever was there. The memory is yours, so the address sanitizer has nothing to complain about. It
does you one small favour: it fills the first 4096 bytes of a new piece with a fixed pattern, so the number is absurd
every time and not only sometimes. When you see a value like `-1094795585`, think of memory that was never written.
(In local variables this app puts `-16843010` for the same reason. In other builds they are often 0, by luck.)

The compiler finds the plain cases by itself and warns that something `may be used uninitialized`. Take that warning
seriously. For the rest, give everything a first value when you create it. `calloc` does that for a whole piece.

## A bug in one place, a symptom in another

| Report | Meaning | Look for |
| --- | --- | --- |
| `heap-buffer-overflow` | past the edge of a piece | a size that is too small, `<=` in a loop, the ending zero |
| `heap-use-after-free` | used after it was given back | a second pointer to the same thing |
| `double-free` | given back twice | two places that both think they are in charge |
| `detected memory leaks` | never given back | a pointer overwritten, an early `return` |
| no report, a strange value | read before it was written | `malloc` without a loop that fills it |

The first run without a report is not a proof. The sanitizer sees only what your program does during this run. If a
mistake is in the code for an empty list, you have to run it with an empty list.

## Remember

- Four questions: what kind, what happened, where in my code, which memory.
- The top line of the report that names your file is where it tripped. The cause is often where the memory was allocated
  or freed.
- `strlen(s) + 1` bytes for a copy of a string.
- Save what you still need from a node before you free it.
- Reading memory that was never written gives no report here. Fill it first.
