# Merge sort

Insertion sort needs about 250 million comparisons for 32,000 mixed values. Twice as many values would need a billion.
There is a way that needs less than half a million for the same 32,000, and it uses nothing but the recursion you have
just learned.

It begins with an observation. Sorting is hard. **Joining two sorted rows into one is not.** You have the results of two
races on two sheets of paper, each sorted by time, and want one list. You only ever look at the two names at the top.
The quicker one is written down next.

## Joining

```cpp run
#include <iostream>
#include <vector>

std::vector<int> merge(const std::vector<int>& a,
        const std::vector<int>& b) {
    std::vector<int> joined;
    std::size_t i = 0;
    std::size_t j = 0;
    while (i < a.size() && j < b.size()) {
        if (a[i] <= b[j]) {
            joined.push_back(a[i]);
            ++i;
        } else {
            joined.push_back(b[j]);
            ++j;
        }
    }
    for (; i < a.size(); ++i) {
        joined.push_back(a[i]);
    }
    for (; j < b.size(); ++j) {
        joined.push_back(b[j]);
    }
    return joined;
}

int main() {
    for (int value : merge({12, 40, 41}, {5, 13, 30, 99})) {
        std::cout << value << " ";
    }
    std::cout << "\n";
}
```

```output
5 12 13 30 40 41 99 
```

`i` is the top of sheet `a`, and `j` the top of `b`. The `while` loop runs as long as both have something, so it never
compares with a value that is not there. When one sheet is used up, the rest of the other is in order already and is
copied as it is. Only one of the last two loops has anything to do. (A `for` may leave its first part empty.)

Every value is written once. Joining costs O(n).

## From joining to sorting

Now the trick. If only the two halves were sorted, we could join them and be done. How do we sort a half? With the same
function. It is a smaller problem of the same kind. And the base case is a row of one value: it is always in order.

```
            38  7  25  11
           /             \
       38  7             25  11            split
      /    \            /     \
    38      7         25       11          one value is sorted
      \    /            \     /
       7  38             11  25            join
           \             /
            7  11  25  38                  join
```

Splitting problems into parts, solving the parts, and joining the results is called **divide and conquer**.

The halves do not have to become vectors of their own. It is enough to say which part of the vector we mean, with two
indexes:

```cpp run
#include <iostream>
#include <vector>

// Joins the sorted parts from..middle and middle..to. "to" is behind the
// last one.
void merge(std::vector<int>& values, std::size_t from, std::size_t middle,
        std::size_t to) {
    std::vector<int> joined;
    std::size_t i = from;
    std::size_t j = middle;
    while (i < middle || j < to) {
        if (j == to || (i < middle && values[i] <= values[j])) {
            joined.push_back(values[i]);
            ++i;
        } else {
            joined.push_back(values[j]);
            ++j;
        }
    }
    for (std::size_t k = 0; k < joined.size(); ++k) {
        values[from + k] = joined[k];
    }
}

void merge_sort(std::vector<int>& values, std::size_t from,
        std::size_t to) {
    if (to - from < 2) {
        return;
    }
    const std::size_t middle = from + (to - from) / 2;
    merge_sort(values, from, middle);
    merge_sort(values, middle, to);
    merge(values, from, middle, to);
}

int main() {
    std::vector<int> seconds = {38, 7, 25, 11, 90, 3};
    merge_sort(seconds, 0, seconds.size());
    for (int value : seconds) {
        std::cout << value << " ";
    }
    std::cout << "\n";
}
```

```output
3 7 11 25 38 90 
```

`merge_sort` never compares two values. It trusts that the two calls do their job. All the work
is in `merge`.

This `merge` does the same as the first one with a single loop. Read its condition slowly: take from the left if the
right is used up, **or** if the left still has something and it is not larger.

`from` is the first value of a part, and `to` stands **behind** its last. So `to - from` is how many there are, and the
end of the left half is exactly the beginning of the right one. No `+ 1` or `- 1` anywhere. It is the same habit as
`begin()` and `end()` in the library.

`merge` needs a second vector, because writing into the first would overwrite values that nobody has read yet. That is
the price: merge sort needs as much memory again as the data.

## The base case, again

`to - from < 2` stops at one value and also at none. What if somebody thinks "stop when the part is empty" and writes
this?

```cpp crash
#include <iostream>

void split(std::size_t from, std::size_t to) {
    if (from == to) {
        return;
    }
    const std::size_t middle = from + (to - from) / 2;
    split(from, middle);
    split(middle, to);
}

int main() {
    split(0, 4);
    std::cout << "done\n";
}
```

It ends in a `stack-overflow`. Take a part with a single value, from 0 to 1. The middle is 0 + 1 / 2, and that is 0. So
the right half is again 0 to 1. The problem did not get smaller, and the rule of the last lesson is broken. When you
write a recursion that splits, always check the smallest cases by hand: none, one, two.

## Why it is so quick

Look at the picture once more, and count by level. On each level, every value is joined once, so a level costs about n
steps. How many levels are there? As many as you can halve n, and that is log n. Together: **n log n**.

| Values | n² / 4 | n log n |
| --- | --- | --- |
| 1000 | 250,000 | 10,000 |
| 100,000 | 2,500,000,000 | 1,700,000 |
| 1,000,000 | 250,000,000,000 | 20,000,000 |

The middle column is about what insertion sort needs for mixed values. With a thousand values the difference is a factor
of 25. With a million it is 12,500: a second against three and a half hours.

It does not matter whether the values are sorted already or stand backwards. Merge sort always splits and joins in the
same way. And it is stable: at `values[i] <= values[j]` an equal value is taken from the left half, where it came from
first. With `<` it would not be.

## In the library

```cpp run
#include <algorithm>
#include <iostream>
#include <vector>

int main() {
    std::vector<int> seconds = {38, 7, 25, 11};
    std::stable_sort(seconds.begin(), seconds.end());

    const std::vector<int> late = {8, 30};
    std::vector<int> all(6);
    std::merge(seconds.begin(), seconds.end(), late.begin(), late.end(),
        all.begin());
    for (int value : all) {
        std::cout << value << " ";
    }
    std::cout << "\n";
}
```

```output
7 8 11 25 30 38 
```

`std::stable_sort` is usually a merge sort that uses insertion sort for the small pieces. `std::merge` writes into a
vector that has to be big enough already: `all(6)` makes one with six boxes.

Because merging only ever looks at the front of two rows, the rows do not even have to be in memory. Files that are far
too large are sorted like this: sort pieces that fit, write each to disk, then join the pieces while reading.

## Remember

- Joining two sorted rows takes O(n): always take the smaller of the two fronts.
- Merge sort: split in the middle, sort both halves by recursion, join.
- It takes O(n log n), for every input, and needs a second vector.
- Check that one of the two sides is not used up before you compare.
- Describe a part by `from` and a `to` that stands behind it, and stop at fewer than two values.
