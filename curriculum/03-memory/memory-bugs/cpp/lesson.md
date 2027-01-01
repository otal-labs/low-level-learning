# Memory bugs

If you leave `new` and `delete` to vectors and strings, most memory bugs cannot happen. Some still can, and they look so
harmless that experienced people write them. A mistake with memory rarely shows itself where it is made. The program
goes on, and something unrelated breaks later. But there are only about five kinds, and each leaves a report with the
same shape. Learn the shape.

## Use after free, without a single free

What does this print?

```cpp crash
#include <iostream>
#include <vector>

int main() {
    std::vector<int> scores = {70, 85};
    int* best = &scores[1];
    scores.push_back(60);
    std::cout << *best << "\n";
}
```

```
ERROR: AddressSanitizer: heap-use-after-free on address 0x…
READ of size 4 at 0x… thread T0
  #0 0x… in main main.cpp:8
freed by thread T0 here:
  #8 0x… in main main.cpp:7
previously allocated by thread T0 here:
  #7 0x… in main main.cpp:5
```

Ask the report four questions, always in this order.

1. **What kind?** `heap-use-after-free`: somebody used memory that had been given back.
2. **What happened?** A read of 4 bytes, one `int`.
3. **Where?** The first line that names your own file: `main.cpp:8`, the output.
4. **Which memory?** A piece that was freed on line 7 and allocated on line 5.

Line 7 is `push_back`, and that is the surprise. The vector had room for two elements. For a third it asked for a bigger
piece, moved the elements there, and gave the old piece back. `best` still has the old address.

```memory
{"steps": [
  {"title": "before `push_back`", "areas": [
    {"cells": [{"label": "scores", "to": "first piece"}, {"label": "best", "to": "first piece[1]"}]},
    {"name": "first piece", "array": ["70", "85"]}]},
  {"title": "after", "areas": [
    {"cells": [{"label": "scores", "to": "second piece"}, {"label": "best", "to": "first piece[1]"}]},
    {"name": "second piece", "array": ["70", "85", "60", ""]},
    {"name": "first piece", "below": true, "row": true, "cells": [{"value": "70", "bad": true}, {"value": "85", "bad": true}], "note": "given back"}]}
]}
```

The rule: when a vector may grow, every pointer, reference and span into it is worthless afterwards. Keep the index `1`,
or take the address again after the `push_back`. A string behaves the same.

## Overflow

```cpp crash
#include <iostream>
#include <vector>

int main() {
    std::vector<int> scores = {70, 85, 60};
    int total = 0;
    for (std::size_t i = 0; i <= scores.size(); ++i) {
        total += scores[i];
    }
    std::cout << total << "\n";
}
```

`<=` takes one step too many. This time it is not the sanitizer that speaks but the library:

```
/usr/include/c++/13/bits/stl_vector.h:1128: constexpr std::vector<_Tp, _Alloc>::reference std::vector<_Tp, _Alloc>::operator[](size_type) [with _Tp = int; _Alloc = std::allocator<int>; reference = int&; size_type = long unsigned int]: Assertion '__n < this->size()' failed.
```

This course compiles with the library's own checks switched on, and so `scores[3]` is stopped before it happens.
Programs are often built without these checks, and then `scores[3]` silently reads whatever comes next. If you go around
the vector with a pointer, the library cannot check, and the sanitizer catches it as `heap-buffer-overflow`.
`scores.at(3)` is always checked and throws an exception.

A loop that has no index has no wrong index: `for (int score : scores)`.

## Double free

Here the struct owns memory, and nobody thought about what a copy of it means.

```cpp crash
#include <iostream>

struct Playlist {
    int* songs;
    int count;
};

void print_and_clear(Playlist list) {
    std::cout << list.count << " songs\n";
    delete[] list.songs;
}

int main() {
    Playlist mine = {new int[3], 3};
    print_and_clear(mine);
    delete[] mine.songs;
}
```

```
ERROR: AddressSanitizer: attempting double-free on 0x… in thread T0:
  #1 0x… in main main.cpp:16
freed by thread T0 here:
  #1 0x… in print_and_clear(Playlist) main.cpp:10
```

`list` is a copy of `mine`, so both hold the same address. That makes two pointers to one piece of memory. The function
gave it back, and `main` gave it back again, each believing that it was in charge. The two places in the report are the
two `delete[]`s, and you have to decide which of them is wrong.

With `std::vector<int> songs;` in the struct, the copy would get songs of its own, and there would be no `delete[]` to
write twice.

## Leak

A leak needs a `new` whose `delete` is not reached. Look at the way out in the middle:

```cpp crash mac=run
#include <iostream>

int first_even(int limit) {
    int* seen = new int[limit];
    for (int i = 0; i < limit; ++i) {
        seen[i] = i * 3 + 1;
        if (seen[i] % 2 == 0) {
            return seen[i];
        }
    }
    delete[] seen;
    return -1;
}

int main() {
    std::cout << first_even(10) << "\n";
}
```

```
ERROR: LeakSanitizer: detected memory leaks
Direct leak of 40 byte(s) in 1 object(s) allocated from:
  #1 0x… in first_even(int) main.cpp:4
```

<!-- mac: this program ends without a report. Apple's compiler does not look for memory that was never freed, and a check that passes does not mean that all of it was. -->

There is a `delete[]`, and reading the function quickly you would call it correct. The `return` inside the loop leaves
without it. The report comes at the very end of the program and names the `new`. From there, follow every way out.

## Reading what was never written

The fifth is the quiet one.

```cpp run
#include <iostream>

int main() {
    int days = 7;
    int* visitors = new int[days];
    for (int i = 0; i < 3; ++i) {
        ++visitors[i % days];
    }
    std::cout << visitors[0] << "\n";
    delete[] visitors;
}
```

It should print 1. Run it. There is no report at all, only a strange number. `new int[days]` gives you memory as it is,
and `++` added one to whatever was there. The memory is yours, so the address sanitizer has nothing to complain about.
It does you one small favour: it fills the first 4096 bytes of a new piece with a fixed pattern, so the number is absurd
every time and not only sometimes. When you see a value like `-1094795585`, think of memory that was never written.
(In local variables this app puts `-16843010` for the same reason. In other builds they are often 0, by luck.)

A member of a struct without a first value is the usual place. Write `int count = 0;` in the struct, and it cannot
happen.

## A bug in one place, a symptom in another

| Report | Meaning | Look for |
| --- | --- | --- |
| `heap-use-after-free` | used after it was given back | a pointer or span into a vector that grew |
| `heap-buffer-overflow`, or an assertion of the library | past the edge | `<=` in a loop, a length that is wrong |
| `double-free` | given back twice | a struct with a raw pointer that was copied |
| `detected memory leaks` | never given back | a `return` before the `delete` |
| no report, a strange value | read before it was written | a member or a `new` without a first value |

A run without a report is not a proof. The sanitizer sees only what your program does during this run. If a mistake is
in the code for an empty list, you have to run it with an empty list.

## Remember

- Four questions: what kind, what happened, where in my code, which memory.
- `push_back` can move all elements. Pointers and spans into the vector are then dangling.
- A struct with a raw owning pointer and a copy of it is a double free waiting to happen.
- Give every member a first value.
- Vectors and strings instead of `new` rule out leaks and double frees.
