# Ranges

"Take the measurements, leave out the broken ones, convert the rest to Fahrenheit, and give me the first three." With
the algorithms from the last lesson, each step needs a loop or a new vector for what is in between. With **ranges**, you
write the sentence down as it is, and no vector in between is made.

```cpp run
#include <iostream>
#include <ranges>
#include <vector>

int main() {
    std::vector<int> celsius = {21, -999, 18, 25, -999, 30, 12};
    auto good = [](int c) { return c != -999; };
    auto to_fahrenheit = [](int c) { return c * 9 / 5 + 32; };

    for (int f : celsius | std::views::filter(good)
            | std::views::transform(to_fahrenheit) | std::views::take(3)) {
        std::cout << f << "\n";
    }
}
```

```output
69
64
77
```

Read `|` as "and then". On the left stands a **range**: anything with a `begin` and an `end`, such as a vector, a string
or a map. Each `std::views::...` puts a small lens in front of it, a **view**. `filter` lets through what the function
says yes to, `transform` applies a function to each element, `take(3)` stops after three.

The vector is not changed. A view owns nothing. It only knows where to look, like `std::span` and `std::string_view`.

## Nothing happens until you ask

When does the work get done? The next program tells you. Predict the order of the lines.

```cpp run
#include <iostream>
#include <ranges>
#include <vector>

int main() {
    std::vector<int> v = {1, 2, 3, 4, 5, 6};
    auto even = [](int x) {
        std::cout << "  test " << x << "\n";
        return x % 2 == 0;
    };
    auto square = [](int x) {
        std::cout << "  square " << x << "\n";
        return x * x;
    };

    auto view = v | std::views::filter(even)
        | std::views::transform(square) | std::views::take(1);
    std::cout << "the view is ready\n";
    for (int x : view) {
        std::cout << "got " << x << "\n";
    }
}
```

```output
the view is ready
  test 1
  test 2
  square 2
got 4
  test 3
  test 4
```

Making the view tests nothing and squares nothing. Views are **lazy**. The loop asks for one element, and only then does
the pipeline run, for that one element, from the source through every step. You might expect the test of all six first
and then the squares. Instead, each number goes the whole way before the next one starts, and 5 and 6 were never looked
at.

Why were 3 and 4 tested, after the one result was there? The loop moves on before it asks whether it is done. Moving on
means that `filter` looks for its next even number, and only then does `take` say that one was enough. Nothing was
squared for it. If a step is expensive, remember that a `filter` may look one element further than you need.

This has three consequences:

- A pipeline costs no memory, however long the data is.
- You can have a source without an end, such as `std::views::iota(1)`, which counts 1, 2, 3 and so on for ever, as long
  as something later stops it.
- If you walk through a view twice, the work is done twice. If it is expensive, keep the result.

## Useful lenses

```cpp run
#include <iostream>
#include <map>
#include <ranges>
#include <string>
#include <vector>

int main() {
    std::map<std::string, int> stock
        = {{"bolt", 40}, {"nut", 0}, {"screw", 7}};
    for (const std::string& name : stock | std::views::keys) {
        std::cout << name << " ";
    }
    std::cout << "\n";

    std::vector<int> days = {3, 0, 0, 5, 1, 9};
    for (int d : days | std::views::drop(1)
            | std::views::drop_while([](int x) { return x == 0; })) {
        std::cout << d << " ";
    }
    std::cout << "\n";

    for (int i : std::views::iota(1, 6) | std::views::reverse) {
        std::cout << i << " ";
    }
    std::cout << "\n";
}
```

```output
bolt nut screw 
5 1 9 
5 4 3 2 1 
```

| View | What comes out |
| --- | --- |
| `filter(f)`, `transform(f)` | those that pass, the results |
| `take(n)`, `drop(n)` | the first n, everything after the first n |
| `take_while(f)`, `drop_while(f)` | up to the first no, from the first no on |
| `reverse` | from back to front |
| `keys`, `values` | one half of the pairs of a map |
| `iota(a, b)` | the numbers from a up to, but without, b |

`drop_while` and `filter` are easy to mix up. `drop_while` stops testing after the first no. A 0 further back stays in.

## Algorithms on whole ranges

You have seen `std::ranges::find(stops, "Castle")`. These sisters of the algorithms can do one thing more: they take a
**projection**, which says what part of each element to look at.

```cpp run
#include <algorithm>
#include <iostream>
#include <string>
#include <vector>

struct Runner {
    std::string name;
    int seconds = 0;
};

int main() {
    std::vector<Runner> runners = {{"Dana", 310}, {"Bob", 295},
        {"Chidi", 330}};
    std::ranges::sort(runners, {}, &Runner::seconds);
    std::cout << runners.front().name << "\n";
    std::ranges::sort(runners, std::ranges::greater{}, &Runner::name);
    std::cout << runners.front().name << "\n";
    std::cout << std::ranges::count_if(runners,
        [](int s) { return s > 300; }, &Runner::seconds) << "\n";
}
```

```output
Bob
Dana
2
```

`&Runner::seconds` means "the member `seconds` of whatever runner I give you". The `{}` stands for the usual order, `<`.
No lambda with `a` and `b` is needed, and so there is none in which you could write `a` twice.

## Keeping the result

In C++20 there is no single call that makes a vector out of a view. (The next version of the language has
`std::ranges::to`.) Give the vector both ends, or add in a loop:

```cpp run
#include <iostream>
#include <ranges>
#include <vector>

int main() {
    std::vector<int> v = {5, 12, 8, 20};
    auto large = v | std::views::filter([](int x) { return x >= 10; });
    std::vector<int> kept(large.begin(), large.end());
    v[1] = 0;
    std::cout << kept.size() << " kept\n";
}
```

```output
2 kept
```

## A view without its data

A view that outlives what it looks at is a bug you know by now. The type of a pipeline is too long to write down, so
this function has `auto` as its return type. The compiler takes the type from the `return`.

```cpp crash
#include <iostream>
#include <ranges>
#include <vector>

auto large_ones(const std::vector<int>& v) {
    return v | std::views::filter([](int x) { return x > 10; });
}

int main() {
    auto view = large_ones({5, 12, 20});
    for (int x : view) {
        std::cout << x << "\n";
    }
}
```

```
ERROR: AddressSanitizer: stack-use-after-scope on address 0x…
```

The vector in the call was a temporary and ended at the semicolon. The view was returned and still looks at it. So
return a vector from a function, and use views inside of one.

The library catches some of these for you. An algorithm that would return an iterator into a temporary returns a
`std::ranges::dangling` instead, a type you can do nothing with:

```cpp fails
#include <algorithm>
#include <iostream>
#include <vector>

std::vector<int> read() { return {4, 8, 15}; }

int main() {
    auto it = std::ranges::find(read(), 8);
    std::cout << *it << "\n";
}
```

```
main.cpp:9:18: error: no match for 'operator*' (operand type is 'std::ranges::dangling')
```

If you ever see the word `dangling` in an error, keep the container in a variable first.

One more trap: do not change elements through a `filter` in such a way that they would no longer pass. The filter has
already decided about them, and the standard calls this undefined.

## When to use them

A pipeline is good when the steps are simple and each has a name. It reads from left to right, like the task. If you
need the index, two results at once, or a decision that depends on earlier elements, take a loop. And expect long error
messages: when a pipeline does not compile, build it up again one `|` at a time.

## Remember

- `data | std::views::filter(f) | std::views::transform(g)`: a sentence, and no copy in between.
- Views are lazy. Each element goes the whole way when somebody asks for it.
- `std::ranges::sort(v, {}, &T::member)` sorts by a member.
- To keep the result, make a vector from `begin()` and `end()`.
- A view owns nothing. Do not return one that looks at a local variable or a temporary.
