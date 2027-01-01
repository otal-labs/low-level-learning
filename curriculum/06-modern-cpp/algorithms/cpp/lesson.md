# Algorithms

How many loops have you written that look for something, count something, or find the largest? Each was a chance to be
off by one. The library has more than a hundred functions for this work. They are tested, they are fast, and their names
say what the loop is for. To use them, you need one idea first: the **iterator**.

## A place in a container

An iterator is a place in a container. `*it` is what stands there, `++it` goes to the next one. That is what a pointer
into an array does, and for a vector it is little more. For a `map`, `++it` walks through a tree, and you do not notice.

```cpp run
#include <iostream>
#include <vector>

int main() {
    std::vector<int> queue = {41, 42, 43};
    for (auto it = queue.begin(); it != queue.end(); ++it) {
        std::cout << *it << " ";
    }
    std::cout << "\n";
}
```

```output
41 42 43 
```

```memory
{"areas": [
  {"name": "`queue`", "row": true, "cells": [
    {"label": "begin()", "value": "41"},
    {"value": "42"},
    {"value": "43"},
    {"label": "end()", "outside": true}], "note": "Nothing is there at `end()`."}
]}
```

`begin()` is the first place, and `end()` the place **behind** the last one. There is nothing to read at `end()`. This
half-open range makes many things simple: the number of elements in a vector is `end - begin`, and an empty container is
one where both are equal. The range `for` is written with exactly these two.

The algorithms take two iterators, and so most of them work with any container, and with a part of one. Some need more.
`std::sort` jumps back and forth, so it wants a vector or an array, and does not compile for a `std::list`.

## Finding

```cpp run
#include <algorithm>
#include <iostream>
#include <string>
#include <vector>

int main() {
    std::vector<std::string> stops
        = {"Mill", "Harbour", "Castle", "Garden"};

    auto it = std::find(stops.begin(), stops.end(), "Castle");
    if (it != stops.end()) {
        std::cout << "Castle is stop " << it - stops.begin() + 1 << "\n";
    }

    auto longest = std::max_element(stops.begin(), stops.end(),
        [](const auto& a, const auto& b) { return a.size() < b.size(); });
    std::cout << "longest: " << *longest << "\n";

    std::cout << std::any_of(stops.begin(), stops.end(),
        [](const auto& s) { return s[0] == 'G'; }) << "\n";
}
```

```output
Castle is stop 3
longest: Harbour
1
```

An algorithm that looks for something returns an iterator, and `end()` means "not found". Test that before you write
`*it`. The same goes for `max_element` of an empty container. `it - stops.begin()` turns an iterator back into an index.

There is a shorter way to write these calls. Since C++20, each has a sister in `std::ranges` which takes the whole
container: `std::ranges::find(stops, "Castle")`. Use it when you mean everything. The long form is for parts, such as
`stops.begin() + 1, stops.end()`. The next lesson has more of this.

## Removing does not remove

What does this print? Be careful.

```cpp run
#include <algorithm>
#include <iostream>
#include <vector>

int main() {
    std::vector<int> v = {5, 0, 7, 0, 9};
    auto end = std::remove(v.begin(), v.end(), 0);
    std::cout << v.size() << " elements, " << end - v.begin()
              << " wanted\n";
    v.erase(end, v.end());
    std::cout << v.size() << " elements\n";
}
```

```output
5 elements, 3 wanted
3 elements
```

An algorithm sees only two iterators. It does not know the vector and cannot make it shorter. So `std::remove` moves the
elements that stay to the front and returns the place where the rest begins. What stands behind it is of no use any
more. Cutting it off is the work of the vector's own function `erase`. If you ignore the result of `remove`, GCC 13 says
nothing, and your vector ends in leftovers.

For the common case there is one call that does both: `std::erase(v, 0)`, and `std::erase_if(v, f)` with a condition.
`std::unique` works in the same way as `remove`. It drops elements that are equal to their neighbour, so sort first if
you want each value once.

## Searching in something sorted

If the elements are in order, use it. `std::lower_bound` does the binary search you wrote in stage 2 and finds the first
place that is **not less** than the value.

```cpp run
#include <algorithm>
#include <iostream>
#include <vector>

int main() {
    std::vector<int> departures = {605, 640, 712, 745, 830};
    for (int now : {700, 745, 900}) {
        auto next =
            std::lower_bound(departures.begin(), departures.end(), now);
        if (next == departures.end()) {
            std::cout << now << ": no more trains\n";
        } else {
            std::cout << now << ": take the " << *next << "\n";
        }
    }
}
```

```output
700: take the 712
745: take the 745
900: no more trains
```

For a million departures, that takes about twenty steps. It is also the place where a new element has to go so that the
order stays: `v.insert(std::lower_bound(...), value)`. On something that is not sorted, the answer is nonsense, and
nobody tells you.

## Iterators go bad

You know the bug from pointers into a vector. An iterator is no better:

```cpp crash
#include <iostream>
#include <vector>

int main() {
    std::vector<int> v = {4, 8, 15};
    for (auto it = v.begin(); it != v.end(); ++it) {
        if (*it == 8) {
            v.push_back(80);
        }
    }
    std::cout << v.size() << "\n";
}
```

```
ERROR: AddressSanitizer: heap-use-after-free on address 0x…
```

`push_back` moved the elements to a larger piece of memory, and `it` still points at the old one. We say the iterator is
**invalid**. Which operations do that depends on the container:

| Container | When iterators go bad |
| --- | --- |
| `vector` | all of them, when it grows. After `insert` or `erase`: those at and behind the place |
| `map`, `set` | only the one to the element you erase |
| `unordered_map` | all of them, when an insert makes it grow. Pointers to the elements stay good |

A loop that erases while it walks has to continue with what `erase` returns, the place after the erased element: `it =
v.erase(it);`, and `++it` only in the other case. For a vector, write `std::erase_if` instead. It is shorter, and faster
too, because each element moves only once.

## A handful worth knowing

| You want | Look at |
| --- | --- |
| to order | `sort`, `stable_sort` |
| the best ten of a million | `partial_sort`, `nth_element` |
| to test | `all_of`, `any_of`, `none_of`, `count_if` |
| to find | `find`, `find_if`, `lower_bound`, `max_element`, `minmax_element` |
| to make new values from old ones | `transform`, and `accumulate` for a sum (in `<numeric>`) |
| to rearrange | `reverse`, `rotate`, `partition`, `unique` |

`stable_sort` keeps the order of equal elements, which `sort` does not promise. `rotate(first, middle, last)` makes
`middle` the new first. That moves a block from one place in a list to another, a task for which people write
surprisingly many wrong loops.

A plain loop is not forbidden. If the body does three things at once, a loop is clearer than a clever chain. But when
you write one that has a name, use the name.

## Remember

- An iterator is a place. `end()` is behind the last element and must not be read.
- "Not found" is `end()`. Test before you use `*it`.
- `remove` and `unique` only move things to the front. `erase` cuts off the rest, `std::erase_if` does both.
- `lower_bound` finds a place in a *sorted* range in a few steps.
- After changing a vector, old iterators are bad.
