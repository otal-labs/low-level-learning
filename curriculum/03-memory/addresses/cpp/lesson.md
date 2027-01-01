# Addresses

C++ lets you work for a long time without asking where a variable is. But vectors, strings, and nearly every error a
sanitizer reports are about places in memory. Once you can picture those places, the reports read like plain sentences.
So look underneath now.

## Memory is a long row of numbered bytes

Memory is one long row of **bytes**. A byte holds a number from 0 to 255. Every byte has its own number, counted from
the beginning of the row, and that number is its **address**.

A variable takes up one or more bytes next to each other. `sizeof` says how many.

```cpp run
#include <iostream>

int main() {
    char grade = 'B';
    int year = 2027;
    double price = 4.5;
    std::cout << "char   " << sizeof grade << "\n";
    std::cout << "int    " << sizeof year << "\n";
    std::cout << "double " << sizeof price << "\n";
}
```

```output
char   1
int    4
double 8
```

An `int` needs four bytes because one byte could not count past 255. The address of a variable is the address of its
first byte.

`&` in front of a variable means "the address of". Run this twice.

```cpp run
#include <iostream>

int main() {
    int year = 2027;
    std::cout << "year holds " << year << "\n";
    std::cout << "year lives at " << &year << "\n";
}
```

You will see something like `0x7ffc1a2b3c40`. The `0x` says that the number is written in base 16, which is only a
shorter way to write large numbers. The second run probably shows another address. The system puts your program's
variables somewhere else each time, so an address is never something to remember between runs.

## A variable that holds an address

An address can be kept in a variable. Such a variable is called a **pointer**.

```cpp run
#include <iostream>

int main() {
    int year = 2027;
    int* p = &year;
    std::cout << *p << "\n";
    *p = 1999;
    std::cout << year << "\n";
}
```

```output
2027
1999
```

`int* p` declares a pointer called `p`. It is meant to hold the address of an `int`. Then `*p` means "the thing at that
address". You can read it, and you can store into it. The line `*p = 1999;` never mentions `year`, and still `year`
changed, because there is only one `int` here with two ways to reach it.

```memory
{"areas": [
  {"cells": [{"label": "p", "value": "1000", "to": "year", "address": "1008"}]},
  {"cells": [{"label": "year", "value": "2027", "address": "1000"}]}
]}
```

(Real addresses are longer. Small ones are easier to read in a drawing.)

The star has two jobs, and this confuses nearly everyone at first. In a declaration, `int* p` says what `p` **is**. In
an instruction, `*p` **goes** to where `p` points. So these two are different:

```cpp
p = &year;   // change where p points
*p = 5;      // change what is there
```

## Letting a function change your variable

A function gets copies of what you hand it. Before you run this, predict both lines.

```cpp run
#include <iostream>

void add_copy(int total, int minutes) {
    total = total + minutes;
}

void add_real(int* total, int minutes) {
    *total = *total + minutes;
}

int main() {
    int walked = 30;
    add_copy(walked, 15);
    std::cout << walked << "\n";
    add_real(&walked, 15);
    std::cout << walked << "\n";
}
```

```output
30
45
```

`add_copy` changed its own copy of 30, and the copy was gone when the function ended. `add_real` also got a copy, but a
copy of an address. A copied address leads to the same place, the way a copied street address leads to the same house.

The `&` in the call has a nice side effect: a reader sees at once that `walked` may change there.

You know the other way to do this: a reference, like `std::vector<int>&`. It is usually an address too, one that the
compiler follows for you. The C++ bridge compares the two.

## Pointing at nothing

A pointer has one ability that the thing itself does not have. It can say "there is nothing". That value is `nullptr`,
and an `if` can test for it. This makes a pointer a good way to say that something is not there:

```cpp run
#include <iostream>
#include <vector>

struct Item {
    int code;
    int stock;
};

Item* find(std::vector<Item>* shelf, int code) {
    for (std::size_t i = 0; i < shelf->size(); ++i) {
        if ((*shelf)[i].code == code) {
            return &(*shelf)[i];
        }
    }
    return nullptr;
}

int main() {
    std::vector<Item> shelf = {{10, 4}, {20, 0}, {30, 9}};
    Item* found = find(&shelf, 30);
    if (found) {
        found->stock = found->stock - 1;
        std::cout << "one sold, " << found->stock << " left\n";
    }
    if (!find(&shelf, 77)) {
        std::cout << "there is no 77\n";
    }
}
```

```output
one sold, 8 left
there is no 77
```

`if (found)` is true when the pointer points at something. `found->stock` is short for `(*found).stock`: go to the
struct, take its member. Use `.` when you have the thing itself and `->` when you have its address. Because `find`
returned the address of the item on the shelf and not a copy of the item, the sale changed the real one.

What if you skip the test?

```cpp crash
#include <iostream>

int main() {
    int* p = nullptr;
    std::cout << *p << "\n";
}
```

The program is stopped, and the report says why:

```
main.cpp:5:24: runtime error: load of null pointer of type 'int'
```

A **load** is a read from memory. Line 5 read an `int` through a null pointer. When you see this message, do not ask
what is wrong with line 5. Ask why the pointer was null when it got there.

A pointer you never gave a value is worse than a null one. It holds whatever was in those bytes before, so it points at
a random place, and nothing can test for that. Give every pointer a value when you declare it, `nullptr` if you have
nothing better.

## Two small traps

In `int* a, b;` only `a` is a pointer, and `b` is a plain `int`. The star belongs to the name after it. One declaration
on each line avoids the question.

And `std::cout << p` prints an address for every kind of pointer but one. A `char*` is taken for the beginning of a
piece of text, so the text is printed. That is an old habit from C, where text is handled by the address of its first
character.

## Remember

- An address is the number of a byte. A variable's address is that of its first byte.
- `&x` is where `x` lives. `*p` is the thing at the address in `p`.
- Functions get copies. To let one change your variable, you can hand it the address.
- `nullptr` means "points at nothing". Test for it. Going there ends the program.
- `p->member` is short for `(*p).member`.
