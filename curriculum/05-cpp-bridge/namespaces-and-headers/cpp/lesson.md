# Namespaces and headers

Your program grows, and one file is not enough. Two new problems appear at once. Names collide: your `Timer` and the
`Timer` of a library you use are both in the program. And the other files need to know your class, but not its insides.
C++ answers the first with namespaces, and the second with **headers**, which it has from C. A header is a file that is
made to be pasted into others. `#include` does the pasting, and nothing more.

## A family name for names

```cpp run
#include <iostream>
#include <string>

namespace kitchen {
struct Timer {
    int minutes = 0;
};

std::string describe(const Timer& t) {
    return std::to_string(t.minutes) + " minutes in the oven";
}
}  // namespace kitchen

namespace sport {
struct Timer {
    int rounds = 0;
};

std::string describe(const Timer& t) {
    return std::to_string(t.rounds) + " rounds";
}
}  // namespace sport

int main() {
    kitchen::Timer cake{40};
    sport::Timer boxing{12};
    std::cout << kitchen::describe(cake) << "\n";
    std::cout << describe(boxing) << "\n";
}
```

```output
40 minutes in the oven
12 rounds
```

There are two types called `Timer`, and nobody mixes them up. Their full names are `kitchen::Timer` and `sport::Timer`.
`std` is nothing else than such a namespace, the one of the standard library. Inside a namespace you do not write its
name: `describe` in `kitchen` finds the `Timer` next to it.

Look at the last line of `main`. There is no `sport::` in front of `describe`, and it still works. The compiler also
searches in the namespace where the type of an argument lives, and `boxing` comes from `sport`. You have used this from
the first day: `std::cout << text` finds the `<<` for strings in `std`, although you never wrote `std::operator<<`.

You may open a namespace as often as you like, in as many files as you like. A namespace inside another is written
`namespace shop::billing { ... }`.

## The shortcut and its price

You will see `using namespace std;` in many examples. It lets you leave out `std::`. Here is why this course never does
it.

```cpp fails
#include <algorithm>
#include <iostream>
using namespace std;

int count = 0;

int main() {
    count++;
    cout << count << "\n";
}
```

```
main.cpp:8:5: error: reference to 'count' is ambiguous
```

You never heard of `std::count`, and yet it is in your way. The library has thousands of names, and each new version
adds more, so a program that compiles today may stop compiling next year. In a header it is worse. Every file that
includes it gets the line too, and cannot get rid of it.

A single name is fine, inside a function or a `.cpp` file: `using std::cout;`. For a long name of your own, `namespace
fs = std::filesystem;` gives it a short one.

## A class in two files

A class has a side for its users, *what can I call*, and a side for its author, *how does it work*. They go into two
files. Here is a class for a parking garage, in three files.

```cpp
// garage.hpp
#pragma once

#include <string>
#include <vector>

namespace city {

// Remembers which cars are inside. A car is known by its plate.
class Garage {
public:
    explicit Garage(std::size_t places);

    // Returns false when the garage is full or the car is inside already.
    bool enter(const std::string& plate);

    std::size_t free_places() const { return places_ - plates_.size(); }

private:
    bool is_inside(const std::string& plate) const;

    std::size_t places_;
    std::vector<std::string> plates_;
};

}  // namespace city
```

```cpp
// garage.cpp
#include "garage.hpp"

#include <algorithm>

namespace city {

Garage::Garage(std::size_t places) : places_(places) {}

bool Garage::enter(const std::string& plate) {
    if (free_places() == 0 || is_inside(plate)) {
        return false;
    }
    plates_.push_back(plate);
    return true;
}

bool Garage::is_inside(const std::string& plate) const {
    return std::find(plates_.begin(), plates_.end(), plate)
        != plates_.end();
}

}  // namespace city
```

```cpp
// main.cpp
#include <iostream>

#include "garage.hpp"

int main() {
    city::Garage north(80);
    std::cout << north.enter("AB 123") << north.enter("AB 123") << "\n";
}
```

Your own header stands in quotes, `#include "garage.hpp"`. The compiler then looks in the folder of the file first.
`< >` is for the headers of libraries.

`#pragma once` means "paste this file only once". Every common compiler knows it. In C headers you often see three lines
with `#ifndef` that do the same. Without either, a header that is included twice in one file would define the class
twice.

In `garage.cpp`, each function gets its class in front: `Garage::enter`. That says "this is the `enter` that was
announced in `Garage`". Leave it out, and you define a new free function that has nothing to do with the class. Then the
compiler complains about names such as `plates_`, which a free function cannot know. `const` belongs to the function and
is repeated. `explicit` and first values for parameters stand only in the header.

Each `.cpp` is compiled alone, with the headers pasted in. That gives one **object file** each, and the **linker** joins
them to a program. In a terminal it is `g++ -std=c++20 main.cpp garage.cpp -o app`. If you forget `garage.cpp`, every
file is fine for itself, and the linker says:

```cpp fails
#include <string>

namespace city {
class Garage {
public:
    bool enter(const std::string& plate);
};
}  // namespace city

int main() {
    city::Garage north;
    return north.enter("AB 123") ? 0 : 1;
}
```

```
main.cpp:12:(.text+0x…): undefined reference to `city::Garage::enter(std::__cxx11::basic_string<char, std::char_traits<char>, std::allocator<char> > const&)'
```

`Undefined reference` means: announced, used, and never found. The body is missing, or its file was not part of the
build, or the two do not agree about the name or the parameters.

## What goes where

| In the header | In the `.cpp` |
| --- | --- |
| the class, with declarations of its functions | the bodies of longer functions |
| comments for the user | helpers that nobody else needs |
| very short bodies, inside the class | |
| the `#include`s the header itself needs | the `#include`s only the bodies need |

Private members have to stand in the header, although they are nobody's business. The compiler needs them to know how
large an object is. So a change to them means that every file which includes the header is compiled again.

Why may `free_places` have its body in the header, when many files include it? In C, a function body in a header leads
to `multiple definition`. A body written inside a class is **inline**. This word tells the linker: you will find this
function in several object files, they are all the same, keep one. A free function in a header needs the word in front
of it:

```cpp
inline int minutes(int hours) { return hours * 60; }
```

Helpers that belong to one `.cpp` go into a namespace without a name. That is the C++ way to say what `static` says in
C: nobody outside this file can see it, and it cannot collide with a helper in another file.

```cpp run
#include <iostream>

namespace {
int doubled(int n) {
    return n * 2;
}
}  // namespace

int main() {
    std::cout << doubled(21) << "\n";
}
```

```output
42
```

## Remember

- `namespace city { ... }` gives names a family name. Use `city::Garage` outside.
- Never write `using namespace` in a header.
- Header: the class and what its user has to know, with `#pragma once`. `.cpp`: the bodies, as `Garage::enter`.
- A free function with a body in a header needs `inline`. A helper in a `.cpp` belongs in a namespace without a name.
- `undefined reference` comes from the linker: the body is missing or was not built.
