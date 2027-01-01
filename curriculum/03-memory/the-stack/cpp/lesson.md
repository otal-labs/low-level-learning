# The stack

Here is a function that picks the better of two offers and returns it as a pointer. It looks reasonable, and it is
broken.

```cpp crash
#include <iostream>

struct Offer {
    int price;
    int days;
};

Offer* cheaper(Offer a, Offer b) {
    Offer* best = &a;
    if (b.price < a.price) {
        best = &b;
    }
    return best;
}

int main() {
    Offer* best = cheaper({120, 3}, {95, 10});
    std::cout << best->price << "\n";
}
```

The program is stopped in `main`, at `best->price`. To see why, you need to know where `a` and `b` were, and for how
long.

## Every call gets a frame

When a function is called, it needs room for its parameters, its local variables, and a note about where to go on after
`return`. This room is called its **frame**. Frames lie on top of each other in a part of memory called the **stack**. A
call puts a frame on top. A return takes it away.

You have seen this stack before, when you drew the calls of a recursive function. Now look at it as memory:

```memory
{"steps": [
  {"title": "during `cheaper`", "areas": [
    {"name": "frame of `cheaper`", "cells": [{"label": "a", "value": "120, 3"}, {"label": "b", "value": "95, 10"}]},
    {"name": "frame of `main`", "below": true, "cells": [{"label": "best"}]}]},
  {"title": "after it returned", "areas": [
    {"name": "free for the next call", "cells": [{"label": "a", "value": "120, 3", "bad": true}, {"label": "b", "value": "95, 10", "bad": true}]},
    {"name": "frame of `main`", "below": true, "cells": [{"label": "best", "to": "b"}]}]}
]}
```

`b` is a parameter, so it is a copy that lives in the frame of `cheaper`. Its address is returned to `main`, correctly.
But by the time `main` uses it, the frame is gone, and with it `b`. The next call builds its own frame in the same
place.

The time from when a variable begins to exist until it ends is its **lifetime**. A local variable lives until the end of
the block `{ }` it was declared in. An address does not keep it alive. A pointer to something whose lifetime is over is
called **dangling**.

## Reading the report

```
ERROR: AddressSanitizer: stack-use-after-return on address 0x…
READ of size 4 at 0x… thread T0
Address 0x… is located in stack of thread T0 at offset 64 in frame
  #0 0x… in cheaper(Offer, Offer) main.cpp:8
  [64, 72) 'b' (line 8) <== Memory access at offset 64 is inside this variable
```

`stack-use-after-return` is the name of this mistake: something used memory of a stack frame after its function
returned. The report even names the variable that is gone, `b`, and the line that declared it.

What would happen without the sanitizer? Perhaps it prints 95, because nothing has overwritten the bytes yet. Perhaps it
prints rubbish. It can be right on your computer for a year and break when you change something else. That is what
**undefined behaviour** means: C++ makes no promise at all about what the program does.

## Return the value

The repair makes the program shorter:

```cpp run
#include <iostream>

struct Offer {
    int price;
    int days;
};

Offer cheaper(Offer a, Offer b) {
    if (b.price < a.price) {
        return b;
    }
    return a;
}

int main() {
    Offer best = cheaper({120, 3}, {95, 10});
    std::cout << best.price << " in " << best.days << " days\n";
}
```

```output
95 in 10 days
```

A returned value is handed to the caller before the frame goes away, so nothing dangles. It is the normal way to give
something back in C++, and it works for strings and vectors too. You may worry that returning a vector with a million
elements copies them all. It does not. The compiler builds the vector where the caller wants it, or hands over the
elements without touching each one. How that works is a topic for later. That you can rely on it is worth knowing now.

## A block is enough

A lifetime can end before the function does. Predict whether this one is caught.

```cpp crash
#include <iostream>
#include <span>
#include <vector>

int main() {
    std::span<const int> chosen;
    for (int day = 1; day <= 3; ++day) {
        std::vector<int> visitors = {day * 10, day * 20};
        if (day == 2) {
            chosen = visitors;
        }
    }
    std::cout << chosen[0] << "\n";
}
```

```
ERROR: AddressSanitizer: heap-use-after-free on address 0x…
READ of size 4 at 0x… thread T0
  #0 0x… in main main.cpp:13
freed by thread T0 here:
```

`visitors` is declared inside the loop, so it lives for one turn of the loop. When it ended, it gave back the memory of
its elements. The span only remembers where they were. A span looks at elements and does not own them, and here you see
what that costs when you keep one too long. This time the report says `heap-use-after-free`, because a vector keeps its
elements in another part of memory, the heap. The mistake is the same: the address outlived the thing.

If the chosen numbers have to survive the loop, declare `chosen` as a `std::vector<int>`. Then `chosen = visitors;`
copies the elements, and `chosen` owns the copies.

## Which direction is safe

Handing an address, a pointer or a span **into** a call is fine. While the called function runs, the frame of the caller
lies underneath and cannot go away. That is why a span is such a good parameter.

Handing one **out** needs a reason. It is right when the thing lives somewhere that outlasts the function: an element of
a vector whose address the caller gave you, for example. It is wrong for anything the function declared itself,
including its parameters.

Ask one question about every pointer and span: who keeps the thing alive, and will that still be true when I use it?

## The stack is small

On Linux, the stack usually has 8 megabytes. That is plenty for many frames of a few hundred bytes, but not for
`std::array<int, 4000000>`, which needs 16 megabytes in a single frame. Such a program ends with `stack-overflow`, like
recursion without a base case. A `std::vector` of the same length works, because only a small part of it, about 24
bytes, is on the stack. Its elements are on the heap. That comes next.

## Remember

- Each call gets a frame on the stack for its parameters and local variables. Returning ends their lifetime.
- An address does not keep a variable alive. Never return a pointer or a span to something local.
- Return values. Strings and vectors too: it does not copy every element.
- Handing the address of a local into a call is fine.
- `stack-use-after-return` names the variable that is already gone.
