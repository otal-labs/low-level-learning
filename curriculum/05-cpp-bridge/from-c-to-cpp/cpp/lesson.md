# From C to C++

Most small C programs are nearly C++ programs already. You could rename `main.c` to `main.cpp`, change a cast or two,
and carry on as before. Many people do that, and they write C with a new compiler. The point of C++ is something else:
most of the bugs that people hunt in C, the forgotten `free`, the buffer one byte too short, the length that does not
fit the array, can be made impossible by the types you choose.

## The same program twice

A van delivers to a list of towns, and the driver wants to know how many there are and which has the longest name. This
is the whole program in C. If you did the earlier stages in C++, read it all the same: `malloc` and `free` are the
`new[]` and `delete[]` of C, `realloc` moves a piece of memory to a larger place, `printf` prints, and `scanf` reads a
word into `town`. A day will come when you have to read code like this.

```c
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

int main(void) {
    char **towns = NULL;
    size_t count = 0;
    size_t room = 0;
    char town[64];
    while (scanf("%63s", town) == 1) {
        if (count == room) {
            room = room == 0 ? 4 : 2 * room;
            char **more = realloc(towns, room * sizeof *more);
            if (more == NULL) {
                return 1;
            }
            towns = more;
        }
        towns[count] = malloc(strlen(town) + 1);
        if (towns[count] == NULL) {
            return 1;
        }
        strcpy(towns[count], town);
        count++;
    }

    const char *longest = "";
    for (size_t i = 0; i < count; i++) {
        if (strlen(towns[i]) > strlen(longest)) {
            longest = towns[i];
        }
    }
    printf("%zu towns, the longest is %s\n", count, longest);

    for (size_t i = 0; i < count; i++) {
        free(towns[i]);
    }
    free(towns);
    return 0;
}
```

Count the lines that are about towns, and then the lines that are about memory. Memory wins. And each of its lines can
be wrong in a way that no compiler sees: forget the `+ 1`, forget one of the two kinds of `free`, or write `%64s`. Even
without a mistake there is a limit in it. A name of 70 letters is silently cut into two towns.

Here is the C++ version. Count again.

```cpp run
#include <iostream>
#include <string>
#include <vector>

int main() {
    std::vector<std::string> towns;
    std::string town;
    while (std::cin >> town) {
        towns.push_back(town);
    }

    std::string longest;
    for (const std::string& t : towns) {
        if (t.size() > longest.size()) {
            longest = t;
        }
    }
    std::cout << towns.size() << " towns, the longest is " << longest
              << "\n";
}
```

```input
Ghent Rotterdam Lille
```

```output
3 towns, the longest is Rotterdam
```

Not one line is about memory, and there is no limit. Go through what took the place of what:

| In C | In C++ |
| --- | --- |
| `char name[64]`, `strcpy`, `strlen`, `strcmp` | `std::string`, `=`, `size()`, `==` |
| `malloc`, `realloc`, `free`, `count` and `room` | `std::vector` |
| `scanf("%63s", name)` | `std::cin >> name` |
| `printf("%s\n", name)` | `std::cout << name << "\n"` |
| a pointer parameter, so that a function can change something | a reference, `&` |
| `NULL` | `nullptr` |

`>>` reads into a variable and `<<` prints one. Both look at the type of the variable, so there is no `%d` that could be
wrong. A `std::string` grows until the word fits. When `towns` ends at the closing brace of `main`, it gives back its
memory, and so does each string in it.

`std::` in front of a name says that it comes from the standard library. The headers have no `.h`: `<string>` is the C++
string. `<string.h>` still exists and is the old one from C.

## Copies are real copies

Here is a difference that surprises people who come from C. Predict both lines.

```cpp run
#include <iostream>
#include <string>
#include <vector>

int main() {
    std::vector<std::string> monday = {"bread", "milk"};
    std::vector<std::string> tuesday = monday;
    tuesday[0] = "rice";
    std::cout << monday[0] << "\n" << tuesday[0] << "\n";
}
```

```output
bread
rice
```

In C, the names of two arrays or two pointers may well mean the same memory. In C++, `=` on a vector or a string copies
everything, down to the last character. The two are independent afterwards. That is safe, and it has a price: copying a
million strings takes time. So a good part of C++ is about saying when you do *not* want a copy.

## References instead of pointers

For that there is the **reference**. It is a second name for something that already exists.

```cpp run
#include <iostream>
#include <string>
#include <vector>

void add_stop(std::vector<std::string>& route, const std::string& town) {
    route.push_back(town);
}

int main() {
    std::vector<std::string> route;
    add_stop(route, "Ghent");
    add_stop(route, "Lille");
    std::cout << route.size() << " stops\n";
}
```

```output
2 stops
```

In C the first parameter would be a pointer: `add_stop(&route, ...)` at the call, and `->` inside. A reference does the
same work without the signs. It cannot be null, so there is nothing to test. `const std::string&` means: do not copy the
name, and do not let me change it. The next lesson is only about references.

## Let the compiler write the type

```cpp run
#include <iostream>
#include <string>
#include <vector>

struct Parcel {
    std::string town;
    int grams = 0;
};

int main() {
    std::vector<Parcel> van = {{"Ghent", 700}, {"Lille", 1200}};
    for (auto& parcel : van) {
        parcel.grams += 50;
    }
    auto total = 0;
    for (const auto& parcel : van) {
        total += parcel.grams;
    }
    std::cout << total << " g\n";
}
```

```output
2000 g
```

`auto` means "the type of what stands on the right". The compiler knows it anyway. It is still a fixed type, chosen
while compiling. `total` is an `int` and stays one.

`for (auto& parcel : van)` walks through all elements. Each time round, `parcel` is another name for the next one. Leave
out the `&` and you get a copy: the first loop would add 50 grams to a copy and throw it away, and nothing would warn
you. Take this as a habit:

- `const auto&` to look at the elements,
- `auto&` to change them,
- plain `auto` when you want a copy, or for something small like an `int`.

A struct is a type of its own in C++, so it is `Parcel` and not `struct Parcel`, and its members can have first values.

## What the compiler no longer lets through

C++ is stricter about types. In C this line is normal. Here it is an error.

```cpp fails
#include <cstdlib>

int main() {
    int* weights = malloc(10 * sizeof(int));
    std::free(weights);
}
```

```
main.cpp:4:26: error: invalid conversion from 'void*' to 'int*' [-fpermissive]
```

In C a `void*` turns into any other pointer by itself. C++ asks you to say so. You could write the cast. But the message
is a hint that you are holding the wrong tool: ten numbers are a `std::vector<int> weights(10);`, all set to 0, with a
length, and freed at the end.

There is a second trap with `malloc`, and the compiler does not see it. It hands out bytes and makes nothing in them. A
`std::string` in memory from `malloc` was never begun. It has a random length and a random address, and using it is
undefined behaviour. So in C++, leave `malloc` to C libraries that ask for it.

Numbers get some of the strictness too, if you use braces:

```cpp fails
int main() {
    int grams{2.75};
    return grams;
}
```

```
main.cpp:2:15: error: narrowing conversion of '2.75e+0' from 'double' to 'int' [-Wnarrowing]
```

`int grams = 2.75;` is accepted and silently makes 2 out of it. With braces, a value that would lose something is
refused.

## Printing in columns

What `printf` does with `%6.2f`, `std::format` does with `{:6.2f}`. The braces mark the place, and the type is known, so
you only say how it should look.

```cpp run
#include <format>
#include <iostream>

int main() {
    std::cout << std::format("{:<8}|{:>6}|{:>7.2f}\n", "Ghent", 700, 4.5);
    std::cout << std::format("{:<8}|{:>6}|{:>7.2f}\n", "Lille", 1200, 11.0);
}
```

```output
Ghent   |   700|   4.50
Lille   |  1200|  11.00
```

`<` and `>` push to the left or the right, the number is the width, and `.2f` means two digits after the point. `printf`
still works in C++. The difference is that a wrong type in `std::format` does not compile.

## Remember

- `std::string` and `std::vector` replace buffers, `malloc` and `free`. They copy completely with `=`.
- `T&` is another name for something. `const T&` looks without copying.
- `for (const auto& x : list)` to look, `for (auto& x : list)` to change.
- `auto` takes the type from the right side. The type is fixed all the same.
- Seeing `malloc`, `strcpy` or a cast in new C++ code is a reason to stop and look for the type that does it for you.
