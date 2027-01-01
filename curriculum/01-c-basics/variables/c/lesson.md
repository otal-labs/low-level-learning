# Variables

Your first program always printed the same thing. Most programs work with values that change while they run: how many
seats are left, how warm it is, how much you owe. To work with a value you need somewhere to keep it, and a name to find
it again. That is a **variable**: a box in memory with a name on it.

A small bus has 40 seats. Three people get on. Predict both lines before you press **Run**.

```c run
#include <stdio.h>

int main(void) {
    int seats = 40;
    printf("Free seats: %d\n", seats);

    seats = 37;
    printf("Free seats: %d\n", seats);
    return 0;
}
```

```output
Free seats: 40
Free seats: 37
```

The same `printf` line stands there twice and prints two different things, because the box holds something else the
second time.

## Making a box and filling it

`int seats = 40;` does two jobs. `int seats` makes a box called `seats` that can hold an **int**, short for integer: a
whole number. This is the **declaration**. `= 40` puts the first value in.

`seats = 37;` has no `int` in front, because the box is already there. It throws away the 40 and puts 37 in. A box holds
one value at a time, and the old one is gone.

Read `=` as "becomes" and not as "equals". `seats = 37` is not a claim that could be true or false. It is an order. That
is why the following line makes sense, although it would be nonsense in a maths book:

```c
seats = seats - 3;
```

First the right side is worked out with the value in the box now: 40 minus 3. Then the result goes into the box on the
left.

## Printing a value

`printf` prints text exactly as you write it, so `printf("seats\n")` prints the word seats. To print what is in the box,
you leave a gap in the text and say what goes in it. `%d` is a gap for an `int`. The values for the gaps come after the
text, separated by commas, in the same order:

```c run
#include <stdio.h>

int main(void) {
    int hour = 9;
    int platform = 4;
    printf("The %d o'clock bus leaves from platform %d.\n", hour, platform);
    return 0;
}
```

```output
The 9 o'clock bus leaves from platform 4.
```

## Not every value is a whole number

Each variable has a **type**, and the type says what kind of value fits. Three will take you a long way:

| Type | Holds | Example | Gap |
| --- | --- | --- | --- |
| `int` | a whole number | `40`, `-5` | `%d` |
| `double` | a number with a decimal point | `2.75` | `%f` |
| `char` | one character | `'B'` | `%c` |

A single character stands between single quotes. `'B'` is a character and `"B"` is text, and in C these are different
things.

```c run
#include <stdio.h>

int main(void) {
    double fare = 2.75;
    char zone = 'B';
    printf("Zone %c costs %f\n", zone, fare);
    printf("Zone %c costs %.2f\n", zone, fare);
    return 0;
}
```

```output
Zone B costs 2.750000
Zone B costs 2.75
```

`%f` prints six digits after the point unless you say otherwise. `%.2f` asks for two, and rounds. This changes only what
is printed. The value in the box stays the same.

The gap has to fit the value. If you write `%d` and hand over 2.5, the compiler notices:

```
warning: format '%d' expects argument of type 'int', but argument 2 has type 'double'
```

A **warning** is not an error. The program is built and runs, and here it prints a number that has nothing to do with
2.5. Treat every warning as a mistake the compiler has found for you.

## What the box looks like

Memory is a very long row of **bytes**, small cells of the same size. A type also decides how many of them a box takes.
On your computer it is this:

```memory
{"areas": [
  {"cells": [
    {"label": "int seats", "bytes": 4},
    {"label": "double fare", "bytes": 8},
    {"label": "char zone", "bytes": 1}]}
]}
```

Nothing in those bytes says "I am a number" or "I am a letter". Only the type you declared does. That is why C insists
on knowing it before you use the box, and why the wrong gap in `printf` gives rubbish instead of a friendly conversion.

## The box you never filled

What does this print?

```c
int seats;
printf("Free seats: %d\n", seats);
```

Many people expect 0. But declaring a variable only reserves the bytes. It does not clean them, so whatever an earlier
piece of the program left there is still in them. One run may print 0, the next 32766. (In this app it is always
-16843010. The app puts that number there on purpose, so that you cannot miss the mistake.) The compiler warns you:

```
warning: 'seats' is used uninitialized
```

To **initialise** a variable is to give it its first value. Do it on the same line as the declaration and this mistake
cannot happen.

## A value that must not change

Some values should stay as they are for the whole program. Put `const` in front, and the compiler guards the box for
you. This program breaks the promise on purpose:

```c fails
#include <stdio.h>

int main(void) {
    const int wheels = 6;
    printf("Wheels: %d\n", wheels);
    wheels = 4;
    return 0;
}
```

```
main.c:6:12: error: assignment of read-only variable 'wheels'
```

"Assignment" is the word for putting a value in with `=`. "Read-only" means you may look but not change. Why ask for
such a rule? Because in a month you will not remember which values were safe to change, and this way the compiler does.

## Names

A name may have letters, digits and `_`, and cannot begin with a digit. Capitals count: `Seats` and `seats` are two
different boxes. The compiler accepts `x7`, but `free_seats` tells the next reader something, and that reader is usually
you.

## Remember

- `int seats = 40;` makes a box and fills it. `seats = 37;` changes it later.
- `=` means "becomes". The right side is worked out first.
- `%d` for `int`, `%f` or `%.2f` for `double`, `%c` for `char`.
- A variable without a first value holds rubbish. Always give it one.
- `const` makes the compiler refuse any later change.
