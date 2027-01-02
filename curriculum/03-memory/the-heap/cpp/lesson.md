# The heap

A vector can have five elements or five million, and you decide while the program runs. It also survives when a function
returns it. Yet a frame on the stack has a fixed size and ends with its function. So where are the elements? In a part
of memory called the **heap**. Today you ask for heap memory by hand, once, so that you know what a vector does for you.

## Asking and giving back

```cpp run
#include <iostream>

int main() {
    int n = 0;
    if (!(std::cin >> n) || n < 1) {
        return 1;
    }
    int* readings = new int[n];
    for (int i = 0; i < n; ++i) {
        readings[i] = i * 10;
    }
    std::cout << "the last of " << n << " is " << readings[n - 1] << "\n";
    delete[] readings;
}
```

```input
5
```

```output
the last of 5 is 40
```

`new int[n]` asks for room for `n` elements next to each other and gives you the address of the first. Nobody else gets
that piece until you give it back with `delete[]`. After that you must not touch it.

There is also a form for a single thing: `new int(7)` makes one `int` with the value 7, and `delete` without brackets
gives it back.

When there is no memory left, `new` does not return `nullptr`. It throws an exception, which ends the program unless
somebody catches it. So there is nothing to check after `new`.

## Two kinds of memory in one picture

```memory
{"areas": [
  {"name": "stack, frame of `main`", "cells": [{"label": "n", "value": "5"}, {"label": "readings", "to": "heap"}], "note": "lives until `main` returns"},
  {"name": "heap", "array": ["0", "10", "20", "30", "40"], "note": "lives until `delete[] readings`"}
]}
```

The pointer is a small local variable on the stack. What it points at is on the heap. Those two have different
lifetimes, and most mistakes with the heap come from mixing them up. When a function returns, its pointer goes away. The
piece on the heap does not notice.

That is useful. A function may make something on the heap and return its address, because the thing outlives the frame.
And it is a burden, because now somebody has to remember to delete it.

## What if you forget?

```cpp crash mac=run
#include <iostream>

int longest(int count) {
    int* lengths = new int[count];
    for (int i = 0; i < count; ++i) {
        lengths[i] = i % 7;
    }
    int best = 0;
    for (int i = 0; i < count; ++i) {
        if (lengths[i] > best) {
            best = lengths[i];
        }
    }
    return best;
}

int main() {
    std::cout << longest(100) << "\n";
}
```

It prints 6, which is right, and reaches its end. Then the sanitizer looks at what was never given back:

```
ERROR: LeakSanitizer: detected memory leaks
Direct leak of 400 byte(s) in 1 object(s) allocated from:
  #0 0x… in operator new[](unsigned long) ../../../../src/libsanitizer/asan/asan_new_delete.cpp:98
  #1 0x… in longest(int) main.cpp:4
```

<!-- mac: this program ends without a report. Apple's compiler does not look for memory that was never freed, and a check that passes does not mean that all of it was. -->

That is a **leak**. The pointer `lengths` ended with the frame of `longest`, and with it the only note about where the
400 bytes are. When a program ends, the system takes all of its memory back, so a small leak in a short program harms
nobody. In a program that runs for weeks and leaks a little with each request, it eats the computer.

The report shows the line of the `new`, not the place where the `delete[]` is missing. Nobody but you can know where
that should be.

## The brackets have to match

`new int[n]` goes with `delete[]`, and `new int(7)` goes with `delete`. Mix them up and you have undefined behaviour:

```cpp crash mac=run windows=run
int main() {
    int* p = new int[10];
    delete p;
}
```

```
ERROR: AddressSanitizer: alloc-dealloc-mismatch (operator new [] vs operator delete) on 0x…
```

<!-- mac: the sanitizer does not look for this, so the program runs to its end. The warning when it compiles is all you get. -->
<!-- windows: the sanitizer does not look for this, so the program runs to its end. The warning when it compiles is all you get. -->

GCC warns about this one when it compiles. In larger programs, where the `new` and the `delete` are in different files,
it cannot.

## Now let the vector do it

Here is `longest` again, the way you would write it in C++.

```cpp run
#include <iostream>
#include <vector>

int longest(int count) {
    std::vector<int> lengths(count);
    for (int i = 0; i < count; ++i) {
        lengths[i] = i % 7;
    }
    int best = 0;
    for (int length : lengths) {
        if (length > best) {
            best = length;
        }
    }
    return best;
}

int main() {
    std::cout << longest(100) << "\n";
}
```

```output
6
```

The vector itself is a local variable. It holds an address on the heap, a length, and how much room there is. When it is
made, it calls `new` for you. When its lifetime ends, at the closing brace of `longest`, it gives the memory back. It
does so on every way out of the function: at the end, at a `return` in the middle, and when an exception passes through.

That is the great idea of C++: tie the thing on the heap to a variable on the stack, and let the end of the variable
clean up. `std::string` works the same way.

There is one more difference. `new int[n]` leaves rubbish in the elements, whatever those bytes held before.
`std::vector<int>(n)` sets them all to 0.

So the everyday advice is short. **Do not write `new` and `delete`.** Use a vector for many things, a string for text,
and for a single thing on the heap a smart pointer, which you will meet in the lesson about ownership. Write them by
hand when you build such a tool yourself. That is what the exercise is for.

## Remember

- `new T[n]` asks for room for `n` elements. `delete[]` gives it back. `new T(x)` goes with `delete`.
- Memory on the heap lives until you delete it, no matter which function has returned.
- One delete for each new. Too few is a leak.
- A vector or a string gives its memory back by itself when its lifetime ends.
- In ordinary code, use them instead of `new`.
