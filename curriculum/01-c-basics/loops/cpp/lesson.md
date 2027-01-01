# Loops

You save 50 euros every month and want to know when you can pay for a 330 euro bicycle. Somebody could add up by hand:
50, 100, 150. The work is always the same line, but you do not know how many times. A **loop** runs the same lines again
and again, as long as a condition is true.

```cpp run
#include <iostream>

int main() {
    int saved = 0;
    int months = 0;
    while (saved < 330) {
        saved += 50;
        ++months;
    }
    std::cout << months << " months, " << saved << " euros\n";
}
```

```output
7 months, 350 euros
```

`while` looks like an `if`, and it begins like one: check the condition, and if it is true, run the braces. The
difference is what comes next. An `if` goes on below. A `while` goes back up and asks again.

The condition is only looked at between two rounds. It does not watch over the lines inside. That is why `saved` ends at
350 and not at 330.

Something inside the loop has to bring the end closer. Take out `saved += 50;` and the condition stays true forever.
That is an **endless loop**. It happens to everybody, and nothing breaks: press Stop, or Ctrl+C in a terminal.

## Counting with `for`

Many loops count. They need a start, a condition and a step, and it is good to see all three in one place:

```cpp run
#include <iostream>

int main() {
    for (int week = 1; week <= 4; ++week) {
        std::cout << "Week " << week << ": " << week * 15 << " km\n";
    }
}
```

```output
Week 1: 15 km
Week 2: 30 km
Week 3: 45 km
Week 4: 60 km
```

`int week = 1` happens once, before everything. Then `week <= 4` is checked before every round, the first one too.
`++week` happens after every round. It is the same as a `while` with the pieces in better places.

`week` belongs to the loop. A variable lives from its declaration to the end of the braces it was declared in, and this
one ends with the loop. If you need it afterwards, declare it before:

```cpp fails
#include <iostream>

int main() {
    for (int week = 1; week <= 4; ++week) {
        std::cout << "Week " << week << "\n";
    }
    std::cout << "Stopped in week " << week << "\n";
}
```

```
main.cpp:7:40: error: 'week' was not declared in this scope
```

The **scope** of a name is the part of the program where it is known. The message is right: here, outside the braces,
nobody has declared `week`.

## One too many, one too few

How often does each of these run?

```cpp
for (int i = 0; i < 5; ++i)     // 0 1 2 3 4        five times
for (int i = 1; i <= 5; ++i)    // 1 2 3 4 5        five times
for (int i = 0; i <= 5; ++i)    // 0 1 2 3 4 5      six times
```

The third is one of the most common mistakes there are, the **off by one**. C++ programmers count from 0 and use
`<`. You will see why when we get to arrays. When you are unsure, do not guess: put in the first and the last value by
hand.

## A loop that runs away

What does this print? The size doubles each time, and a doubled number is never zero or less, so it should go on
forever.

```cpp crash
#include <iostream>

int main() {
    for (int size = 1; size > 0; size *= 2) {
        std::cout << size << "\n";
    }
}
```

```
1073741824
main.cpp:4:39: runtime error: signed integer overflow: 1073741824 * 2 cannot be represented in type 'int'
```

After 31 rounds the box is too small. You met this overflow in the arithmetic lesson. Loops are where it really happens,
because they do a small step very often.

## Reading until there is no more

`while` is right when you do not know the number of rounds beforehand. Here the input decides. In the reading lesson you
learned that `std::cin >> x` counts as true while reading works. That makes a perfect condition.

Run it and type a few numbers, each with Enter. Then press Ctrl+D on an empty line. That says "that was all":

```cpp run
#include <iostream>

int main() {
    int total = 0;
    int amount = 0;
    while (std::cin >> amount) {
        total += amount;
    }
    std::cout << "Total: " << total << "\n";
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

```cpp run
#include <iostream>

int main() {
    for (int day = 1; day <= 31; ++day) {
        if (day % 7 == 0) {
            continue;
        }
        if (day > 9) {
            break;
        }
        std::cout << day << " ";
    }
    std::cout << "\n";
}
```

```output
1 2 3 4 5 6 8 9
```

Day 7 is skipped by `continue`. At day 10 the loop ends, although the condition would allow 31.

There is a third kind of loop, `do { ... } while (condition);`, which checks at the end. Its lines run at least once. It
is rare, and good for a question that you have to ask before you can judge the answer.

## A loop in a loop

The braces of a loop can hold anything, so also another loop. The inner one runs from start to end in every single round
of the outer one.

```cpp run
#include <iostream>

int main() {
    for (int row = 1; row <= 3; ++row) {
        for (int seat = 1; seat <= 4; ++seat) {
            std::cout << row << "-" << seat << " ";
        }
        std::cout << "\n";
    }
}
```

```output
1-1 1-2 1-3 1-4
2-1 2-2 2-3 2-4
3-1 3-2 3-3 3-4
```

Three rows with four seats each: the inner line runs twelve times. The `"\n"` is printed behind the inner braces, so it
happens once per row. Move it inside and every seat gets its own line. With nested loops, ask yourself which braces a
line stands in.

## Remember

- `while` checks, runs, and goes back to the check. Something inside has to end it.
- `for (start; condition; step)` is for counting. `i = 0; i < n` runs n times.
- `while (std::cin >> x)` reads until nothing is left.
- Totals are declared before the loop.
- `break` leaves the loop, `continue` goes to the next round.
