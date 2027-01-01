# Arrays and vectors

You measure how long your way to work takes, every morning. In the loops lesson you added numbers up while they came in
and forgot each one right away. But "how many days were worse than usual?" needs a second look at the numbers, so they
have to be kept. And you do not know how many there will be. C++ has a type for this. A **vector** is a row of boxes
with one name, and it grows.

```cpp run
#include <iostream>
#include <vector>

int main() {
    std::vector<int> minutes = {31, 28, 45};
    minutes.push_back(30);
    minutes[1] = 29;

    std::cout << "First: " << minutes[0] << "\n";
    std::cout << "Second: " << minutes[1] << "\n";
    std::cout << "Days: " << minutes.size() << "\n";
}
```

```output
First: 31
Second: 29
Days: 4
```

`std::vector<int>` is the type, and the part in angle brackets says what is in the boxes. `push_back` adds one box at
the end. `size()` tells you how many there are. The dot means "do this with that vector": it calls a function that
belongs to `minutes`.

In `minutes[1]` the number is the **index**, and the whole thing behaves like any int variable.

## Why it starts at 0

The values stand in memory side by side, with nothing between them:

```memory
{"areas": [
  {"name": "`minutes`", "array": ["31", "29", "45", "30"], "note": "`minutes.size()` is 4"}
]}
```

An index says how many boxes to walk from the start. For the first box you walk none, so it is 0. Four boxes have the
indexes 0 to 3, and there is no box 4.

## Walking through

If you want every value and do not care about its number, say just that:

```cpp run
#include <iostream>
#include <vector>

int main() {
    const std::vector<int> minutes = {31, 29, 45, 30};
    int total = 0;
    for (int value : minutes) {
        total += value;
    }
    std::cout << "Total: " << total << "\n";
}
```

```output
Total: 135
```

Read it as "for each value in minutes". In every round `value` is a copy of the next one. There is no index, so there is
none to get wrong. This is the **range for**, and it is the loop you should reach for first.

When you do need the number of a box, count:

```cpp run
#include <iostream>
#include <vector>

int main() {
    const std::vector<int> minutes = {31, 29, 45, 30};
    std::size_t slowest = 0;
    for (std::size_t i = 1; i < minutes.size(); ++i) {
        if (minutes[i] > minutes[slowest]) {
            slowest = i;
        }
    }
    std::cout << "Day " << slowest + 1 << ": " << minutes[slowest]
              << " min\n";
}
```

```output
Day 3: 45 min
```

`slowest` holds an index, not a time. From the index you can always get the value, but not the other way round. The
`+ 1` is there because people count days from 1. Do that only when printing.

`std::size_t` is the type of sizes and indexes. It is a whole number that is never negative. If you write `int i` here,
the compiler warns about a `comparison of integer expressions of different signedness`: one side can be negative, the
other cannot. Never negative has a trap of its own. For an empty vector, `minutes.size() - 1` is not -1 but an enormous
number. Ask `minutes.empty()` first.

## One step too far

Change `<` to `<=` and the loop asks for a box that is not there.

```cpp crash
#include <iostream>
#include <vector>

int main() {
    const std::vector<int> minutes = {31, 29, 45, 30};
    int total = 0;
    for (std::size_t i = 0; i <= minutes.size(); ++i) {
        total += minutes[i];
    }
    std::cout << total << "\n";
}
```

The program is stopped with one long line. Its end is what you need:

```
Assertion '__n < this->size()' failed.
```

Read `__n` as "your index". It has to be less than the size, and it was not. This check is switched on in this app. In a
program that is built for speed, `[]` checks nothing: it reads the bytes behind the vector, whatever they are, and your
total is quietly wrong. Writing there is worse, because it changes something that belongs to somebody else. If an index
comes from outside, use `minutes.at(i)`. It always checks, and stops the program when the box does not exist.

## Reading until there is no more

You do not need to know the number of values. Read one, add it, repeat:

```cpp run
#include <iostream>
#include <vector>

int main() {
    std::vector<int> minutes;
    int value = 0;
    while (std::cin >> value) {
        minutes.push_back(value);
    }

    std::cout << minutes.size() << " days, backwards:";
    for (std::size_t i = minutes.size(); i > 0; --i) {
        std::cout << " " << minutes[i - 1];
    }
    std::cout << "\n";
}
```

```input
31 29 45
```

```output
3 days, backwards: 45 29 31
```

`std::vector<int> minutes;` is empty, and that is a good first value. The loop backwards counts from the size down to 1
and uses `i - 1`. With `i >= 0` as the condition it would never end, because a `std::size_t` is always at least 0.

## Giving a vector to a function

A parameter is a copy. For an int that costs nothing, but nobody wants to copy a million values to add them up. An `&`
after the type changes this:

```cpp run
#include <iostream>
#include <vector>

int sum(const std::vector<int>& values) {
    int total = 0;
    for (int value : values) {
        total += value;
    }
    return total;
}

void clear_all(std::vector<int>& values) {
    for (int& value : values) {
        value = 0;
    }
}

int main() {
    std::vector<int> minutes = {31, 29, 45};
    std::cout << sum(minutes) << "\n";
    clear_all(minutes);
    std::cout << sum(minutes) << "\n";
}
```

```output
105
0
```

`std::vector<int>&` is a **reference**: another name for the caller's vector, not a new one. `clear_all` changes the
original. `sum` has `const` in front, which means "I use yours, and I promise only to look". The compiler holds it to
that promise. The same `&` works in the range for: `int& value` is the box itself, and `int value` a copy of what is in
it.

For a vector as a parameter, `const std::vector<int>&` is the normal way. Without `const` and `&` you copy it. There is
much more to say about references, and a later stage does.

## When the size never changes

A week always has seven days. `std::array` has a fixed size that is part of its type. Everything else you know works the
same way, apart from `push_back`:

```cpp run
#include <array>
#include <iostream>

int main() {
    std::array<int, 7> opening_hours = {8, 8, 8, 8, 10, 4};
    std::cout << opening_hours.size() << " " << opening_hours[6] << "\n";
}
```

```output
7 0
```

There are seven boxes and six values, and the one you did not mention is 0. You will also see the array from C,
`int hours[7]`. It does not know its own size and cannot be copied with `=`, so take `std::array` or, nearly always, a
vector.

## Remember

- `std::vector<int> v;` starts empty, `v.push_back(x)` adds, `v.size()` counts.
- The indexes go from 0 to `v.size() - 1`. Use `std::size_t` for them.
- `for (int value : v)` when you want every value and no index.
- `v[i]` may not check. `v.at(i)` always does.
- Hand a vector over as `const std::vector<int>&`, or without `const` if the function has to change it.
