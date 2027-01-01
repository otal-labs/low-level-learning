# Work at compile time

The best check is one that runs before the program does. The best calculation is one that is finished before it starts.
The compiler can do both: run ordinary C++ functions while it translates, put the results into the program, and refuse
to go on if something is not as it should be.

## constexpr

```cpp run
#include <array>
#include <iostream>

constexpr int seconds(int hours, int minutes) {
    return (hours * 60 + minutes) * 60;
}

constexpr int day = seconds(24, 0);

int main() {
    std::array<int, seconds(0, 1)> one_minute{};
    std::cout << day << " " << one_minute.size() << "\n";

    int hours = 0;
    std::cin >> hours;
    std::cout << seconds(hours, 30) << "\n";
}
```

```input
2
```

```output
86400 60
9000
```

The size of an `std::array` has to be known when the program is compiled, and here it comes out of a function call.
**`constexpr`** in front of the function says that it *may* run in the compiler. In front of a variable, it says that
the value *must* be known then. `day` is not calculated when the program starts. It is the number 86400 in the finished
file.

The last call shows that it is still an ordinary function. `hours` comes from the user, so nobody can know it earlier,
and the call happens while the program runs.

What is the difference to `const`? `const` means that you will not change it. Its value may still come from the user.
`constexpr` means that the compiler knows it.

## The compiler as a strict judge

Now the useful part. `static_assert` stops the compilation if something is not true.

```cpp fails
constexpr int seconds(int hours, int minutes) {
    return (hours * 60 + minutes) * 60;
}

static_assert(seconds(1, 0) == 3600);
static_assert(seconds(0, 1) == 1, "one minute has 60 seconds");

int main() {}
```

```
main.cpp:6:29: error: static assertion failed: one minute has 60 seconds
main.cpp:6:29: note: the comparison reduces to '(60 == 1)'
```

The first one was true and cost nothing. The second is false, and there is no program. The compiler even shows both
sides: 60 is not 1. Think about what that means: you can write tests for a `constexpr` function that run each time
anybody compiles, and that nobody can skip.

It is good for assumptions too. Code that only works if an `int` has 32 bits can say so: `static_assert(sizeof(int) ==
4);`. If somebody builds it for a machine where that is wrong, they get a sentence instead of a strange bug.

There is a second benefit. In a constant calculation, the compiler has to notice undefined behaviour, such as an
overflow or an index outside of an array, and refuse it:

```cpp fails
constexpr int doubled(int n) {
    return n * 2;
}

int main() {
    constexpr int big = doubled(2000000000);
    return big > 0 ? 0 : 1;
}
```

```
main.cpp:6:43: error: overflow in constant expression [-fpermissive]
```

At run time you would need the sanitizer to see this, and a test that hits exactly this case.

## What it can do

Nearly everything: loops, `if`, local variables, your own classes with a `constexpr` constructor, `std::array`, most
algorithms, and lambdas. In C++20 even a `std::vector`, as long as it ends before the calculation does. What it cannot
do is reach outside. There is no input, no output, no clock, no file.

That is enough to build tables. A table saves work in a loop that runs millions of times. A byte consists of eight
**bits**, each a 0 or a 1. They work like the digits you know, except that each place is worth twice the one to its
right. So 11 is written 1011: 8 + 2 + 1. The last bit is the remainder when you divide by 2. This table knows for every
byte how many of its bits are 1:

```cpp run
#include <array>
#include <cstdint>
#include <iostream>

constexpr std::array<std::uint8_t, 256> make_bit_counts() {
    std::array<std::uint8_t, 256> counts{};
    for (int byte = 0; byte < 256; byte++) {
        for (int rest = byte; rest != 0; rest /= 2) {
            counts[byte] += rest % 2;
        }
    }
    return counts;
}

constexpr auto bit_counts = make_bit_counts();
static_assert(bit_counts[0] == 0);
static_assert(bit_counts[0b1011] == 3);
static_assert(bit_counts[255] == 8);

int main() {
    std::cout << int{bit_counts[7]} << " " << int{bit_counts[128]} << "\n";
}
```

```output
3 1
```

`0b1011` is a number written in bits. `int{...}` is there because `std::cout` takes a `std::uint8_t` for a character.

The finished program contains 256 bytes, ready to use. In the old days, people wrote a second program that printed such
a table, and copied its output into the code. Then nobody dared to touch it again. Here the table comes with its recipe,
and with three checks.

## How far to go

Compiling takes time, and a calculation in the compiler is much slower than in the program. Use it for constants, small
tables and checks. Do not move your program into the compiler because you can. A good habit is this: write `constexpr`
in front of small functions that only calculate, and give them a few `static_assert`s.

## Optional: when it must happen early

The exercise needs neither this section nor the next. They are here for the day when you meet these words in other
people's code.

`constexpr` for a function is a permission. If you want to insist, there is `consteval`: a function that can **only** run
in the compiler. The best use is for checking what a programmer wrote:

```cpp fails
#include <string_view>

consteval int length_of_code(std::string_view text) {
    if (text.size() != 6) {
        throw "a code has six characters";
    }
    return 6;
}

int main() {
    return length_of_code("3fa9f");
}
```

```
main.cpp:5:9: error: expression '<throw-expression>' is not a constant expression
```

A `throw` in a calculation at compile time never throws. If the compiler gets there, it reports an error, and the place in
the message is the line where your own explanation stands. So a wrong code is found before the program exists. This is how
`std::format` notices that `{:d}` does not fit a string.

## Optional: if constexpr

In a template, you sometimes want to treat one kind of type differently. An ordinary `if` is not enough, because both
branches have to compile for every type. `if constexpr` decides while compiling and drops the other branch:

```cpp run
#include <concepts>
#include <iostream>
#include <string>

template <typename T>
std::string quoted(const T& value) {
    if constexpr (std::integral<T>) {
        return std::to_string(value);
    } else {
        return "\"" + std::string(value) + "\"";
    }
}

int main() {
    std::cout << quoted(12) << " " << quoted("twelve") << "\n";
}
```

```output
12 "twelve"
```

With an ordinary `if`, `quoted("twelve")` would fail, because `std::to_string` has no version for text.

## Remember

- `constexpr` variable: the value is known when compiling. `constexpr` function: it can be used for that, and at run
  time too.
- `static_assert(condition, "text");` stops the compiler if it is false. It costs nothing in the program.
- Undefined behaviour in a constant calculation is a compile error.
- Optional: `consteval` functions run only in the compiler, and `if constexpr` drops the branch that does not fit the type.
