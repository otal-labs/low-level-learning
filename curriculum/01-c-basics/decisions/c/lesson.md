# Decisions

A ticket machine asks for your age and shows a price. Children pay less, and so do pensioners. A program that always
runs the same lines from top to bottom cannot do that. It has to look at a value and then choose which lines to run. You
saw a first `if` when you checked your input. Here is the whole tool.

Run this a few times, with 8, with 12 and with 40.

```c run
#include <stdio.h>

int main(void) {
    int age = 0;
    scanf("%d", &age);

    if (age < 12) {
        printf("Child: 2 euros\n");
    } else {
        printf("Full price: 5 euros\n");
    }
    printf("Have a good trip\n");
    return 0;
}
```

```input
8
```

```output
Child: 2 euros
Have a good trip
```

The part in parentheses is the **condition**. If it is true, the first pair of braces runs. If not, the pair after
`else` runs. Never both, and never neither. The last line is outside, so it always runs.

`else` is optional. Without it, a false condition means that nothing happens.

## Comparing

| Write | True when |
| --- | --- |
| `a < b`, `a > b` | a is smaller, a is larger |
| `a <= b`, `a >= b` | a is smaller or equal, a is larger or equal |
| `a == b` | they are equal |
| `a != b` | they are different |

What did the program say for 12? Full price, because 12 is not smaller than 12. Most mistakes in conditions sit exactly
on the border, so always try the border itself.

## More than two ways

Hang one `if` on the `else` of another, and you get a list of questions. Predict what a 70 year old pays:

```c run
#include <stdio.h>

int main(void) {
    int age = 0;
    scanf("%d", &age);

    if (age < 0) {
        printf("Nobody is that young\n");
    } else if (age < 12) {
        printf("2 euros\n");
    } else if (age < 65) {
        printf("5 euros\n");
    } else {
        printf("3 euros\n");
    }
    return 0;
}
```

```input
70
```

```output
3 euros
```

The questions are asked from top to bottom, and the first true one wins. The rest is skipped. This is why `age < 65`
does not have to say "and at least 12": anybody younger has been dealt with already. It also means that the order
matters. With `age < 65` in the first place, a child would pay 5.

## `=` is not `==`

One `=` puts a value into a box. Two compare. If you mix them up, the program still compiles:

```c
if (door = 2) {
    printf("Door 2\n");
}
```

This puts 2 into `door`, whatever was there, and then asks whether 2 is true. In C, zero is false and every other number
is true. So the condition is always true, and your variable is ruined as well. The compiler has a suspicion:

```
warning: suggest parentheses around assignment used as truth value
```

Read that as "did you mean `==`?" It is one of the most useful warnings there are.

## And, or, not

You can join conditions. `&&` is **and**: both have to be true. `||` is **or**: at least one has to be true. `!`
is **not** and turns the answer around.

```c run
#include <stdbool.h>
#include <stdio.h>

int main(void) {
    int hour = 14;
    int day = 6;
    bool weekend = day == 6 || day == 7;
    bool daytime = hour >= 9 && hour < 17;

    if (daytime && !weekend) {
        printf("The office is open\n");
    } else {
        printf("The office is closed\n");
    }
    return 0;
}
```

```output
The office is closed
```

A condition is an expression like any other, so you can keep its answer. The type for that is **bool**, with the values
`true` and `false`, and in C it comes from `<stdbool.h>`. A good name for an answer makes the `if` below read like a
sentence.

In a maths book you would write 9 ≤ hour < 17. In C you have to ask two questions and join them. `9 <= hour < 17`
compiles, with a warning, and is always true: C works out `9 <= hour` first, gets 1 or 0, and then asks whether that is
smaller than 17.

There is one more thing to know about `&&`. If the left side is false, C does not look at the right side, because the
answer is settled. That lets you guard a dangerous calculation: `people != 0 && total / people > 10` never divides by
zero.

## The braces you left out

If only one instruction belongs to an `if`, you may leave out the braces. Then somebody adds a second line:

```c fails
#include <stdio.h>

int main(void) {
    int age = 9;
    if (age < 12)
        printf("Child ticket\n");
        printf("Bring an adult\n");
    else
        printf("Full price\n");
    return 0;
}
```

```
main.c:8:5: error: 'else' without a previous 'if'
```

You see an `if` right there. C does not: spaces mean nothing to it, so only the first `printf` belongs to the `if`. The
second stands alone and ends the whole construction, and the `else` has nothing to hang on. You were lucky here. Without
the `else` it would compile, and every adult would be told to bring an adult. Write the braces always. This course does.

## A small choice inside an expression

Often you only want to pick one of two values. For that there is a short form:

```c run
#include <stdio.h>

int main(void) {
    int age = 9;
    int price = age < 12 ? 2 : 5;
    printf("%d %s\n", price, price == 1 ? "euro" : "euros");
    return 0;
}
```

```output
2 euros
```

Read `age < 12 ? 2 : 5` as a question with two answers. Is the age below 12? Then 2, otherwise 5. (`%s` is the gap for a
piece of text.) Use it when it fits on a line and both answers are short. For everything else, `if` is clearer.

## One value, many cases

When you compare one value with a list of fixed ones, `switch` says so more clearly:

```c run
#include <stdio.h>

int main(void) {
    char answer = ' ';
    scanf(" %c", &answer);

    switch (answer) {
    case 'y':
    case 'Y':
        printf("Deleted\n");
        break;
    case 'n':
    case 'N':
        printf("Kept\n");
        break;
    default:
        printf("Please answer y or n\n");
        break;
    }
    return 0;
}
```

```input
Y
```

```output
Deleted
```

C jumps to the `case` that matches and goes on **from there**. It does not stop at the next `case`. That is why two of
them can share their lines, and why every group ends with `break`, which leaves the `switch`. Forget the first `break`,
and `y` prints both `Deleted` and `Kept`. The compiler warns: `this statement may fall through`. `default` catches
everything else.

A `switch` works for whole numbers and characters. For ranges and decimals use `if`.

## Remember

- `if (condition) { ... } else { ... }` runs one of the two. In a chain, the first true condition wins.
- `==` compares, `=` changes.
- `&&` and, `||` or, `!` not. A range takes two comparisons: `a >= 9 && a < 17`.
- Always write the braces, and end every group in a `switch` with `break`.
- Test the values on the border.
