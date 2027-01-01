# Quick sort and the library

Merge sort splits without looking and does the work when it joins. You can also turn that around: do the work while
splitting, so that nothing is left to join. Put all small values on the left and all large ones on the right. Then sort
both sides. The result is in order, and it needed no second vector.

What is small and what is large? Take one of the values as the measure. It is called the **pivot**.

## Partitioning

Here the last value is the pivot. The function moves everything smaller to the left, puts the pivot behind it, and
returns where the pivot ended up:

```cpp run
#include <iostream>
#include <utility>
#include <vector>

std::size_t partition(std::vector<int>& values, std::size_t from,
        std::size_t to) {
    const int pivot = values[to - 1];
    std::size_t border = from;
    for (std::size_t i = from; i < to - 1; ++i) {
        if (values[i] < pivot) {
            std::swap(values[i], values[border]);
            ++border;
        }
    }
    std::swap(values[border], values[to - 1]);
    return border;
}

int main() {
    std::vector<int> depths = {60, 15, 80, 20, 95, 30, 50};
    const std::size_t place = partition(depths, 0, depths.size());
    for (int value : depths) {
        std::cout << value << " ";
    }
    std::cout << "\npivot is at " << place << "\n";
}
```

```output
15 20 30 50 95 80 60 
pivot is at 3
```

During the loop the vector has three zones. This is the picture to keep in mind:

```memory
{"areas": [
  {"row": true, "cells": [
    {"label": "from", "value": "smaller than pivot"},
    {"label": "border", "value": "not smaller"},
    {"label": "i", "value": "not looked at yet"},
    {"label": "to - 1", "value": "pivot"}]}
]}
```

When `values[i]` is small, it changes places with the first of the "not smaller" ones, and the border moves one to the
right. At the end the pivot changes places with the value at the border.

Now 50 is at index 3, with 3 smaller values before it and 3 larger ones after it. So this is where it stays forever. The
sides are not sorted yet, but nothing has to cross the pivot any more.

## The rest is recursion

Before you run this, guess: the values are already sorted. Which of the two pivots gets along better with that?

```cpp run
#include <iostream>
#include <utility>
#include <vector>

// Sorts from..to and returns the number of comparisons.
int quick_sort(std::vector<int>& v, std::size_t from, std::size_t to,
        bool use_middle) {
    if (to - from < 2) {
        return 0;
    }
    if (use_middle) {
        std::swap(v[from + (to - from) / 2], v[to - 1]);
    }
    int steps = 0;
    std::size_t border = from;
    for (std::size_t i = from; i < to - 1; ++i) {
        ++steps;
        if (v[i] < v[to - 1]) {
            std::swap(v[i], v[border]);
            ++border;
        }
    }
    std::swap(v[border], v[to - 1]);
    steps += quick_sort(v, from, border, use_middle);
    steps += quick_sort(v, border + 1, to, use_middle);
    return steps;
}

int main() {
    std::vector<int> sorted;
    for (int i = 0; i < 1000; ++i) {
        sorted.push_back(i);
    }
    std::cout << "last value as pivot: "
              << quick_sort(sorted, 0, sorted.size(), false) << "\n";
    std::cout << "middle as pivot:     "
              << quick_sort(sorted, 0, sorted.size(), true) << "\n";
}
```

```output
last value as pivot: 499500
middle as pivot:     7987
```

The pivot belongs to neither side. That is why the right part begins at `border + 1`, and why every call works on fewer
values, even if one side is empty.

If the pivot lands near the middle, both sides are about half. Then there are log n levels with n steps each: n log n,
like merge sort, and with less moving around. In sorted data the last value is the largest. Everything is smaller, the
right side is empty, and the left side is only one value shorter. Then quick sort is as slow as selection sort. That is
a nasty trap, because sorted data is common.

Taking the middle cures this case. Some input is still bad for every fixed choice. `std::sort` is a quick sort that
watches itself: when the recursion gets too deep, it switches to another method, and for small pieces it uses insertion
sort. So it is always O(n log n).

Quick sort is not stable. Its swaps throw equal values past each other.

## `std::sort` and what "before" means

To sort ints, `std::sort(v.begin(), v.end());` is all you need. For your own structs, say what comes first:

```cpp run
#include <algorithm>
#include <iostream>
#include <string>
#include <vector>

struct Lake {
    std::string name;
    int depth = 0;
};

bool deeper(const Lake& a, const Lake& b) {
    return a.depth > b.depth;
}

int main() {
    std::vector<Lake> lakes = {{"Elm", 31}, {"Crow", 120}, {"Moss", 8},
        {"Pine", 57}};
    std::sort(lakes.begin(), lakes.end(), deeper);
    for (const Lake& lake : lakes) {
        std::cout << lake.name << " " << lake.depth << "\n";
    }
}
```

```output
Crow 120
Pine 57
Elm 31
Moss 8
```

The third thing you hand over is the name of a function, without parentheses. You do not call it. `std::sort` will call
it whenever it wants to compare two values. The question it answers is always the same: **does a come before b?** Here
the deeper lake comes before.

A second rule for equal values goes into the same function:

```cpp
bool deeper(const Lake& a, const Lake& b) {
    if (a.depth != b.depth) {
        return a.depth > b.depth;
    }
    return a.name < b.name;
}
```

If the depths differ, they decide. Only when they are equal, the names do.

## Neither comes before the other

What should the function say for two equal values? Somebody writes `<=`, to be on the safe side:

```cpp crash
#include <algorithm>
#include <iostream>
#include <vector>

bool shallower(int a, int b) {
    return a <= b;
}

int main() {
    std::vector<int> depths(40, 5);
    std::sort(depths.begin(), depths.end(), shallower);
    std::cout << depths[0] << "\n";
}
```

```
ERROR: AddressSanitizer: heap-buffer-overflow on address 0x50e0000000e0
READ of size 4 at 0x50e0000000e0 thread T0
```

`depths(40, 5)` is forty times the value 5. With `<=` the function claims that each 5 comes before every other 5, and
the other way round as well. Nothing can be ordered like that. `std::sort` trusts you. It walks along looking for a
value that does **not** come before the pivot, never finds one, and leaves the vector.

It is a mean bug, because with a few values nothing happens: for up to 16 values, `std::sort` uses insertion sort, which
gets along with it. The rule is simple. For equal values the answer is `false`. So always compare with `<` or `>`, never
with `<=` or `>=`.

## Which one do I use?

`std::sort`, unless equal values have to keep their order. Then `std::stable_sort`. Writing your own is for learning.
But now you know what it costs, why the order of equal values changes, and what the comparison has to promise.

## Remember

- Partition: smaller values to the left of the pivot, the rest to the right, and the pivot is in its final place.
- Quick sort sorts in place, in O(n log n) with good pivots and O(n²) with bad ones.
- `std::sort(v.begin(), v.end(), before)` sorts anything, by your function.
- `before(a, b)` answers "does a come before b?" For equal values it must say `false`, so use `<` or `>`.
- Several rules: compare the first member that differs.
