# Arithmetic

You are splitting a bill of 7 euros between 2 people. A calculator says 3.5. C says 3, and it is not broken. A computer
has two ways of calculating, one for whole numbers and one for decimals, and C picks one by looking at the types. Once
you know the rule, you decide which one you get.

```c run
#include <stdio.h>

int main(void) {
    int apples = 7;
    int children = 2;
    printf("sum        %d\n", apples + children);
    printf("difference %d\n", apples - children);
    printf("product    %d\n", apples * children);
    printf("quotient   %d\n", apples / children);
    printf("remainder  %d\n", apples % children);
    return 0;
}
```

```output
sum        9
difference 5
product    14
quotient   3
remainder  1
```

`*` multiplies and `/` divides. An **expression** such as `apples + children` has a value, and you can use it wherever a
value fits: in `printf`, or on the right side of `=`.

## Whole numbers stay whole

Two `int` values give an `int`. There is no box for the half, so it is dropped. It is not rounded: `7 / 2` is 3 and
`99 / 100` is 0.

`%` gives you what was left over. Seven apples for two children: each gets 3, and 1 remains. Together the two take a
number apart. That is worth more than it looks. Here are 200 minutes, taken apart into hours and minutes:

```c run
#include <stdio.h>

int main(void) {
    int minutes = 200;
    int hours = minutes / 60;
    int rest = minutes % 60;
    printf("%d min = %d h %d min\n", minutes, hours, rest);
    return 0;
}
```

```output
200 min = 3 h 20 min
```

You will meet `%` again and again: `n % 2` is 0 when `n` is even, and `n % 10` is the last digit of a positive number.

## Asking for decimals

If at least one of the two values is a `double`, C converts the other one and calculates with decimals. Predict the
three results:

```c run
#include <stdio.h>

int main(void) {
    int euros = 7;
    int people = 2;
    double a = euros / people;
    double b = euros / 2.0;
    double c = (double)euros / people;
    printf("%.2f %.2f %.2f\n", a, b, c);
    return 0;
}
```

```output
3.00 3.50 3.50
```

The first one catches everybody once. The box on the left is a `double`, so why is the half gone? Because the right side
is worked out first, and there stand two ints. The result is 3, and only then is it put into `a` as 3.0. The type of the
box you store into does not change how the calculation is done.

`2.0` is a `double`, so `b` is right. For `c` we used a **cast**: `(double)euros` takes the value of `euros` and makes a
`double` of it. The variable itself stays an `int`. You need this when both values are int variables and you want the
decimals. Convert before you divide: `(double)(euros / people)` would be too late.

The other way, `(int)3.9` cuts off and gives 3.

## What comes first

As in school, `*`, `/` and `%` come before `+` and `-`, and equals go from left to right. Parentheses win over
everything.

```c run
#include <stdio.h>

int main(void) {
    printf("%d\n", 2 + 3 * 4);
    printf("%d\n", (2 + 3) * 4);
    printf("%d\n", 100 / 10 * 2);
    return 0;
}
```

```output
14
20
20
```

The last one is 20 and not 5: first 100 / 10, then times 2. If you have to think about it, the next reader will too. Add
parentheses.

## Short forms

Changing a variable by some amount is so common that it has its own spelling:

```c
total += 5;   // total = total + 5;
total -= 2;   // total = total - 2;
count++;      // count = count + 1;
count--;      // count = count - 1;
```

`*=`, `/=` and `%=` work the same way.

## When the box is too small

An `int` has 4 bytes, and that is room for a limited range: from -2147483648 to 2147483647, about two billion each way.
What comes after the largest?

```c crash
#include <stdio.h>

int main(void) {
    int views = 2147483647;
    printf("Views: %d\n", views);
    views = views + 1;
    printf("Views: %d\n", views);
    return 0;
}
```

```
main.c:6:11: runtime error: signed integer overflow: 2147483647 + 1 cannot be represented in type 'int'
```

This is **overflow**. The compiler built the program without a word, because it is wrong only while it runs. That is
what "runtime error" means. The message names the line, and even the numbers.

You see it because this app builds your programs with a checker called **UndefinedBehaviorSanitizer**. Without it, C
promises nothing about this line. Usually you would get a large negative number, and the program would happily go on
with it. If your numbers may get this big, use the type `long long`, which goes up to about nine quintillion and is
printed with `%lld`.

Dividing whole numbers by zero is the other forbidden calculation. `cakes / guests` with `guests` at 0 stops with
`runtime error: division by zero`. The same goes for `%`. When a divisor comes from outside, look at it before you use
it.

## Decimals are nearly right

A `double` can hold huge and tiny numbers, but only about 15 digits of them. And it counts in halves, quarters, eighths
and so on, so a number like 0.1 has to be rounded a little:

```c run
#include <stdio.h>

int main(void) {
    printf("%.2f\n", 0.1 + 0.2);
    printf("%.17f\n", 0.1 + 0.2);
    return 0;
}
```

```output
0.30
0.30000000000000004
```

For lengths and temperatures this does not matter. For money it can, which is why many programs count cents in an `int`.

## Remember

- Two ints give an int. The rest is cut off, and `%` gives you that rest.
- `(double)a / b` divides with decimals. Convert before dividing, not after.
- `*`, `/` and `%` come before `+` and `-`. When in doubt, add parentheses.
- An `int` ends at about two billion. Going past it is an error in your program.
- Never divide by a value that could be zero.
