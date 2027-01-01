# A growing array

You have called `push_back` many times without asking where the room comes from. An array on the heap has a fixed size,
and still a vector takes one element more, and another one. This lesson builds a small vector by hand. Afterwards you
know what `push_back` costs, when it is expensive, and why pointers into a vector go bad.

## Length and room are two things

The trick is to ask for more room than you need right now. Then there are two numbers: how many elements are in use, the
**size**, and how many would fit, the **capacity**.

```memory
{"areas": [
  {"name": "the list", "cells": [
    {"label": "data", "to": "heap"},
    {"label": "size", "value": "5"},
    {"label": "capacity", "value": "8"}]},
  {"name": "heap", "array": ["12", "7", "31", "40", "5", "", "", ""]}
]}
```

A sixth number costs nothing but the store. Only when `size` has reached `capacity` is more room needed. Here is a list
that works like this.

```cpp run
#include <cstddef>
#include <iostream>
#include <memory>

// data has room for capacity numbers, and the first size of them are in
// use.
struct IntList {
    std::unique_ptr<int[]> data;
    std::size_t size = 0;
    std::size_t capacity = 0;
};

void push(IntList* list, int value) {
    if (list->size == list->capacity) {
        std::size_t bigger = list->capacity == 0 ? 4 : list->capacity * 2;
        auto data = std::make_unique<int[]>(bigger);
        for (std::size_t i = 0; i < list->size; ++i) {
            data[i] = list->data[i];
        }
        list->data = std::move(data);
        list->capacity = bigger;
    }
    list->data[list->size] = value;
    ++list->size;
}

int main() {
    IntList list;
    for (int i = 0; i < 10; ++i) {
        push(&list, i * i);
        std::cout << "size " << list.size << ", capacity " << list.capacity
                  << "\n";
    }
    std::cout << "the last is " << list.data[list.size - 1] << "\n";
}
```

```output
size 1, capacity 4
size 2, capacity 4
size 3, capacity 4
size 4, capacity 4
size 5, capacity 8
size 6, capacity 8
size 7, capacity 8
size 8, capacity 8
size 9, capacity 16
size 10, capacity 16
the last is 81
```

The capacity changed only three times in ten calls. Go through `push` once more.

- `std::unique_ptr<int[]>` owns a whole row of `int`s, and `make_unique<int[]>(bigger)` makes one. You reach the
  elements with `[ ]`. It deletes the row with `delete[]` when it ends.
- An empty list has capacity 0, and twice 0 is still 0. That is why the first size is given as 4.
- The elements are copied to the new row **before** the old one goes away.
- `list->data = std::move(data);` hands the new row to the list. A `unique_ptr` that gets something new deletes what it
  had. So the old row is freed in this line, and there is nothing to forget.

## Why double?

Why not make the row one longer each time? Because every time it grows, all elements are copied. Let us count these
copies for both ways. Predict the numbers for 1000 elements before you run it.

```cpp run
#include <iomanip>
#include <iostream>

long copies(long pushes, bool doubling) {
    long capacity = 1;
    long copied = 0;
    for (long size = 0; size < pushes; ++size) {
        if (size == capacity) {
            copied += size;
            capacity = doubling ? capacity * 2 : capacity + 1;
        }
    }
    return copied;
}

int main() {
    std::cout << " elements       one more  doubling\n";
    for (long n = 10; n <= 100000; n *= 10) {
        std::cout << std::setw(9) << n << std::setw(15) << copies(n, false)
                  << std::setw(10) << copies(n, true) << "\n";
    }
}
```

```output
 elements       one more  doubling
       10             45        15
      100           4950       127
     1000         499500      1023
    10000       49995000     16383
   100000     4999950000    131071
```

(`std::setw(9)` from `<iomanip>` makes the next thing nine characters wide. `long` is a whole number like `int`, but on
this computer it goes as far as `long long`.)

With one more place each time, a hundred thousand elements need five billion copies. The work grows with the square, as
in the simple sorts. With doubling it is about 131 thousand. That is little more than one copy for each element.

Here is why. Doubling copies 1, then 2, then 4, then 8 elements, and so on. Each of these is as large as all the ones
before it together, plus one. So the total is less than twice the last one, and the last one is smaller than the number
of elements. Spread over all calls, one `push` costs less than two copies, however long the list gets.

People call this **amortised** constant time: a single call can be expensive, but the expensive ones are so rare that
the average stays small. The price is memory. In the worst case, right after growing, half of the room is empty.

## The real vector

`std::vector` does the same, for every type. You can watch it:

```cpp run
#include <cstddef>
#include <iostream>
#include <vector>

int main() {
    std::vector<int> v;
    std::size_t before = v.capacity();
    for (int i = 0; i < 1000; ++i) {
        v.push_back(i);
        if (v.capacity() != before) {
            before = v.capacity();
            std::cout << before << " ";
        }
    }
    std::cout << "\n";
}
```

```output
1 2 4 8 16 32 64 128 256 512 1024
```

These are the numbers of the library that comes with GCC. Another library may grow by one and a half. The C++ standard
only demands that the average cost stays constant.

When you know how many elements will come, say so. `v.reserve(1000)` asks for the room at once, and none of the 1000
calls copies anything. Do not mix it up with `v.resize(1000)`, which really puts 1000 elements into the vector.

## The address can change

You have seen this one as a bug already, and now you know the mechanism. Growing means a new row and the end of the old
one.

```cpp crash
#include <iostream>
#include <span>
#include <vector>

int main() {
    std::vector<int> v = {5, 6};
    std::span<const int> view = v;
    for (int i = 0; i < 100; ++i) {
        v.push_back(i);
    }
    std::cout << view[0] << "\n";
}
```

```
ERROR: AddressSanitizer: heap-use-after-free on address 0x…
  #0 0x… in main main.cpp:11
freed by thread T0 here:
  #7 0x… in main main.cpp:9
```

`view` still looks at the first row. The same is true for a pointer to an element. Keep an **index** into a vector that
still grows. Index 0 is the first element, wherever the row is now. If you have reserved enough room beforehand, nothing
moves.

## Remember

- A growing list keeps a row on the heap, a size and a capacity.
- It grows when `size == capacity`, by a factor and not by a fixed amount.
- With doubling, a push costs less than two copies on average.
- `reserve` makes room. `resize` makes elements.
- After `push_back`, old pointers and spans into the vector may dangle.
