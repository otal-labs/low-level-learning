# Functions

Your programs grow. Soon the same calculation stands in three places, and when it turns out to be wrong you correct two
of them. And a `main` of 200 lines is hard to read, because nothing tells you what a part is for. A **function** solves
both: it gives a piece of work a name, and you use the name wherever you need the work done.

You have called functions since your first program. Now you write one.

```c run
#include <stdio.h>

int area(int width, int length) {
    return width * length;
}

int main(void) {
    printf("Kitchen: %d\n", area(3, 4));
    printf("Bedroom: %d\n", area(4, 5));
    return 0;
}
```

```output
Kitchen: 12
Bedroom: 20
```

## Reading the first line

```
int   area   (int width, int length)
 │      │              │
 │      │              what it needs: two ints, called width and length
 │      its name
 the type of the answer
```

`width` and `length` are the **parameters**: variables that belong to the function and get their first values from the
caller. In `area(3, 4)`, 3 goes into `width` and 4 into `length`, in this order. `return` ends the function and hands
the answer back. The call `area(3, 4)` then stands for 12, and you can use it wherever a 12 fits.

The program still starts at `main`, although `area` is written above it. A function does nothing until it is called.

## Follow a call

Predict the order of the four lines.

```c run
#include <stdio.h>

void greet(int table) {
    printf("Welcome to table %d\n", table);
}

int main(void) {
    printf("before\n");
    greet(7);
    greet(2);
    printf("after\n");
    return 0;
}
```

```output
before
Welcome to table 7
Welcome to table 2
after
```

At a call, `main` stops and waits. The function runs to its end, and then `main` goes on right behind the call.

`greet` prints something and has no answer to hand back. **void** says that. `(void)` in `int main(void)` says the same
about what comes in: nothing.

Do not mix up printing and returning. A function that prints its result shows it to a person. A function that returns it
gives it to the program, which can add it, compare it or print it. Returning is nearly always more useful.

## The function gets a copy

What does this print?

```c run
#include <stdio.h>

void add_tip(int price) {
    price = price + 2;
    printf("inside:  %d\n", price);
}

int main(void) {
    int price = 10;
    add_tip(price);
    printf("outside: %d\n", price);
    return 0;
}
```

```output
inside:  12
outside: 10
```

Both variables are called `price`, but they are two boxes. At the call the value 10 was copied from one into the other:

```memory
{"steps": [
  {"title": "at the call", "areas": [
    {"name": "`main`", "cells": [{"label": "price", "value": "10"}]},
    {"name": "`add_tip`", "below": true, "cells": [{"label": "price", "value": "10"}], "note": "a copy"}]},
  {"title": "after `price = price + 2;`", "areas": [
    {"name": "`main`", "cells": [{"label": "price", "value": "10"}]},
    {"name": "`add_tip`", "below": true, "cells": [{"label": "price", "value": "12"}], "note": "gone when `add_tip` ends"}]}
]}
```

This is called **passing by value**. The function cannot spoil your variables, and that is good news: you can use a
function without reading what it does to its parameters. If you want the change, return it and store it:

```c
int with_tip(int price) {
    return price + 2;
}

price = with_tip(price);
```

A variable declared in a function is known only there. That part of the program is its **scope**. Two functions can both
have an `i` or a `total` and never disturb each other.

## Declare before you use

The compiler reads your file from top to bottom, once. Here `main` comes first:

```c fails
#include <stdio.h>

int main(void) {
    printf("%.1f\n", half(5));
    return 0;
}

double half(double x) {
    return x / 2;
}
```

```
main.c:4:22: warning: implicit declaration of function 'half'
main.c:8:8: error: conflicting types for 'half'; have 'double(double)'
```

When it met `half` in line 4, it had never heard of it. By an old rule it guessed that `half` returns an `int`. In line
8 it found out that this was wrong. The warning is the real cause, and the error only follows from it.

You can move `half` above `main`. Or you can announce it at the top and write it below:

```c run
#include <stdio.h>

double half(double x);

int main(void) {
    printf("%.1f\n", half(5));
    return 0;
}

double half(double x) {
    return x / 2;
}
```

```output
2.5
```

The line with the semicolon is a **declaration**. It says what the function is called, what it takes and what it gives.
The part with the braces is the **definition**. With the declaration the compiler also knows that `half` wants a
`double`, so it turns the 5 into 5.0 for you. `#include <stdio.h>` brings in a file full of such declarations.

## Returning early

`return` ends the function wherever it stands. That makes answers with several cases short:

```c run
#include <stdbool.h>
#include <stdio.h>

bool may_ride(int age, int height_cm) {
    if (height_cm < 120) {
        return false;
    }
    if (age < 8) {
        return false;
    }
    return true;
}

int main(void) {
    if (may_ride(9, 131)) {
        printf("Get in\n");
    }
    printf("%d\n", may_ride(9, 110));
    return 0;
}
```

```output
Get in
0
```

Every way through has to end in a `return` with a value. Leave out the last one and the compiler says
`control reaches end of non-void function`: there is a way to the closing brace, and no answer on it.

## What makes a good function

It does one thing, and its name says which: `area`, `may_ride`, `print_receipt`. If the only honest name is
`read_and_check_and_print`, it is three functions. It takes what it needs as parameters and returns the result. Then you
can test it alone, with values you choose. Try the edges first.

## Remember

- `int area(int width, int length)`: type of the answer, name, what it needs.
- `return` ends the function and hands back the answer. `void` means there is none.
- Parameters are copies. Changing them changes nothing for the caller.
- A function has to be declared above the place where it is called.
- One function, one job, and a name that says it.
