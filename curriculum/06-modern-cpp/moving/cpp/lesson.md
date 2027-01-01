# Moving

You fill a vector with a million numbers in a function and return it. Copying a million numbers just to throw the
original away a moment later would be a waste. And a `unique_ptr` cannot be copied at all, and still you can return one.
Both work because an object that is about to end can **hand over** what it owns. That is moving, and you have used it
since the lesson about ownership. Now you look inside.

## What a move does

A class that announces what happens to it makes this visible.

```cpp run
#include <cstddef>
#include <iostream>
#include <utility>

class Tape {
public:
    explicit Tape(std::size_t seconds) : seconds_(seconds),
            samples_(new int[seconds]{}) {
        std::cout << "record " << seconds_ << "\n";
    }

    Tape(const Tape& other) : seconds_(other.seconds_),
            samples_(new int[other.seconds_]) {
        for (std::size_t i = 0; i < seconds_; i++) {
            samples_[i] = other.samples_[i];
        }
        std::cout << "copy " << seconds_ << "\n";
    }

    Tape(Tape&& other) noexcept : seconds_(other.seconds_),
            samples_(other.samples_) {
        other.seconds_ = 0;
        other.samples_ = nullptr;
        std::cout << "move " << seconds_ << "\n";
    }

    Tape& operator=(const Tape&) = delete;

    ~Tape() { delete[] samples_; }

    std::size_t seconds() const { return seconds_; }

private:
    std::size_t seconds_;
    int* samples_;
};

int main() {
    Tape first(600);
    Tape second = first;
    Tape third = std::move(first);
    std::cout << first.seconds() << " " << second.seconds() << " "
              << third.seconds() << "\n";
}
```

```output
record 600
copy 600
move 600
0 600 600
```

The copy got new memory and copied 600 numbers. The move copied one size and one address, whatever the length of the
tape:

```memory
{"steps": [
  {"title": "before", "areas": [
    {"name": "`first`", "cells": [{"label": "seconds_", "value": "600"}, {"label": "samples_", "to": "heap"}]},
    {"name": "heap", "cells": [{"value": "600 samples"}]}]},
  {"title": "after `Tape third = std::move(first);`", "areas": [
    {"name": "`first`", "cells": [{"label": "seconds_", "value": "0"}, {"label": "samples_", "value": "nullptr"}]},
    {"name": "`third`", "below": true, "cells": [{"label": "seconds_", "value": "600"}, {"label": "samples_", "to": "heap"}]},
    {"name": "heap", "cells": [{"value": "600 samples"}]}]}
]}
```

Look at the **move constructor**, `Tape(Tape&& other)`. It takes what `other` has. Then it empties `other`, and that
second step is not politeness. `other` will still end, and its destructor will run. If it still had the address, the
samples would be freed twice. `delete[] nullptr` does nothing, so an empty tape ends without harm.

## Two kinds of reference

`Tape&&` is an **rvalue reference**. It accepts only things that are about to end anyway: temporaries, and things
somebody has explicitly given up. So there are two constructors, and the compiler picks by what you hand it:

| You write | It is | Runs |
| --- | --- | --- |
| `Tape b = a;` | something with a name that lives on | copy |
| `Tape b = make_tape();` | a value in passing | move, or nothing at all |
| `Tape b = std::move(a);` | something you give up | move |

"Nothing at all" is no mistake. If a function returns a fresh object, the compiler builds it right in the place where it
is wanted. That is why `return tape;` for a local variable is best left alone. Do not write `return std::move(tape);`:
it adds a move that would not have been there.

## std::move does not move

The name is misleading. `std::move(a)` changes nothing. It is a cast that says: treat `a` as something that may be
emptied. If then nobody takes it, nothing happens. See what this does to a `const` object:

```cpp run
#include <iostream>
#include <string>
#include <utility>

int main() {
    const std::string fixed = "a long line of text that lives on the heap";
    std::string plain = "another long line of text that lives there";
    std::string a = std::move(fixed);
    std::string b = std::move(plain);
    std::cout << fixed.size() << " " << plain.size() << "\n";
}
```

```output
42 0
```

`fixed` may not be changed, so it cannot be emptied, and the compiler silently made a copy. If you expect a move and get
none, look for a `const`.

What is in `plain` afterwards? Here it is empty. The standard only promises that a moved-from string is *valid*, with
some content you do not know. So two things make sense with an object after moving from it: let it end, or give it a new
value. For `unique_ptr` the promise is stronger. It is `nullptr`.

GCC does not warn you when you use it all the same. For your own classes, decide what empty means, and say it.

## Taking and keeping

This is where you will write `std::move` most often. An object wants to keep a string it is given.

```cpp run
#include <iostream>
#include <string>
#include <utility>
#include <vector>

class Playlist {
public:
    explicit Playlist(std::string name) : name_(std::move(name)) {}

    void add(std::string song) { songs_.push_back(std::move(song)); }

    void print() const {
        std::cout << name_ << ":";
        for (const std::string& song : songs_) {
            std::cout << " " << song;
        }
        std::cout << "\n";
    }

private:
    std::string name_;
    std::vector<std::string> songs_;
};

int main() {
    Playlist evening("evening");
    std::string favourite = "harbour";
    evening.add(favourite);
    evening.add("snow");
    evening.print();
    std::cout << "still mine: " << favourite << "\n";
}
```

```output
evening: harbour snow
still mine: harbour
```

The parameter is taken by value. `add(favourite)` makes one copy, because `favourite` lives on. `add("snow")` makes a
temporary string and copies nothing. In both cases, the parameter `song` belongs to the function, which moves it into
the vector. Inside the function `song` has a name, so without `std::move` it would be copied once more.

For parameters you only look at, `const T&` stays right.

## The rule of five

A class that owns something by hand needs the three functions from the lesson about copying. If it should also be
movable, two more join them: the move constructor and the **move assignment**. That makes five.

```cpp
Tape& operator=(Tape&& other) noexcept {
    std::swap(seconds_, other.seconds_);
    std::swap(samples_, other.samples_);
    return *this;
}
```

Swapping is a neat way to write it. The other one gets our old samples, and frees them when it ends. Nothing is lost,
and `t = std::move(t)` does no harm.

Mark both moves `noexcept`: "this never throws". It is more than decoration. When a vector grows, it has to bring its
elements into the new memory. It moves them if the move cannot fail. If it could fail half way, neither row would be
complete, so without `noexcept` the vector copies instead, if the class can be copied.

If you write a destructor or a copy, the compiler no longer makes moves for you. Then `std::move` quietly copies. So
your choice is: all five, or none.

## The rule of zero

None is better. A class with a `std::vector<int>` instead of `int*` can be copied and moved, frees everything, and you
wrote none of the five. The compiler moves member by member. Members that manage themselves make a class that manages
itself. This is called the **rule of zero**, and nearly all of your classes should follow it.

Write the five only for a class whose single job is to own one thing. In a program of ten thousand lines there may be
two or three.

## Remember

- A copy makes a second one. A move takes over what the other owns and leaves it empty.
- `T(T&& other) noexcept`: take the pointer, then set the other's to `nullptr`.
- `std::move(x)` only gives permission. After it, assign to `x` or leave it alone.
- Keep a value: take it by value, then `std::move` it into the member.
- All five functions or none. Prefer none, with members that look after themselves.
