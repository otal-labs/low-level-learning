# Loops

You want to print the numbers from 10 down to 1. You could write ten `printf` lines. For 10000 you could not, and if the
user decides how many there are, you do not even know how many lines to write. A **loop** runs the same lines again and
again, as long as a condition is true.

```c run
#include <stdio.h>

int main(void) {
    int left = 3;
    while (left > 0) {
        printf("%d\n", left);
        left--;
    }
    printf("Liftoff\n");
    return 0;
}
```

```output
3
2
1
Liftoff
```

`while` looks like an `if`, and it begins like one: check the condition, and if it is true, run the braces. The
difference is what comes next. An `if` goes on below. A `while` goes back up and asks again.

Follow it with a finger, once, slowly. `left` is 3, that is more than 0, print 3, make it 2. Back up. 2 is more than 0,
print 2, make it 1. Back up. Print 1, make it 0. Back up. 0 is not more than 0, so go on after the braces.

Something inside the loop has to bring the end closer. Take out `left--;` and the condition stays true forever. That is
an **endless loop**. It happens to everybody, and nothing breaks: press Stop, or Ctrl+C in a terminal.

## Counting with `for`

Many loops count. They need a start, a condition and a step, and it is good to see all three in one place:

```c run
#include <stdio.h>

int main(void) {
    for (int lap = 1; lap <= 4; lap++) {
        printf("Lap %d: %d m\n", lap, lap * 400);
    }
    return 0;
}
```

```output
Lap 1: 400 m
Lap 2: 800 m
Lap 3: 1200 m
Lap 4: 1600 m
```

`int lap = 1` happens once, before everything. Then `lap <= 4` is checked before every round, the first one too. `lap++`
happens after every round. It is the same as a `while` with the pieces in better places.

`lap` belongs to the loop. Outside it does not exist:

```c fails
#include <stdio.h>

int main(void) {
    for (int lap = 1; lap <= 4; lap++) {
        printf("Lap %d\n", lap);
    }
    printf("Stopped at lap %d\n", lap);
    return 0;
}
```

```
main.c:7:35: error: 'lap' undeclared (first use in this function)
```

A variable lives from its declaration to the end of the braces it was declared in. If you need it afterwards, declare it
before the loop.

## One too many, one too few

How often does each of these run?

```c
for (int i = 0; i < 5; i++)     // 0 1 2 3 4        five times
for (int i = 1; i <= 5; i++)    // 1 2 3 4 5        five times
for (int i = 0; i <= 5; i++)    // 0 1 2 3 4 5      six times
```

The third is one of the most common mistakes there are, the **off by one**. C programmers count from 0 and use `<`.
You will see why when we get to arrays. When you are unsure, do not guess: put in the first and the last value by hand.

## Reading until there is no more

`while` is right when you do not know the number of rounds beforehand. Here the input decides. In the reading lesson you
learned that `scanf` tells you how many values it read. That makes a perfect condition.

Run it and type a few numbers, each with Enter. Then press Ctrl+D on an empty line. That says "that was all":

```c run
#include <stdio.h>

int main(void) {
    int total = 0;
    int amount = 0;
    while (scanf("%d", &amount) == 1) {
        total += amount;
    }
    printf("Total: %d\n", total);
    return 0;
}
```

```input
20
5
12
```

```output
Total: 37
```

Each round reads one number and adds it. The loop ends when the reading fails: at a word, or at the end of the input.

Look at `total`. It is declared **before** the loop and starts at 0. Inside the braces it would be a new box in every
round, always beginning at 0. You will write this shape a hundred times: start with nothing, look at each value, keep
what you need.

## Skipping and leaving

`break` leaves the loop at once. `continue` drops the rest of this round and goes on with the next. Predict what this
prints before you run it.

```c run
#include <stdio.h>

int main(void) {
    for (int floor = 1; floor <= 20; floor++) {
        if (floor == 4) {
            continue;
        }
        if (floor > 6) {
            break;
        }
        printf("Floor %d\n", floor);
    }
    return 0;
}
```

```output
Floor 1
Floor 2
Floor 3
Floor 5
Floor 6
```

## At least once

`do ... while` checks at the end, so its lines always run once. It fits a question that has to be asked before you can
judge the answer:

```c run
#include <stdio.h>

int main(void) {
    int size = 0;
    do {
        printf("Size from 1 to 9: ");
        if (scanf("%d", &size) != 1) {
            return 1;
        }
    } while (size < 1 || size > 9);
    printf("\nSize %d it is\n", size);
    return 0;
}
```

```input
12
0
5
```

```output
Size from 1 to 9: Size from 1 to 9: Size from 1 to 9: 
Size 5 it is
```

Note the semicolon at the very end, and the check on `scanf`. Without that check, a typed word would never be read away,
and the loop would ask the same question forever.

## A loop in a loop

The braces of a loop can hold anything, so also another loop. The inner one runs from start to end in every single round
of the outer one.

```c run
#include <stdio.h>

int main(void) {
    for (int row = 1; row <= 3; row++) {
        for (int star = 1; star <= row; star++) {
            printf("*");
        }
        printf("\n");
    }
    return 0;
}
```

```output
*
**
***
```

In row 3 the inner loop runs three times. The `printf("\n")` is behind the inner braces, so it happens once per row.
Move it inside and every star gets its own line. With nested loops, ask yourself which braces a line stands in.

## Remember

- `while` checks, runs, and goes back to the check. Something inside has to end it. `do ... while` runs at least once.
- `for (start; condition; step)` is for counting. `i = 0; i < n` runs n times.
- `while (scanf("%d", &x) == 1)` reads until nothing is left.
- Totals are declared before the loop.
- `break` leaves the loop, `continue` goes to the next round.
