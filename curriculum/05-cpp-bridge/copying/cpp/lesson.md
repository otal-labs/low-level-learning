# Copying

`b = a` copies an `int`, a string, a vector, and any struct made of these. You never wrote a line for that. The compiler
does it by copying the members one after the other. This is right for nearly every class, and badly wrong for one kind:
a class that holds a raw pointer to something it has to free.

## The copy you did not write

Here is a strip of lamps, each with a brightness. It owns an array on the heap and frees it in the destructor, as you
learned.

```cpp crash
#include <cstddef>
#include <iostream>

class Strip {
public:
    explicit Strip(std::size_t size) : size_(size),
        lamps_(new int[size]{}) {}
    ~Strip() { delete[] lamps_; }

    int& at(std::size_t i) { return lamps_[i]; }

private:
    std::size_t size_;
    int* lamps_;
};

int main() {
    Strip kitchen(3);
    Strip hall = kitchen;
    hall.at(0) = 9;
    std::cout << "kitchen: " << kitchen.at(0) << "\n";
}
```

The empty braces in `new int[size]{}` set all numbers to 0.

Two things go wrong. First it prints `kitchen: 9`, although only the hall was changed. Then it ends like this:

```
ERROR: AddressSanitizer: attempting double-free on 0x… in thread T0:
```

You wrote nothing about copying, so the compiler decided. It made the copy for `Strip hall = kitchen;` by copying
`size_` and `lamps_`. The pointer was copied, not what it points at:

```memory
{"areas": [
  {"name": "`kitchen`", "cells": [{"label": "size_", "value": "3"}, {"label": "lamps_", "to": "heap"}]},
  {"name": "`hall`", "below": true, "cells": [{"label": "size_", "value": "3"}, {"label": "lamps_", "to": "heap"}]},
  {"name": "heap", "array": ["9", "0", "0"]}
]}
```

This is a **shallow** copy. Now both think they own the array. `hall` ends first and frees it, and then `kitchen` frees
it again.

## Saying how to copy

A copy with an array of its own is a **deep** copy. You define it with two functions.

```cpp run
#include <algorithm>
#include <cstddef>
#include <iostream>

class Strip {
public:
    explicit Strip(std::size_t size) : size_(size),
        lamps_(new int[size]{}) {}

    Strip(const Strip& other) : size_(other.size_),
            lamps_(new int[other.size_]) {
        std::copy(other.lamps_, other.lamps_ + size_, lamps_);
    }

    Strip& operator=(const Strip& other) {
        if (this != &other) {
            int* fresh = new int[other.size_];
            std::copy(other.lamps_, other.lamps_ + other.size_, fresh);
            delete[] lamps_;
            lamps_ = fresh;
            size_ = other.size_;
        }
        return *this;
    }

    ~Strip() { delete[] lamps_; }

    int& at(std::size_t i) { return lamps_[i]; }
    std::size_t size() const { return size_; }

private:
    std::size_t size_;
    int* lamps_;
};

int main() {
    Strip kitchen(3);
    Strip hall = kitchen;
    hall.at(0) = 9;
    Strip attic(1);
    attic = hall;
    std::cout << kitchen.at(0) << " " << hall.at(0) << " " << attic.at(0)
              << "\n";
    std::cout << attic.size() << " lamps in the attic\n";
}
```

```output
0 9 9
3 lamps in the attic
```

`Strip(const Strip& other)` is the **copy constructor**. It runs when a *new* object is made from an old one. It gets
memory of its own and copies the numbers with `std::copy`, which takes the beginning, the end and the target.

`operator=` is the **copy assignment**. It runs when an object that *already exists* gets a new value. It has more to
do, because there is an old array to get rid of.

Which of the two runs does not depend on the sign `=`. Look at whether a new variable begins:

```cpp
Strip hall = kitchen;   // hall is new: copy constructor
attic = hall;           // attic was there: copy assignment
```

The copy constructor also runs when you pass a `Strip` by value to a function, and when `push_back` puts one into a
vector. That is where most accidental copies happen.

## Three details in the assignment

**The order.** Make the new array first and delete the old one afterwards. If `new` fails, it throws, and the object is
still as it was. The other way round, it would be left with a pointer to freed memory.

**Yourself.** `strip = strip;` looks silly, but `strips[i] = strips[j];` is the same thing when `i` equals `j`. Look at
what a version does that deletes first and forgets this case:

```cpp crash
#include <cstddef>

struct Strip {
    std::size_t size;
    int* lamps;

    explicit Strip(std::size_t n) : size(n), lamps(new int[n]{}) {}
    Strip(const Strip&) = delete;
    Strip& operator=(const Strip& other) {
        delete[] lamps;
        lamps = new int[other.size];
        for (std::size_t i = 0; i < other.size; i++) {
            lamps[i] = other.lamps[i];
        }
        size = other.size;
        return *this;
    }
    ~Strip() { delete[] lamps; }
};

int main() {
    Strip strips[] = {Strip(3), Strip(3)};
    strips[0].lamps[1] = 5;
    int chosen = 0;
    strips[0] = strips[chosen];
    return strips[0].lamps[1] == 5 ? 0 : 1;
}
```

No message this time. The program ends with 1: the 5 is gone. The old array was deleted, a new one took its place, and
then that one was copied into itself, with rubbish in it. `this` is the address of the object the function was called
on, so `this != &other` finds the case.

**The return value.** `return *this;` hands back the object itself, as a reference. It makes `a = b = c` work, as it
does with an `int`.

## The rule of three

Destructor, copy constructor, copy assignment. If a class needs one of them, it needs all three. The reason is always
the same: there is something in it that has to be given back, so it cannot simply be copied either. This is the **rule
of three**.

The compiler does not enforce it. It writes the missing ones for you without a word, and you have seen what comes out.
So whenever you write a destructor, stop and decide about the other two. There are three good answers:

1. **Copy deeply**, as above.
2. **Forbid it**: `Strip(const Strip&) = delete;` and the same for `operator=`. That is right for things that cannot be
   doubled, such as an open file or a lock.
3. **Do not own a raw pointer at all.** That is the best answer, if it is possible.

Here is the third one for our strip of lamps:

```cpp run
#include <cstddef>
#include <iostream>
#include <vector>

class Strip {
public:
    explicit Strip(std::size_t size) : lamps_(size) {}

    int& at(std::size_t i) { return lamps_[i]; }
    std::size_t size() const { return lamps_.size(); }

private:
    std::vector<int> lamps_;
};

int main() {
    Strip kitchen(3);
    Strip hall = kitchen;
    hall.at(0) = 9;
    std::cout << kitchen.at(0) << " " << hall.at(0) << "\n";
}
```

```output
0 9
```

The three functions are gone, and the class is right. The compiler still copies member by member, but now the member is
a vector, and a vector knows how to copy itself. So write the three functions once, to understand what a vector does for
you. After that, let it.

## Remember

- Without your help, a class is copied member by member. A raw pointer is then shared.
- `T(const T&)` makes a new object from an old one. `operator=(const T&)` overwrites one that exists.
- In the assignment: get the new thing, free the old one, survive `x = x`, return `*this`.
- Destructor, copy constructor, copy assignment: all three or none.
- With vectors and strings as members you need none.
