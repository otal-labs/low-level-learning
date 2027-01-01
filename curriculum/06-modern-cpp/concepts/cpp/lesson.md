# Concepts

A template accepts every type and hopes for the best. If the type does not fit, the error appears deep inside the body,
in code the caller never wrote. The missing piece is a condition at the door: *only types that can be compared*, *only
numbers*. Since C++20 you can write it down. It is called a **concept**.

## A condition at the door

```cpp run
#include <concepts>
#include <iostream>

template <std::integral T>
T round_up(T value, T step) {
    return (value + step - 1) / step * step;
}

int main() {
    std::cout << round_up(17, 5) << " " << round_up(40L, 8L) << "\n";
}
```

```output
20 40
```

Where `typename` used to stand, there is now `std::integral`. It means: `T` may be any type of whole number, and nothing
else. The formula needs this, because it relies on a division that drops the rest. With `double`, it would compile and
give wrong answers. Now it does not compile:

```cpp fails
#include <concepts>
#include <iostream>

template <std::integral T>
T round_up(T value, T step) {
    return (value + step - 1) / step * step;
}

int main() {
    std::cout << round_up(17.5, 5.0) << "\n";
}
```

```
main.cpp:10:26: error: no matching function for call to 'round_up(double, double)'
main.cpp:5:3: note: constraints not satisfied
/usr/include/c++/13/concepts:100:13:   required for the satisfaction of 'integral<T>' [with T = double]
```

The error stands in *your* line, line 10, and it says which condition failed and for which type. The body was not even
looked at. The library brings many of these conditions, most of them in `<concepts>`:

| Concept | The type |
| --- | --- |
| `std::integral` | is a whole number |
| `std::floating_point` | is `float`, `double` or `long double` |
| `std::equality_comparable` | has `==` |
| `std::totally_ordered` | has `==`, `<` and the others |
| `std::copyable`, `std::movable` | can be copied, can be moved |
| `std::same_as<int>` | is exactly `int` |
| `std::invocable<int>` | can be called with an `int` |

## Your own concept

Suppose you print bills. An article has a price, and so has a ticket, and a repair. They have nothing in common except
that you can ask each of them what it costs. That is what your template needs, so write it down:

```cpp run
#include <concepts>
#include <iostream>
#include <vector>

template <typename T>
concept Priced = requires(const T& item) {
    { item.cents() } -> std::convertible_to<int>;
};

struct Ticket {
    int cents() const { return 250; }
};

struct Repair {
    int minutes = 0;
    int cents() const { return 1500 + minutes * 80; }
};

template <Priced T>
int total(const std::vector<T>& items) {
    int sum = 0;
    for (const T& item : items) {
        sum += item.cents();
    }
    return sum;
}

int main() {
    std::cout << total(std::vector<Ticket>(3)) << "\n";
    std::cout << total(std::vector<Repair>{{10}, {45}}) << "\n";
    std::cout << Priced<Ticket> << Priced<int> << "\n";
}
```

```output
750
7400
10
```

Read the definition like this: "`T` is `Priced` if, given a `const T&` called `item`, the expression `item.cents()`
compiles and gives something that can become an `int`." Nothing in the braces is ever run. The compiler only asks
whether it *would* compile.

A concept is a question with the answer yes or no. That is why the last line can print it. `Ticket` never says that it
is `Priced`. It has the function, so it is.

Several requirements stand below each other:

```cpp
template <typename T>
concept Stock = requires(T& box, int n) {
    box.add(n);                                   // this has to compile
    { box.count() } -> std::same_as<int>;   // and this has to give an int
    requires sizeof(T) <= 64;                     // and this has to be true
};
```

And concepts combine with `&&` and `||`: `concept Number = std::integral<T> || std::floating_point<T>;`.

## Four ways to write the same

You will meet all of these. They mean the same.

```cpp
template <Priced T>
int total(const std::vector<T>& items);

template <typename T>
    requires Priced<T>
int total(const std::vector<T>& items);

template <typename T>
int total(const std::vector<T>& items) requires Priced<T>;

int cost(const Priced auto& item);   // for a parameter that is the T itself
```

The first is the usual one. The second is for conditions that involve more than one type or need `&&`. The last is short
and good for small functions.

## Choosing between two functions

Conditions do more than refuse. They can choose. With two functions of the same name, the compiler takes the one whose
condition fits. If both fit, it takes the one that demands the same as the other and something on top. If neither does,
the call is an error.

```cpp run
#include <concepts>
#include <iostream>
#include <string>

std::string show(std::integral auto value) {
    return std::to_string(value);
}

std::string show(std::floating_point auto value) {
    return "about " + std::to_string(static_cast<int>(value + 0.5));
}

std::string show(bool value) {
    return value ? "yes" : "no";
}

int main() {
    std::cout << show(7) << ", " << show(2.7) << ", " << show(true) << "\n";
}
```

```output
7, about 3, yes
```

`bool` counts as `std::integral` too. An ordinary function that fits exactly is preferred to a template, so `show(true)`
still finds the last one.

## What a concept cannot say

`std::totally_ordered` checks that `<` exists. It cannot check that `<` makes sense. If your `<` says that `a < b` and
`b < a` are both true, the concept is satisfied and sorting goes wrong. A concept describes what can be *written*. What
it *means* is still a promise between people.

Do not demand more than you use, either. If the body only calls `==`, ask for `std::equality_comparable` and not for
`std::totally_ordered`. And a template that is used with one type needs no concept. It does not even need to be a
template.

You can test a concept without calling anything. `static_assert(Priced<Ticket>);` in your code makes the compiler check
the statement and stop if it is false. That is a good line to have next to a type which is meant to fit: if somebody
renames `cents`, the message appears there.

## Remember

- `template <std::integral T>` refuses other types at the call, with a short error.
- `concept Name = requires(T x) { x.f(); };` is true if this would compile for `T`.
- `{ x.f() } -> std::convertible_to<int>;` also checks what comes back.
- Two functions can differ by their concepts, and the one that fits better is taken.
- `static_assert(Name<Type>);` checks a type where you define it.
