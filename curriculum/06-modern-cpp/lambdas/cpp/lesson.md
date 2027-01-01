# Lambdas

You want to sort flats by price per square metre. `std::sort` will ask you, for two flats, which one comes first. So you
need a small function that is used in one place only. With what you know, it goes somewhere above `main`, needs a name,
and cannot see any of your local variables. A **lambda** is a function without a name, written right in the place where
you need it.

```cpp run
#include <algorithm>
#include <iostream>
#include <string>
#include <vector>

struct Flat {
    std::string street;
    int rent = 0;
    int size = 0;
};

int main() {
    std::vector<Flat> flats = {{"Mill Road", 900, 45},
        {"Harbour", 1200, 80}, {"Old Town", 700, 30}};
    std::sort(flats.begin(), flats.end(), [](const Flat& a, const Flat& b) {
        return a.rent * b.size < b.rent * a.size;
    });
    for (const Flat& flat : flats) {
        std::cout << flat.street << "\n";
    }
}
```

```output
Harbour
Mill Road
Old Town
```

From `[]` to the last `}` is the lambda. The parentheses hold the parameters, as in any function, and the compiler works
out the type of the answer from the `return`. The answer means "`a` comes before `b`". (Multiplying crosswise compares
the two fractions without dividing, so nothing is rounded.)

## Remembering what is around it

The brackets are not decoration. Suppose the user gives a limit:

```cpp fails
#include <algorithm>
#include <iostream>
#include <vector>

int main() {
    int limit = 1000;
    std::vector<int> rents = {900, 1200, 700};
    std::cout << std::count_if(rents.begin(), rents.end(),
        [](int rent) { return rent <= limit; });
}
```

```
main.cpp:8:90: error: 'limit' is not captured
```

`std::count_if` counts the elements for which the function says yes. The lambda uses `limit`, a local variable of
`main`, and it has to say so. That is what the brackets are for. They are the **capture list**.

```cpp run
#include <algorithm>
#include <iostream>
#include <vector>

int main() {
    int limit = 1000;
    std::vector<int> rents = {900, 1200, 700};
    std::cout << std::count_if(rents.begin(), rents.end(),
        [limit](int rent) { return rent <= limit; }) << "\n";

    int total = 0;
    std::for_each(rents.begin(), rents.end(),
        [&total](int rent) { total += rent; });
    std::cout << total << "\n";
}
```

```output
2
2800
```

`[limit]` takes a copy of the variable. `[&total]` takes a reference, so the lambda can change the original. In C, a
callback needs an extra `void*` for this. Here the compiler carries the data along, with its type.

You will also see `[=]`, "copy whatever I use", and `[&]`, "refer to whatever I use". `[&]` is handy for a lambda that
is used up in the same line, as with `std::sort`.

## When is the copy taken?

Predict both numbers.

```cpp run
#include <iostream>

int main() {
    int price = 10;
    auto by_copy = [price] { return price * 2; };
    auto by_reference = [&price] { return price * 2; };
    price = 50;
    std::cout << by_copy() << " " << by_reference() << "\n";
}
```

```output
20 100
```

You can keep a lambda in a variable with `auto` and call it later. The copy is taken when the lambda is **made**, not
when it is called. So `by_copy` still knows the 10. (Without parameters, you may leave out the parentheses.)

## What it really is

There is no magic behind it. For each lambda, the compiler writes a small class. The captures are its members, and the
body is `operator()`:

```cpp
class Lambda {
public:
    explicit Lambda(int limit) : limit_(limit) {}
    bool operator()(int rent) const { return rent <= limit_; }

private:
    int limit_;
};
```

This explains three things. The lambda takes as much space as its captures. Calling it costs no more than calling any
function, and often nothing, because the compiler can see the body and builds it in. And `operator()` is `const`, so a
lambda may not change what it captured by copy. If you want that, say `mutable`:

```cpp run
#include <iostream>

int main() {
    auto next_ticket = [number = 100]() mutable { return number++; };
    std::cout << next_ticket() << " " << next_ticket() << " "
              << next_ticket() << "\n";
}
```

```output
100 101 102
```

`[number = 100]` makes a new member with a value of its own. In the same way, `[tape = std::move(tape)]` moves something
into the lambda.

## A lambda that outlives its variables

A capture by reference is a reference, and you know what can happen to those. This function returns a lambda. Its return
type, `std::function<int(int)>`, stands for anything that you can call with an `int` and that gives you an `int`. The
next section says more about it.

```cpp crash
#include <functional>
#include <iostream>

std::function<int(int)> make_adder(int amount) {
    return [&amount](int x) { return x + amount; };
}

int main() {
    auto add_five = make_adder(5);
    std::cout << add_five(1) << "\n";
}
```

```
ERROR: AddressSanitizer: stack-use-after-return on address 0x…
```

`amount` ended when `make_adder` returned, and the lambda still refers to it. Write `[amount]` and the program is right.
The rule: if the lambda is kept, returned, or given to another thread, capture by copy.

There is a hidden version of the same mistake. Inside a member function, `[=]` does not copy the members you use. It
copies `this`, an address. If the object ends before the lambda, that address is stale. So write `[this]` openly, and
think about who lives longer. GCC warns about the `[=]`.

## std::function and its price

Each lambda has a type of its own that nobody can spell. That is a problem when you want to store several different ones
together. `std::function<int(int)>` can hold anything that can be called with an `int` and returns an `int`:

```cpp run
#include <functional>
#include <iostream>
#include <map>
#include <string>

int main() {
    int factor = 3;
    std::map<std::string, std::function<int(int)>> keys = {
        {"double", [](int x) { return x * 2; }},
        {"negate", [](int x) { return -x; }},
        {"scale", [factor](int x) { return x * factor; }},
    };
    std::cout << keys.at("double")(21) << " " << keys.at("negate")(7)
              << " " << keys.at("scale")(7) << "\n";
}
```

```output
42 -7 21
```

It costs something. The compiler no longer knows which function will run, so it cannot build it in, and large captures
go on the heap. For a menu or a button, nobody will ever notice. In a loop that runs a hundred million times, you will.
So: `auto` for a lambda in a variable, `std::function` when you have to store different ones under one type.

## Remember

- `[captures](parameters) { body }` is a function you can write in place.
- `[x]` copies when the lambda is made. `[&x]` refers to the original.
- Capture by copy if the lambda lives longer than the block.
- Behind it is a small class with `operator()`. Use `mutable` to change its own copies.
- `auto f = ...` is free. `std::function` can hold any of them, and costs a little.
