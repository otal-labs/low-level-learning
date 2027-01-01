# Arithmetic

A cable is 7 metres long, and you cut it into 2 equal pieces. A calculator says 3.5. C++ may say 3, and it is not
broken. A computer has two ways of calculating, one for whole numbers and one for decimals, and C++ picks one by looking
at the types. Once you know the rule, you decide which one you get.

```cpp run
#include <iostream>

int main() {
    int length = 7;
    int pieces = 2;
    std::cout << "sum        " << length + pieces << "\n";
    std::cout << "difference " << length - pieces << "\n";
    std::cout << "product    " << length * pieces << "\n";
    std::cout << "quotient   " << length / pieces << "\n";
    std::cout << "remainder  " << length % pieces << "\n";
}
```

```output
sum        9
difference 5
product    14
quotient   3
remainder  1
```

`*` multiplies and `/` divides. An **expression** such as `length + pieces` has a value, and you can use it wherever a
value fits: behind `<<`, or on the right side of `=`.

## Whole numbers stay whole

Two `int` values give an `int`. There is no box for the half, so it is dropped. It is not rounded: `7 / 2` is 3 and
`99 / 100` is 0.

`%` gives you what was left over: two pieces of 3 metres, and 1 metre remains. Together the two take a number apart.
Here are 500 seconds, taken apart into minutes and seconds:

```cpp run
#include <format>
#include <iostream>

int main() {
    int seconds = 500;
    std::cout << std::format("{} s = {} min {} s\n",
                             seconds, seconds / 60, seconds % 60);
}
```

```output
500 s = 8 min 20 s
```

You will meet `%` again and again: `n % 2` is 0 when `n` is even, and `n % 10` is the last digit of a positive number.

## Asking for decimals

If at least one of the two values is a `double`, C++ converts the other one and calculates with decimals. Predict the
three results:

```cpp run
#include <iostream>

int main() {
    int length = 7;
    int pieces = 2;
    double a = length / pieces;
    double b = length / 2.0;
    double c = static_cast<double>(length) / pieces;
    std::cout << a << " " << b << " " << c << "\n";
}
```

```output
3 3.5 3.5
```

The first one catches everybody once. The box on the left is a `double`, so why is the half gone? Because the right side
is worked out first, and there stand two ints. The result is 3, and only then is it put into `a`. The type of the box
you store into does not change how the calculation is done.

`2.0` is a `double`, so `b` is right. For `c` we used a **cast**: `static_cast<double>(length)` takes the value of
`length` and makes a `double` of it. The variable itself stays an `int`. Convert before you divide.
`static_cast<double>(length / pieces)` would be too late.

It is a lot to type, and that is intended. A cast is a place where you overrule the types, and it should be visible. You
will also see the short form from C, `(double)length`. It does the same here, but it accepts far stranger conversions
without complaint, so C++ programmers avoid it.

## What comes first

As in school, `*`, `/` and `%` come before `+` and `-`, and equals go from left to right. Parentheses win over
everything. `100 / 10 * 2` is 20: first the division, then times 2. If you have to think about it, the next reader will
too. Add parentheses.

One thing has a trap in it. `<<` is an operator as well, and it comes after `+` and `*`. That is why
`std::cout << a + b` prints the sum. But comparisons come after `<<`, so later, when you print one, put it in
parentheses.

## Short forms

Changing a variable by some amount is so common that it has its own spelling:

```cpp
total += 5;   // total = total + 5;
total -= 2;   // total = total - 2;
++count;      // count = count + 1;
--count;      // count = count - 1;
```

`*=`, `/=` and `%=` work the same way. You will also see `count++`. On a line of its own it does the same.

## When the box is too small

An `int` has 4 bytes, and that is room for a limited range. The library can tell you which:

```cpp crash
#include <iostream>
#include <limits>

int main() {
    int views = std::numeric_limits<int>::max();
    std::cout << "Views: " << views << "\n";
    views = views + 1;
    std::cout << "Views: " << views << "\n";
}
```

```
Views: 2147483647
main.cpp:7:11: runtime error: signed integer overflow: 2147483647 + 1 cannot be represented in type 'int'
```

This is **overflow**. The compiler built the program without a word, because it is wrong only while it runs. That is
what "runtime error" means. The message names the line, and even the numbers.

You see it because this app builds your programs with a checker called **UndefinedBehaviorSanitizer**. Without it, C++
promises nothing about this line. Usually you would get a large negative number, and the program would happily go on
with it. If your numbers may get past two billion, use the type `long long`, which goes up to about nine quintillion.

Dividing whole numbers by zero is the other forbidden calculation: `length / pieces` with `pieces` at 0 stops with
`runtime error: division by zero`. The same goes for `%`. When a divisor comes from outside, look at it before you use
it.

## Decimals are nearly right

A `double` can hold huge and tiny numbers, but only about 15 digits of them. And it counts in halves, quarters, eighths
and so on, so a number like 0.1 has to be rounded a little:

```cpp run
#include <format>
#include <iostream>

int main() {
    double sum = 0.1 + 0.2;
    std::cout << sum << "\n";
    std::cout << std::format("{:.17f}\n", sum);
}
```

```output
0.3
0.30000000000000004
```

`std::cout` shows at most six digits, so it hides the difference. For lengths and temperatures this does not matter. For
money it can, which is why many programs count cents in an `int`.

## Remember

- Two ints give an int. The rest is cut off, and `%` gives you that rest.
- `static_cast<double>(a) / b` divides with decimals. Convert before dividing, not after.
- `*`, `/` and `%` come before `+` and `-`. When in doubt, add parentheses.
- An `int` ends at about two billion. Going past it is an error in your program.
- Never divide by a value that could be zero.
