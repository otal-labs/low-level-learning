# Decisions

A heating system reads the temperature and has to do something about it: heat, cool, or leave things alone. A program
that always runs the same lines from top to bottom cannot do that. It has to look at a value and then choose which lines
to run. You saw a first `if` when you checked your input. Here is the whole tool.

Run this a few times, with 15, with 19 and with 23.

```cpp run
#include <iostream>

int main() {
    double degrees = 0;
    std::cin >> degrees;

    if (degrees < 19) {
        std::cout << "Heating on\n";
    } else {
        std::cout << "Heating off\n";
    }
    std::cout << "Next look in ten minutes\n";
}
```

```input
15
```

```output
Heating on
Next look in ten minutes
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

What did the program say for 19? Heating off, because 19 is not smaller than 19. Most mistakes in conditions sit exactly
on the border, so always try the border itself.

The answer to a comparison is a `bool`, the type with the two values `true` and `false`.

## More than two ways

Hang one `if` on the `else` of another, and you get a list of questions. Predict what happens at 26 degrees:

```cpp run
#include <iostream>

int main() {
    double degrees = 0;
    std::cin >> degrees;

    if (degrees < 5) {
        std::cout << "Frost warning\n";
    } else if (degrees < 19) {
        std::cout << "Heat\n";
    } else if (degrees < 25) {
        std::cout << "Leave it\n";
    } else {
        std::cout << "Cool\n";
    }
}
```

```input
26
```

```output
Cool
```

The questions are asked from top to bottom, and the first true one wins. The rest is skipped. This is why `degrees < 25`
does not have to say "and at least 19": anything colder has been dealt with already. It also means that the order
matters. With `degrees < 25` in the first place, you would never see a frost warning.

## `=` is not `==`

One `=` puts a value into a box. Two compare. If you mix them up, the program still compiles:

```cpp
if (mode = 2) {
    std::cout << "Night mode\n";
}
```

This puts 2 into `mode`, whatever was there, and then asks whether 2 is true. A number used as a condition is false when
it is zero and true otherwise. So the condition is always true, and your variable is ruined as well. The compiler has a
suspicion:

```
warning: suggest parentheses around assignment used as truth value
```

Read that as "did you mean `==`?" It is one of the most useful warnings there are. And if `mode` is `const`, the mistake
becomes an error. That is one more reason to write `const` wherever you can.

## And, or, not

You can join conditions. `&&` is **and**: both have to be true. `||` is **or**: at least one has to be true. `!`
is **not** and turns the answer around.

```cpp run
#include <iostream>

int main() {
    const int hour = 14;
    const bool window_open = true;
    const bool daytime = hour >= 7 && hour < 22;

    if (daytime && !window_open) {
        std::cout << "Heating allowed\n";
    } else {
        std::cout << "Heating blocked\n";
    }
}
```

```output
Heating blocked
```

A condition is an expression like any other, so you can keep its answer in a `bool`. A good name for it makes the `if`
below read like a sentence.

In a maths book you would write 7 ≤ hour < 22. In C++ you have to ask two questions and join them. `7 <= hour < 22`
compiles, with a warning, and is always true: first comes `7 <= hour`, which gives true or false, and that counts as 1
or 0. Then this 1 or 0 is compared with 22.

There is one more thing to know about `&&`. If the left side is false, the right side is not looked at, because the
answer is settled. That lets you guard a dangerous calculation: `rooms != 0 && total / rooms > 10` never divides by
zero.

## Printing an answer

You want to see what a comparison gives, so you print it:

```cpp fails
#include <iostream>

int main() {
    const int mode = 2;
    std::cout << "Night: " << mode == 2 << "\n";
}
```

```
main.cpp:5:41: error: invalid operands of types 'int' and 'const char [2]' to binary 'operator<<'
```

`<<` is worked out before `==`. So the compiler reads it as: print `mode`, compare the result of that with `2 << "\n"`.
The message talks about the last part, a number and a piece of text with `<<` between them. Put parentheses around the
comparison, `<< (mode == 2) <<`, and it prints 1.

## A small choice inside an expression

Often you only want to pick one of two values. For that there is a short form:

```cpp run
#include <iostream>

int main() {
    const double degrees = 21;
    const int fan = degrees > 25 ? 3 : 1;
    std::cout << "Fan " << fan << ", door " << (fan > 1 ? "shut" : "open")
              << "\n";
}
```

```output
Fan 1, door open
```

Read `degrees > 25 ? 3 : 1` as a question with two answers. Is it warmer than 25? Then 3, otherwise 1. Use it when it
fits on a line and both answers are short. For everything else, `if` is clearer.

## One value, many cases

When you compare one value with a list of fixed ones, `switch` says so more clearly:

```cpp run
#include <iostream>

int main() {
    char key = ' ';
    std::cin >> key;

    switch (key) {
    case '+':
        std::cout << "Warmer\n";
        break;
    case '-':
        std::cout << "Colder\n";
        break;
    case 'q':
    case 'Q':
        std::cout << "Goodbye\n";
        break;
    default:
        std::cout << "Keys are + - q\n";
        break;
    }
}
```

```input
Q
```

```output
Goodbye
```

The program jumps to the `case` that matches and goes on **from there**. It does not stop at the next `case`. That is
why two of them can share their lines, and why every group ends with `break`, which leaves the `switch`. Forget the
first `break`, and `+` prints both `Warmer` and `Colder`. The compiler warns: `this statement may fall through`.
`default` catches everything else.

A `switch` works for whole numbers and characters. For ranges and decimals use `if`.

## Always write the braces

If only one instruction belongs to an `if`, C++ lets you leave out the braces. Do not. Spaces mean nothing to the
compiler, so a second line that you add later looks as if it belonged to the `if`, and runs every time.

## Remember

- `if (condition) { ... } else { ... }` runs one of the two. In a chain, the first true condition wins.
- `==` compares, `=` changes.
- `&&` and, `||` or, `!` not. A range takes two comparisons: `a >= 7 && a < 22`.
- Put parentheses around a comparison that you print, and end every group in a `switch` with `break`.
- Test the values on the border.
