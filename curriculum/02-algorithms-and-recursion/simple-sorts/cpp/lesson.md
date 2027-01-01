# Simple sorts

Binary search needs sorted values. So do a phone book, a ranking, and nearly every list that people read. The library
can sort for you, and in two lessons you will use it. But you should know what it saves you. Computers have no trick for
sorting. They compare two values and move them, just like you with a hand of cards. What differs is the plan.

Take seven coins and sort them by year on your desk before you read on. Watch what your hands do. Most people do one of
the two things below.

## Selection sort: always take the smallest

Look through all, find the smallest, put it first. Then find the smallest of the rest, and put it second. And so on.

```cpp run
#include <iostream>
#include <utility>
#include <vector>

void print(const std::vector<int>& values) {
    for (int value : values) {
        std::cout << value << " ";
    }
    std::cout << "\n";
}

void selection_sort(std::vector<int>& values) {
    for (std::size_t place = 0; place < values.size(); ++place) {
        std::size_t smallest = place;
        for (std::size_t i = place + 1; i < values.size(); ++i) {
            if (values[i] < values[smallest]) {
                smallest = i;
            }
        }
        std::swap(values[place], values[smallest]);
        print(values);
    }
}

int main() {
    std::vector<int> years = {2011, 1999, 2020, 2004};
    selection_sort(years);
}
```

```output
1999 2011 2020 2004 
1999 2004 2020 2011 
1999 2004 2011 2020 
1999 2004 2011 2020 
```

After round 1 the first place is right, after round 2 the first two, and so on. This is a good way to think about any
loop: what is true after each round? Here it is "the first places are finished, and nothing in the rest is smaller".

`std::swap`, from `<utility>`, exchanges two values. It does what you once did by hand with a third variable.

## Insertion sort: put each one where it belongs

The other way is how people hold cards. The left part of the hand is always in order. Take the next card, move the
larger ones one step to the right, and drop it into the gap.

```memory
{"areas": [
  {"array": ["1999", "2011", "2020", ""], "note": "Take 2004 out. The first three are in order already."},
  {"below": true, "array": ["1999", "2011", "", "2020"], "note": "2020 is larger: move it."},
  {"below": true, "array": ["1999", "", "2011", "2020"], "note": "2011 is larger: move it."},
  {"below": true, "array": ["1999", "2004", "2011", "2020"], "note": "1999 is not, so 2004 goes here."}
]}
```

```cpp run
#include <iostream>
#include <vector>

void insertion_sort(std::vector<int>& values) {
    for (std::size_t i = 1; i < values.size(); ++i) {
        const int card = values[i];
        std::size_t gap = i;
        while (gap > 0 && values[gap - 1] > card) {
            values[gap] = values[gap - 1];
            --gap;
        }
        values[gap] = card;
    }
}

int main() {
    std::vector<int> years = {2011, 1999, 2020, 2004};
    insertion_sort(years);
    for (int year : years) {
        std::cout << year << " ";
    }
    std::cout << "\n";
}
```

```output
1999 2004 2011 2020 
```

`card` keeps the value, because the first move writes over its box. The loop stops for one of two reasons: we are at the
far left, or the neighbour is not larger.

The order of the two conditions matters. Leave out `gap > 0`, or write it second, and look what the smallest card does:

```cpp crash
#include <iostream>
#include <vector>

int main() {
    std::vector<int> years = {2011, 1999};
    const int card = years[1];
    std::size_t gap = 1;
    while (years[gap - 1] > card && gap > 0) {
        years[gap] = years[gap - 1];
        --gap;
    }
    years[gap] = card;
    std::cout << years[0] << "\n";
}
```

```
Assertion '__n < this->size()' failed.
```

After one move `gap` is 0, and the condition looks at `years[gap - 1]` before it asks whether `gap` is more than 0. A
`std::size_t` cannot be -1. Zero minus one wraps around to the largest number there is, and that is surely not less than
the size. With `gap > 0` in front, `&&` never gets that far.

## What do they cost?

Count comparisons, for three kinds of input: already sorted, mixed, and backwards. Guess first: which of the two ways
notices that there is nothing to do?

```cpp run
#include <format>
#include <iostream>
#include <string>
#include <utility>
#include <vector>

int selection_steps(std::vector<int> v) {
    int steps = 0;
    for (std::size_t place = 0; place < v.size(); ++place) {
        std::size_t smallest = place;
        for (std::size_t i = place + 1; i < v.size(); ++i) {
            ++steps;
            if (v[i] < v[smallest]) {
                smallest = i;
            }
        }
        std::swap(v[place], v[smallest]);
    }
    return steps;
}

int insertion_steps(std::vector<int> v) {
    int steps = 0;
    for (std::size_t i = 1; i < v.size(); ++i) {
        for (std::size_t gap = i; gap > 0; --gap) {
            ++steps;
            if (v[gap - 1] <= v[gap]) {
                break;
            }
            std::swap(v[gap - 1], v[gap]);
        }
    }
    return steps;
}

void report(const std::string& name, const std::vector<int>& v) {
    std::cout << std::format("{:<10}{:>8}{:>8}\n", name,
        selection_steps(v), insertion_steps(v));
}

int main() {
    std::vector<int> sorted;
    std::vector<int> mixed;
    std::vector<int> backwards;
    for (int i = 0; i < 1000; ++i) {
        sorted.push_back(i);
        mixed.push_back(i * 379 % 1000);
        backwards.push_back(1000 - i);
    }
    report("sorted", sorted);
    report("mixed", mixed);
    report("backwards", backwards);
}
```

```output
sorted      499500     999
mixed       499500  249600
backwards   499500  499500
```

The two functions take their vector by value on purpose: each needs a copy of its own to sort. That is the case where a
copy is right.

Selection sort always needs the same number: 999 + 998 + ... + 1, which is n(n - 1) / 2. It has to look at the whole
rest to be sure of the smallest, even if everything is in order. For n = 1000 that is half a million, and for ten times
the data a hundred times as many. So it is O(n²). The factor one half does not matter for the growth.

Insertion sort is O(n²) as well when the values are mixed, about half of that, because a card moves on average half the
way. But on sorted data it is done after n - 1 looks. If only a few values are out of place, it is hard to beat. This is
why real sorting programs, `std::sort` among them, use it for short pieces.

## Equal is not the same

You sort students by grade. Two have the same grade, and they came in alphabetical order. Are they still in alphabetical
order afterwards? If a sort promises that, it is called **stable**.

Insertion sort is stable. A card moves past larger ones only, and it stops behind an equal one. Look at the comparison:
`values[gap - 1] > card`. Write `>=` and equal cards jump over each other. The numbers still come out right, and the
promise is broken.

Selection sort is not stable. Its swap throws the value from the front somewhere into the middle, maybe past an equal
one.

For plain numbers you can never tell the difference. For structs, where you sort by one member and look at the others,
you can. The library has both kinds: `std::sort` promises nothing about equal values, and `std::stable_sort` keeps their
order.

## Remember

- Selection sort: find the smallest of the rest, swap it to the front. Always about n²/2 comparisons.
- Insertion sort: slide each value left until its neighbour is not larger. Nearly free on sorted data.
- Both are O(n²). Ten times the data means a hundred times the work.
- A stable sort keeps equal values in the order they came. It hangs on `>` against `>=`.
- Check `gap > 0` before you look at `values[gap - 1]`. A `std::size_t` never gets below 0.
