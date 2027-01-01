# Addresses

A function gets copies of what you hand it. That keeps your variables safe, and it is also a problem: how can a function
ever change a variable that belongs to its caller? `scanf` does it. You write `&` in front of the variable, and
afterwards the variable has a new value. This is how that works.

## Memory is a long row of numbered bytes

Memory is one long row of **bytes**. A byte holds a number from 0 to 255. Every byte has its own number, counted from
the beginning of the row, and that number is its **address**.

A variable takes up one or more bytes next to each other. `sizeof` says how many.

```c run
#include <stdio.h>

int main(void) {
    char grade = 'B';
    int year = 2027;
    double price = 4.5;
    printf("char   %zu\n", sizeof grade);
    printf("int    %zu\n", sizeof year);
    printf("double %zu\n", sizeof price);
    return 0;
}
```

```output
char   1
int    4
double 8
```

`%zu` prints a size. An `int` needs four bytes because one byte could not count past 255. The address of a variable is
the address of its first byte.

`&` in front of a variable means "the address of". Run this twice.

```c run
#include <stdio.h>

int main(void) {
    int year = 2027;
    printf("year holds %d\n", year);
    printf("year lives at %p\n", (void *)&year);
    return 0;
}
```

`%p` prints an address, and `(void *)` tells it that the kind of variable does not matter here. You will see something
like `0x7ffc1a2b3c40`. The `0x` says that the number is written in base 16, which is only a shorter way to write large
numbers. The second run probably shows another address. The system puts your program's variables somewhere else each
time, so an address is never something to remember between runs.

## A variable that holds an address

An address is a number, so it can be kept in a variable. Such a variable is called a **pointer**.

```c run
#include <stdio.h>

int main(void) {
    int year = 2027;
    int *p = &year;
    printf("%d\n", *p);
    *p = 1999;
    printf("%d\n", year);
    return 0;
}
```

```output
2027
1999
```

`int *p` declares a pointer called `p`. It is meant to hold the address of an `int`. Then `*p` means "the thing at that
address". You can read it, and you can store into it. The line `*p = 1999;` never mentions `year`, and still `year`
changed, because there is only one `int` here with two ways to reach it.

```memory
{"areas": [
  {"cells": [{"label": "p", "value": "1000", "to": "year", "address": "1008"}]},
  {"cells": [{"label": "year", "value": "2027", "address": "1000"}]}
]}
```

(Real addresses are longer. Small ones are easier to read in a drawing.)

The star has two jobs, and this confuses nearly everyone at first. In a declaration, `int *p` says what `p` **is**. In
an instruction, `*p` **goes** to where `p` points. So these two are different:

```c
p = &year;   // change where p points
*p = 5;      // change what is there
```

## Letting a function change your variable

Now to the question from the beginning. Before you run this, predict both lines.

```c run
#include <stdio.h>

void add_copy(int total, int minutes) {
    total = total + minutes;
}

void add_real(int *total, int minutes) {
    *total = *total + minutes;
}

int main(void) {
    int walked = 30;
    add_copy(walked, 15);
    printf("%d\n", walked);
    add_real(&walked, 15);
    printf("%d\n", walked);
    return 0;
}
```

```output
30
45
```

`add_copy` changed its own copy of 30, and the copy was gone when the function ended. `add_real` also got a copy, but a
copy of an address. A copied address leads to the same place, the way a copied street address leads to the same house.

So C has one rule: functions get copies. (An array looks like an exception. The next lesson shows why it is not.) When a
function should change something of yours, hand it a copy of the address. That is the `&` you have written for `scanf`
all along.

It is also how a function gives back more than one result. `return` can hand back a single value. For more, the caller
offers places to put them:

```c run
#include <stdio.h>

void lowest_and_highest(int a, int b, int *low, int *high) {
    if (a < b) {
        *low = a;
        *high = b;
    } else {
        *low = b;
        *high = a;
    }
}

int main(void) {
    int low, high;
    lowest_and_highest(9, 4, &low, &high);
    printf("from %d to %d\n", low, high);
    return 0;
}
```

```output
from 4 to 9
```

## Pointing at nothing

Sometimes there is nothing to point at. For that there is a special value, `NULL`. A pointer that holds it says "I point
at nothing", and you can test for it. Going there anyway is a mistake:

```c crash
#include <stdio.h>

int main(void) {
    int *p = NULL;
    printf("%d\n", *p);
    return 0;
}
```

The program is stopped, and the report says why:

```
main.c:5:5: runtime error: load of null pointer of type 'int'
```

A **load** is a read from memory. Line 5 read an `int` through a null pointer. When you see this message, do not ask
what is wrong with line 5. Ask why the pointer was null when it got there.

A pointer you never gave a value is worse than a null one. It holds whatever was in those bytes before, so it points at
a random place, and nothing can test for that. Give every pointer a value when you declare it, `NULL` if you have
nothing better.

One more trap is in the declaration. In `int *a, b;` only `a` is a pointer, and `b` is a plain `int`. The star belongs
to the name beside it. One declaration on each line avoids the question.

## Pointers to structs

If `s` points at a struct, `(*s).stock` is the member `stock` of the struct it points at. The parentheses are needed,
and nobody likes typing them, so there is a short form: `s->stock`. It is the arrow you copied as a pattern for the
stack and the lists.

```c run
#include <stdio.h>

struct item {
    int stock;
    int sold;
};

void sell(struct item *s, int count) {
    s->stock = s->stock - count;
    s->sold = s->sold + count;
}

int main(void) {
    struct item kettle = {12, 0};
    sell(&kettle, 5);
    printf("%d left, %d sold\n", kettle.stock, kettle.sold);
    return 0;
}
```

```output
7 left, 5 sold
```

Use `.` when you have the struct itself and `->` when you have its address. If you mix them up, the compiler tells you.

## Remember

- An address is the number of a byte. A variable's address is that of its first byte.
- `&x` is where `x` lives. `*p` is the thing at the address in `p`.
- Functions always get copies. To let one change your variable, hand it the address.
- `NULL` means "points at nothing". Going there ends the program.
- `s->member` is short for `(*s).member`.
