# Structs

A bicycle shop rents out bicycles. For each one it knows a frame size, a price for a day, and whether it is out. With
what you know so far you would keep three arrays and hope that index 4 means the same bicycle in all of them. Sort one
of them, and everything is mixed up. What belongs together should be stored together. A **struct** is a type that you
make yourself, out of other types.

```c run
#include <stdbool.h>
#include <stdio.h>

struct bike {
    int frame;
    double per_day;
    bool rented;
};

int main(void) {
    struct bike city = {54, 12.5, false};
    city.rented = true;
    printf("frame %d, %.2f a day, ", city.frame, city.per_day);
    printf("rented: %d\n", city.rented);
    return 0;
}
```

```output
frame 54, 12.50 a day, rented: 1
```

The part above `main` makes no variable. It is a plan: it tells the compiler what a `struct bike` consists of. The parts
are its **members**. Note the semicolon after the closing brace.

`struct bike city` makes one, and a dot reaches into it. `city.frame` behaves like any `int`.

```memory
{"areas": [
  {"name": "`city`", "cells": [
    {"label": "frame", "value": "54"},
    {"label": "per_day", "value": "12.5"},
    {"label": "rented", "value": "1"}]}
]}
```

## Naming what you fill in

`{54, 12.5, false}` fills the members in the order of the plan. Six months later, what was the second number again? You
can write the names:

```c
struct bike city = {.frame = 54, .per_day = 12.5};
```

The order no longer matters, and the members you leave out are set to zero, or `false`. `= {0}` sets everything to zero.
Without any `=`, the members hold rubbish, like every variable without a first value.

## A struct is one value

In the arrays lesson you could not copy an array with `=`, and a function worked on the original. How will a struct
behave? Predict the last line.

```c run
#include <stdio.h>

struct bike {
    int frame;
    double per_day;
};

double price(struct bike b, int days) {
    return b.per_day * days;
}

struct bike cheaper(struct bike b) {
    b.per_day = b.per_day / 2;
    return b;
}

int main(void) {
    struct bike city = {.frame = 54, .per_day = 12.0};
    struct bike old = cheaper(city);
    printf("city for 3 days: %.2f\n", price(city, 3));
    printf("old for 3 days:  %.2f\n", price(old, 3));
    return 0;
}
```

```output
city for 3 days: 36.00
old for 3 days:  18.00
```

`city` still costs 12. A struct is copied as a whole, at `=`, when it goes into a function, and when it comes back. It
behaves like an int with several parts. Even an array inside a struct is copied along. This also solves a small problem:
a function has only one return value, but that value may be a struct.

The one thing you cannot do is compare two of them:

```c fails
#include <stdio.h>

struct bike {
    int frame;
    double per_day;
};

int main(void) {
    struct bike a = {54, 12.0};
    struct bike b = {54, 12.0};
    if (a == b) {
        printf("The same\n");
    }
    return 0;
}
```

```
main.c:11:11: error: invalid operands to binary == (have 'struct bike' and 'struct bike')
```

"Invalid operands" means that `==` has no meaning for these two. When are two bicycles the same: same frame, or the same
price too? C does not decide that for you. Write a function that compares the members that matter.

## One of a few choices

`rented` had two answers, so a `bool` was enough. Now a bicycle can also be in repair. You could use 0, 1 and 2 and try
to remember what they mean. Or give them names:

```c run
#include <stdio.h>

enum state {
    FREE,
    RENTED,
    IN_REPAIR
};

void print_state(enum state s) {
    switch (s) {
    case FREE:
        printf("free\n");
        break;
    case RENTED:
        printf("rented\n");
        break;
    case IN_REPAIR:
        printf("in repair\n");
        break;
    }
}

int main(void) {
    enum state now = RENTED;
    print_state(now);
    printf("%d\n", now);
    return 0;
}
```

```output
rented
1
```

An **enum** is a type with a list of names for its values. Underneath they are ints, counted from 0, and `printf` with
`%d` shows the number. It does not know the name, so a function has to turn one into the other.

Notice that the `switch` has no `default`. If you add a fourth state later, the compiler warns
`enumeration value 'LOST' not handled in switch` and shows you each place you forgot. With a `default` it would keep
quiet.

## Many of them

Now the point of it all: an array in which every box is a whole bicycle.

```c run
#include <stdio.h>

struct bike {
    char name[20];
    int frame;
    double per_day;
};

int main(void) {
    struct bike bikes[10];
    int count = 0;
    while (count < 10 && scanf("%19s %d %lf", bikes[count].name,
                 &bikes[count].frame, &bikes[count].per_day) == 3) {
        count++;
    }

    int cheapest = 0;
    for (int i = 1; i < count; i++) {
        if (bikes[i].per_day < bikes[cheapest].per_day) {
            cheapest = i;
        }
    }
    if (count > 0) {
        printf("%s, frame %d\n", bikes[cheapest].name,
            bikes[cheapest].frame);
    }
    return 0;
}
```

```input
Swift 56 14.5
Mule 50 9
Dart 58 22
```

```output
Mule, frame 50
```

Read `bikes[i].per_day` from the left: the array, the box number i, its price.

There is something new in the `scanf`. `%19s` reads one word, up to the next space, with at most 19 letters. The
twentieth box of `name` is for the terminating zero. Always give this number. And `name` has no `&` in front. In the
arrays lesson you saw that an array is handed over as the place where it begins, and a place is just what `scanf` wants.

## A shorter name

Many programs write this:

```c
typedef struct {
    int frame;
    double per_day;
} Bike;
```

`typedef` gives a type another name, and afterwards you write `Bike city;` without the word `struct`. Both are fine. In
one program, choose one. This course writes `struct`, so you always see what you are dealing with.

## Remember

- `struct bike { ... };` is a plan. `struct bike city;` makes one. A dot reaches a member.
- `{.frame = 54}` names the members, and the rest becomes zero.
- Structs are copied as a whole, into functions, out of them, and with `=`.
- `==` does not work on structs. Write a function that compares.
- An `enum` names a fixed set of choices. A `switch` over it needs no `default`.
