# Layout

A particle system in a game keeps five values for each spark. Somebody wrote the struct in the order in which the values
came to mind. Add up the members first: 1, 8, 1, 4 and 1 bytes. Then run it.

```cpp run
#include <iostream>

struct Spark {
    bool alive;
    double energy;
    char color;
    int id;
    bool glows;
};

int main() {
    std::cout << sizeof(Spark) << "\n";
}
```

```output
32
```

Fifteen bytes of values take 32 bytes of memory. More than half is empty. With ten sparks nobody cares. With ten million
it is 170 megabytes of nothing, and programs that handle that much data live or die by such things.

## Alignment

The processor does not fetch single bytes from memory. It fetches blocks. An `int` is quickest to read when it does not
lie across the border between two blocks. So every type has an **alignment**: its address has to be a multiple of that
number. `alignof` tells you.

```cpp run
#include <iostream>

int main() {
    std::cout << "bool   size " << sizeof(bool) << ", aligned to "
              << alignof(bool) << "\n";
    std::cout << "int    size " << sizeof(int) << ", aligned to "
              << alignof(int) << "\n";
    std::cout << "double size " << sizeof(double) << ", aligned to "
              << alignof(double) << "\n";
    std::cout << "int*   size " << sizeof(int*) << ", aligned to "
              << alignof(int*) << "\n";
}
```

```output
bool   size 1, aligned to 1
int    size 4, aligned to 4
double size 8, aligned to 8
int*   size 8, aligned to 8
```

For the simple types on this kind of computer, the alignment is the same as the size. An `int` lives at an address like
1000 or 1004, never at 1001. A `bool` can live anywhere.

The compiler takes care of that. In a struct it does so by leaving gaps, which are called **padding**.

## Where the gaps are

`offsetof` from `<cstddef>` tells you how far a member is from the beginning of its struct. Take a smaller struct, and
work out the numbers first: the members stay in the order in which you wrote them, and each goes to the next address
that fits.

```cpp run
#include <cstddef>
#include <iostream>

struct Sensor {
    char kind;
    int value;
    char state;
};

int main() {
    std::cout << "kind  at " << offsetof(Sensor, kind) << "\n";
    std::cout << "value at " << offsetof(Sensor, value) << "\n";
    std::cout << "state at " << offsetof(Sensor, state) << "\n";
    std::cout << "size     " << sizeof(Sensor) << "\n";
}
```

```output
kind  at 0
value at 4
state at 8
size     12
```

```memory
{"title": "one `struct sensor`, 12 bytes", "areas": [
  {"row": true, "cells": [
    {"value": "kind", "bytes": 1},
    {"value": "padding", "bytes": 3, "free": true},
    {"value": "value", "bytes": 4},
    {"value": "state", "bytes": 1},
    {"value": "padding", "bytes": 3, "free": true}]}
]}
```

The first gap is clear: `value` needs a multiple of 4. But why the gap at the end? Think of a vector of sensors. The
second begins directly behind the first. If the size were 9, the `value` of the second would be at 9 + 4 = 13, which is
not a multiple of 4. So the size of a struct is rounded up until a whole row of them fits. A struct has the alignment of
its strictest member.

## The order is yours

C++ never moves these members around. You can. Put the large ones first. And let the compiler check the result, so that
nobody spoils it later without noticing:

```cpp run
#include <iostream>

struct Spark {
    double energy;
    int id;
    char color;
    bool alive;
    bool glows;
};

static_assert(sizeof(Spark) == 16);

int main() {
    std::cout << sizeof(Spark) << "\n";
}
```

```output
16
```

The same five members, half the memory. Only one byte at the end is left over. `static_assert` is a check at compile
time. If the condition is false, the program does not compile, and the compiler points at this line. From the largest
alignment to the smallest is a simple rule that always works well for the simple types.

It is not only about how much memory you have. The processor keeps what it used recently in a small and very fast
memory, the cache. Twice as many sparks fit in there when each is half as large, and a loop over all of them gets
faster. The practical bridge has a lesson about that.

Do not turn every struct around because of this. For a struct that exists five times, put the members in the order that
reads best.

## Smaller members

An `enum class` is an `int` underneath, so it takes four bytes even when it has three values. You can choose another
type for it:

```cpp run
#include <cstdint>
#include <iostream>

enum class Mood { calm, busy, angry };
enum class SmallMood : std::uint8_t { calm, busy, angry };

int main() {
    std::cout << sizeof(Mood) << " and " << sizeof(SmallMood) << "\n";
}
```

```output
4 and 1
```

`std::uint8_t` from `<cstdint>` is a whole number with exactly 8 bits, from 0 to 255. Such a change is only worth it
when the smaller member does not leave a gap behind. Next to a `double`, one byte costs eight.

## An address that does not fit

What if you go to an odd address yourself? It takes a cast to do it. Such casts are common in code that takes apart a
block of bytes, for example a file that was read into memory.

```cpp crash
#include <iostream>

int main() {
    alignas(4) unsigned char packet[8] = {9, 1, 0, 0, 0, 0, 0, 0};
    int* length = reinterpret_cast<int*>(packet + 1);
    std::cout << *length << "\n";
}
```

```
main.cpp:6:29: runtime error: load of misaligned address 0x… for type 'int', which requires 4 byte alignment
```

(`alignas(4)` asks for an array that begins at a multiple of 4, so that `packet + 1` surely does not. `reinterpret_cast`
says "treat this address as another kind of address". Its long name is a warning.)

Many processors, like the one in an ordinary PC, would do this read without a word. Others stop the program. C++ calls
it undefined on all of them. The right way is to copy the bytes into a real `int`:

```cpp run
#include <cstring>
#include <iostream>

int main() {
    unsigned char packet[8] = {9, 1, 0, 0, 0, 0, 0, 0};
    int length = 0;
    std::memcpy(&length, packet + 1, sizeof length);
    std::cout << length << "\n";
}
```

```output
1
```

`std::memcpy(to, from, count)` copies bytes, and bytes may be anywhere. The compiler knows it and usually turns this
into a single instruction, so it costs nothing. Do not use it on things that own something, like a string or a vector.
You would copy the pointer inside, and have two owners.

`new` always returns an address that fits the type. You only have to think about alignment when you divide a block
yourself. The next lesson does that.

## Remember

- The address of a value must be a multiple of its alignment. For simple types that is their size.
- The compiler puts padding between members, and at the end so that rows of them work.
- Members keep your order. Large ones first wastes the least.
- `sizeof` and `offsetof` tell you the truth, and `static_assert` keeps it true.
- Use `std::memcpy` to read a number from arbitrary bytes.
