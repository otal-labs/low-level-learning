# Pointers and arrays

`std::array` and `std::vector` know their own length. Under them is something that does not: a plain row of elements and
the address of the first one. You will meet that row in old code, in every C library, and in sanitizer reports. This
lesson looks at it, and then at `std::span`, which gives the row its length back.

## The row underneath

This is an array the way C has it. C++ has it too.

```cpp
int rain[6] = {4, 0, 7, 1, 0, 3};
```

It is six `int`s next to each other, and nothing else is stored. When you use its name as a value, you get the address
of its first element. People say the array **decays** to a pointer. So what is that address plus one?

```cpp run
#include <iostream>

int main() {
    int rain[6] = {4, 0, 7, 1, 0, 3};
    int* p = rain;
    std::cout << *p << " " << *(p + 2) << " " << rain[2] << "\n";
    std::cout << &rain[2] - p << " elements apart\n";
}
```

```output
4 7 7
2 elements apart
```

`p + 1` is not the next byte. It is the address of the next `int`. The pointer's type decides the size of a step: 4
bytes for an `int*`, 8 for a `double*`. Subtracting two pointers works the other way round and tells you how many
elements lie between them.

```memory
{"areas": [
  {"name": "`rain`", "row": true, "cells": [
    {"label": "rain", "value": "4"},
    {"label": "rain + 1", "value": "0"},
    {"label": "rain + 2", "value": "7"},
    {"label": "rain + 3", "value": "1"},
    {"label": "rain + 4", "value": "0"},
    {"label": "rain + 5", "value": "3"},
    {"label": "rain + 6", "outside": true}], "note": "`rain + 6` is the place behind the last element. Nothing of yours is there."}
]}
```

Now the brackets have an explanation. `rain[2]` means `*(rain + 2)`: start at the address, go two elements further, and
take what is there. That is why indexes begin with zero. An index is a distance, and the first element has none.

A vector has the same row inside. `v.data()` is the address of its first element, and `v[2]` goes two elements further
from there.

## The length gets lost

An address does not say how many elements follow. A function that takes a pointer has to be told, and it believes
whatever it is told:

```cpp crash
#include <iostream>

int sum(const int* values, int count) {
    int total = 0;
    for (int i = 0; i < count; ++i) {
        total += values[i];
    }
    return total;
}

int main() {
    int rain[6] = {4, 0, 7, 1, 0, 3};
    std::cout << sum(rain, 7) << "\n";
}
```

```
ERROR: AddressSanitizer: stack-buffer-overflow on address 0x…
READ of size 4 at 0x… thread T0
  #0 0x… in sum(int const*, int) main.cpp:6
  #1 0x… in main main.cpp:13
  [32, 56) 'rain' (line 12) <== Memory access at offset 56 overflows this variable
```

There are six elements and the call says seven. The report tells you what happened (a read of 4 bytes), where (`sum`,
line 6), who called it (`main`, line 13), and beside what: the bytes just after `rain`. Without the sanitizer this
program would most likely have printed a wrong number and looked fine.

`const int*` in the parameter says that `sum` only looks. It cannot write through the pointer, and the compiler checks
that.

## A span is an address and a length together

The mistake was possible because two things that belong together were handed over separately. `std::span` keeps them in
one value.

```cpp run
#include <array>
#include <iostream>
#include <span>
#include <vector>

int sum(std::span<const int> values) {
    int total = 0;
    for (int value : values) {
        total += value;
    }
    return total;
}

int main() {
    int rain[6] = {4, 0, 7, 1, 0, 3};
    std::array<int, 3> snow = {1, 2, 3};
    std::vector<int> hail = {5, 5};
    std::cout << sum(rain) << " " << sum(snow) << " " << sum(hail) << "\n";
}
```

```output
15 6 10
```

`for (int value : values)` runs once for each element, from the first to the last. One function took three kinds of row.
You did not write the length anywhere, so you could not get it wrong. The compiler knows it for `rain` and `snow`, and
asks the vector for the third.

A span **does not own** the elements, and it copies none of them. It is two small values: where the row begins, and how
long it is. Handing it over is cheap, whether the row has ten elements or ten million.

```memory
{"areas": [
  {"name": "the span", "cells": [{"label": "address", "to": "hail"}, {"label": "size", "value": "2"}]},
  {"name": "`hail`", "array": ["5", "5"]}
]}
```

`std::span<const int>` only looks. `std::span<int>` can write, and because it leads to the caller's elements, the caller
sees the change.

## Looking at a part

Since a span is only an address and a length, a part of a row is a span too. Predict the three numbers first.

```cpp run
#include <iostream>
#include <span>
#include <vector>

int sum(std::span<const int> values) {
    int total = 0;
    for (int value : values) {
        total += value;
    }
    return total;
}

int main() {
    std::vector<int> rain = {4, 0, 7, 1, 0, 3};
    std::span<const int> all = rain;
    std::cout << sum(all.first(3)) << "\n";
    std::cout << sum(all.subspan(3)) << "\n";
    std::cout << sum(all.subspan(2, 2)) << "\n";
}
```

```output
11
4
8
```

`first(3)` is the first three. `subspan(3)` is everything from index 3 on. `subspan(2, 2)` starts at index 2 and takes
two. `sum` had no idea that it saw only a part, and it did not have to. A function that takes a span works for all of a
row, for half of it, and for none of it.

Inside the part, counting starts again at zero. Element 0 of `all.subspan(3)` is element 3 of `rain`. Remember that when
a function hands you an index.

## What a span cannot do

It cannot make the row live longer. If the vector is gone, or has moved its elements to a bigger place, the span still
has the old address. So use a span as a parameter, for the length of a call, and do not keep it for later. The next
lessons show what happens to an address when the thing it leads to is gone.

## Remember

- An array's name, used as a value, is the address of its first element. The length does not come along.
- `a[i]` means `*(a + i)`. Pointers move by whole elements, not by bytes.
- Take rows as `std::span<const T>`: arrays, vectors and parts of them all fit.
- A span looks at elements and does not own them.
- `first(n)` and `subspan(from, n)` give a part, and its indexes start at 0 again.
