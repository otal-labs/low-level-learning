# Ownership

You find this line in somebody's header:

```cpp
Order* next_order();
```

Do you have to `delete` what it returns? If you do and should not, that is a double free. If you do not and should, that
is a leak. A raw pointer cannot tell you. C++ has a type that can, and with it the compiler enforces the answer.

## One owner

For each thing on the heap, somebody has the duty to delete it. That part of the program is the **owner**. Everybody
else who has the address only **borrows** it: they may use it, but they neither delete it nor keep it for longer than
the owner does. No owner is a leak, and two owners are a double free. So most of the bugs from the last lesson are
really a question nobody answered.

You already use owners all the time. A `std::vector` owns its elements and a `std::string` its characters. For a single
thing on the heap, the owner is `std::unique_ptr`.

```cpp run
#include <iostream>
#include <memory>
#include <string>

struct Order {
    std::string dish;
    int table = 0;
};

std::unique_ptr<Order> take_order(std::string dish, int table) {
    auto order = std::make_unique<Order>();
    order->dish = dish;
    order->table = table;
    return order;
}

int main() {
    std::unique_ptr<Order> order = take_order("soup", 4);
    std::cout << order->dish << " for table " << order->table << "\n";
}
```

```output
soup for table 4
```

`std::make_unique<Order>()` makes an `Order` on the heap and gives you its owner. `auto` lets the compiler write the
type, which would be `std::unique_ptr<Order>` here. You use it like a pointer, with `->` and `*`, and it is false in an
`if` when it owns nothing.

There is no `delete`, and there is no leak. When `order` reaches the end of `main`, the `unique_ptr` deletes what it
owns. And the question about the return value has an answer you can read: `std::unique_ptr<Order>` says "this is yours
now".

It needs no extra memory. Inside is one pointer, and `sizeof` says 8.

## There cannot be two

What happens when you copy an owner? Run it.

```cpp fails
#include <memory>

int main() {
    auto first = std::make_unique<int>(7);
    auto second = first;
}
```

```
main.cpp:5:19: error: use of deleted function 'std::unique_ptr<_Tp, _Dp>::unique_ptr(const std::unique_ptr<_Tp, _Dp>&) [with _Tp = int; _Dp = std::default_delete<int>]'
```

The message is long, and the important part is at the front: `use of deleted function`. It has nothing to do with
`delete`. It means that the authors of `unique_ptr` have forbidden the copy. If it were allowed, two owners would delete
the same thing. In the last lesson, this mistake showed itself when the program ran. Now it does not compile.

You can hand ownership over instead, and you have to say so:

```cpp run
#include <iostream>
#include <memory>

int main() {
    auto first = std::make_unique<int>(7);
    auto second = std::move(first);
    std::cout << "first owns " << (first ? "something" : "nothing") << "\n";
    std::cout << "second owns " << *second << "\n";
}
```

```output
first owns nothing
second owns 7
```

```memory
{"steps": [
  {"title": "before", "areas": [
    {"cells": [{"label": "first", "to": "heap"}]},
    {"name": "heap", "cells": [{"value": "7"}]}]},
  {"title": "after", "areas": [
    {"cells": [{"label": "first", "value": "nullptr"}, {"label": "second", "to": "heap"}]},
    {"name": "heap", "cells": [{"value": "7"}]}]}
]}
```

(In `first ? "something" : "nothing"` the `unique_ptr` is the condition, as in an `if`.)

The 7 did not move at all. Only the duty to delete it did. `std::move` marks `first` as something that may be emptied,
and `second` takes its pointer. Later, a whole lesson is about moving. Until then this is enough: after `std::move(x)`,
`x` owns nothing, and you give it something new before you use it again.

Why did `return order;` in the first program need no `std::move`? The variable ends there anyway, so the compiler hands
it over by itself.

## Borrowing

A function that only uses the thing does not need the owner. Give it a plain pointer, which you get with `get()`:

```cpp run
#include <iostream>
#include <memory>
#include <string>
#include <utility>
#include <vector>

struct Order {
    std::string dish;
    int table = 0;
};

// Borrows: looks at the order for as long as the call lasts.
void announce(const Order* order) {
    std::cout << order->dish << " for table " << order->table << "\n";
}

// Takes over: the order belongs to this function, and is gone when it ends.
void serve(std::unique_ptr<Order> order) {
    std::cout << "serving " << order->dish << "\n";
}

int main() {
    std::vector<std::unique_ptr<Order>> open;
    open.push_back(std::make_unique<Order>("soup", 4));
    open.push_back(std::make_unique<Order>("rice", 9));

    announce(open[1].get());
    serve(std::move(open[0]));
    std::cout << (open[0] ? "still open" : "served") << "\n";
}
```

```output
rice for table 9
serving soup
served
```

Now the types in the declarations are the agreement:

| Parameter | It says |
| --- | --- |
| `const Order*` | I borrow it and only look |
| `Order*` | I borrow it and may change it |
| `std::unique_ptr<Order>` | I take it over |

In modern C++, a raw pointer means "borrowed". That only works if everybody keeps to it, so never write `delete` on a
pointer from `get()`. The owner will do it too:

```cpp crash
#include <memory>

int main() {
    auto price = std::make_unique<int>(12);
    int* borrowed = price.get();
    delete borrowed;
}
```

```
ERROR: AddressSanitizer: attempting double-free on 0x… in thread T0:
```

## Do you need the heap at all?

Often not. `Order order;` as a local variable, or a `std::vector<Order>`, has an owner too, and is simpler and faster.
Use a `unique_ptr` when the thing has to outlive the block that made it and cannot be returned as a value, when it may
be there or not and is large, or when each node of a list or tree has to own the next. For most things, a value does.

## Remember

- Everything on the heap has exactly one owner, who deletes it.
- `std::make_unique<T>()` makes a thing and its owner. The end of the owner deletes the thing.
- A `unique_ptr` cannot be copied. `std::move` hands it over and leaves the old one empty.
- Raw pointers borrow. Never delete what you got from `get()`.
- Prefer a plain value or a vector when it is enough.
