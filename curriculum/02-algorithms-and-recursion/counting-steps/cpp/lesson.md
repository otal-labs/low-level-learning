# Counting steps

A weather archive answers a question about 365 days at once. Then somebody loads a hundred years of hourly values into
it. Will it still be quick? You could measure the time, but the answer would depend on the computer, and on what else it
is doing. There is a better question: **how many steps** does it take, and what happens to that number when the data
grows? You can answer it on paper.

## Looking at every value

Did it ever rain exactly 27 mm on a day? The plain way is to look at one value after the other. This is **linear
search**.

```cpp run
#include <iostream>
#include <vector>

struct Result {
    bool found = false;
    int steps = 0;
};

Result search(const std::vector<int>& values, int wanted) {
    Result result;
    for (int value : values) {
        ++result.steps;
        if (value == wanted) {
            result.found = true;
            break;
        }
    }
    return result;
}

int main() {
    const std::vector<int> rain = {3, 27, 0, 14, 9, 31, 8};
    for (int wanted : {27, 8, 50}) {
        const Result r = search(rain, wanted);
        std::cout << wanted << ": found " << r.found << " after "
                  << r.steps << " steps\n";
    }
}
```

```output
27: found 1 after 2 steps
8: found 1 after 7 steps
50: found 0 after 7 steps
```

With luck the first value is the right one. If it is missing, all have to be looked at, so for n values that is n steps.
We usually ask for this **worst case**, because a promise that holds only on lucky days is not worth much.

## Using the order

If the values are sorted, there is something better. Think of a thick dictionary. You do not begin at page 1. You open
it in the middle, see that your word comes later, and forget the whole first half. Then you do the same with the rest.
This is **binary search**.

```memory
{"title": "looking for 27", "areas": [
  {"array": ["0", "3", "8", "9", "14", "27", "31"], "note": "The middle is 9, which is too small. Forget it and all before it."},
  {"below": true, "array": ["", "", "", "", "14", "27", "31"], "note": "The middle of the rest is 27. Found."}
]}
```

Two variables hold the part that is still possible. `low` is its first index, and `high` is the index just **behind**
its last, so `high - low` is how many are left:

```cpp run
#include <iostream>
#include <vector>

bool contains(const std::vector<int>& sorted, int wanted) {
    std::size_t low = 0;
    std::size_t high = sorted.size();
    while (low < high) {
        const std::size_t middle = low + (high - low) / 2;
        std::cout << "  look at " << sorted[middle] << "\n";
        if (sorted[middle] == wanted) {
            return true;
        }
        if (sorted[middle] < wanted) {
            low = middle + 1;
        } else {
            high = middle;
        }
    }
    return false;
}

int main() {
    const std::vector<int> rain = {0, 3, 8, 9, 14, 27, 31};
    std::cout << contains(rain, 27) << "\n";
    std::cout << contains(rain, 5) << "\n";
}
```

```output
  look at 9
  look at 27
1
  look at 9
  look at 3
  look at 8
0
```

Follow the search for 5. 9 is too large, so `high` becomes 3, the place of the 9. Then 3 is too small and `low`
becomes 2. Then 8 is too large and `high` becomes 2. Now `low` and `high` are equal, nothing is left, and the loop
ends.

Why `high` stands behind the last one: sizes are never negative. With an empty vector, `sorted.size() - 1` would be a
gigantic number. With `high = sorted.size()` the loop simply does not run. `low = middle + 1` matters too. We have
looked at the middle, so it has to go. Write `low = middle`, and with one value left the loop stands still forever.

## How much better is it?

Each step throws away half. So the question is how often you can halve n until nothing is left. Before you run this,
guess the last number.

```cpp run
#include <format>
#include <iostream>

int binary_steps(long long count) {
    int steps = 0;
    while (count > 0) {
        ++steps;
        count /= 2;
    }
    return steps;
}

int main() {
    std::cout << std::format("{:>12} {:>7}\n", "linear", "binary");
    for (long long n = 10; n <= 1'000'000'000; n *= 100) {
        std::cout << std::format("{:>12} {:>7}\n", n, binary_steps(n));
    }
}
```

```output
      linear  binary
          10       4
        1000      10
      100000      17
    10000000      24
  1000000000      30
```

A billion values, and 30 looks are enough. Every time the data becomes twice as large, binary search needs **one** step
more. The number that tells how often you can halve n is called the **logarithm** of n, written log n. (You may put `'`
between the digits of a number in C++. It is only there for your eyes.)

## Big O

We say that linear search is **O(n)** and binary search **O(log n)**. Read it "order n". It describes how the work
grows, and leaves out the details: whether a step costs two additions or five, whether there are three steps more at the
beginning. For large n these details are never what decides.

You can often read it from the code:

| Code | Grows like | n = 1000 | n = 1,000,000 |
| --- | --- | --- | --- |
| no loop, for example `values[5]` | O(1), always the same | 1 | 1 |
| halve what is left | O(log n) | 10 | 20 |
| one loop over all | O(n) | 1000 | 1,000,000 |
| a loop over all inside a loop over all | O(n²) | 1,000,000 | 1,000,000,000,000 |

The last line is the one to be afraid of. A computer does something like a billion simple steps in a second. An O(n²)
program is instant with a thousand values and needs a quarter of an hour with a million. It will pass every test you do
on your desk.

In C++ a loop can hide in a harmless line. Taking a `std::vector` by value copies it, and that is O(n). So is
`values.insert(values.begin(), x)`, which has to move everything along by one box. `push_back` at the end costs O(1) on
average.

## What can go wrong

Binary search relies on sorted values, and nobody checks that. Give it 40, 10, 30, 20, 50 and ask for 40. It looks at
the 30 in the middle, concludes that 40 must be to the right, and reports that it is missing. No warning, no crash.

The other classic mistake is to mix two styles of borders. Here `high` starts behind the last value, but the loop says
`<=`:

```cpp crash
#include <iostream>
#include <vector>

std::size_t count_below(const std::vector<int>& sorted, int limit) {
    std::size_t low = 0;
    std::size_t high = sorted.size();
    while (low <= high) {
        const std::size_t middle = low + (high - low) / 2;
        if (sorted[middle] < limit) {
            low = middle + 1;
        } else {
            high = middle;
        }
    }
    return low;
}

int main() {
    const std::vector<int> rain = {0, 3, 8, 9};
    std::cout << count_below(rain, 100) << "\n";
}
```

```
Assertion '__n < this->size()' failed.
```

For a limit larger than everything, `low` walks to the right until the middle is 4, one box too far. Choose one style
and stay with it. "`high` is behind the last, and the loop says `<`" is the one the standard library uses.

Look at what this function is meant to return. There is no "found". With the right loop it ends with `low` at the first
value that is not below the limit, so `low` is also **how many** values are below it. That is often more useful than yes
or no.

## The library has it

You will rarely write a binary search at work, because it is in `<algorithm>`:

```cpp run
#include <algorithm>
#include <iostream>
#include <vector>

int main() {
    const std::vector<int> rain = {0, 3, 8, 9, 14, 27, 31};
    std::cout << std::binary_search(rain.begin(), rain.end(), 27) << "\n";
    std::cout << std::lower_bound(rain.begin(), rain.end(), 10)
        - rain.begin() << "\n";
}
```

```output
1
4
```

`rain.begin()` and `rain.end()` mark a range: the first place, and the place behind the last. `lower_bound` finds the
first place whose value is not below 10, and the distance to the beginning is how many are below. Now you know what
these functions do inside, and what they cost.

## Remember

- Count steps, not seconds, and ask how the number grows with n. Take the worst case.
- Linear search: O(n), works on anything. Binary search: O(log n), only on sorted data.
- A loop in a loop over the same data is O(n²). It is quick in tests and slow in real life.
- Let `high` stand behind the last value, loop while `low < high`, and always drop the middle.
- `std::binary_search` and `std::lower_bound` do it for you.
