# References

A function has to change a variable of its caller, or look at something too large to copy. In C you pass an address, and
then every reader has to ask: can this be `NULL`? Is it one thing or the first of many? Does somebody have to free it? A
reference answers all three at once. It is one thing, it is there, and it belongs to somebody else.

## A second name

```cpp run
#include <iostream>

int main() {
    int stock = 10;
    int& shelf = stock;
    shelf = 7;
    stock += 1;
    std::cout << stock << " " << shelf << "\n";
    std::cout << (&stock == &shelf ? "same address" : "different") << "\n";
}
```

```output
8 8
same address
```

`int& shelf = stock;` makes no new `int`. It makes a new **name** for the one you have. Everything you do to `shelf`
happens to `stock`, even taking its address.

```memory
{"areas": [
  {"cells": [{"label": "stock, shelf", "value": "8"}], "note": "one box with two names"}
]}
```

Underneath, the compiler usually keeps an address, exactly as for a pointer. Often it needs nothing at all. What changed
is what you can get wrong:

| | Pointer | Reference |
| --- | --- | --- |
| Can be empty | yes, `nullptr` | no |
| Must be set at once | no | yes |
| Can point at something else later | yes | no |
| To use it | `*p`, `p->x` | like the thing itself |

## It never points at something else

The third row causes the most confusion. What does this print?

```cpp run
#include <iostream>

int main() {
    int left = 1;
    int right = 2;
    int& r = left;
    r = right;
    right = 50;
    std::cout << left << " " << r << "\n";
}
```

```output
2 2
```

`r = right;` does not turn `r` towards `right`. A reference is tied to its thing in the line where it is made, and after
that every `=` goes to the thing. So `left` got the value 2, and `right` can do what it likes afterwards.

If you need a name that moves from one thing to the next, as in a linked list, you need a pointer.

## As parameters

This is where you will use them every day. There are three ways to take a parameter, and each one tells the caller
something.

```cpp run
#include <iostream>
#include <string>

struct Bike {
    std::string model;
    int gear = 1;
};

void shift_up(Bike& bike) {
    if (bike.gear < 8) {
        bike.gear++;
    }
}

std::string describe(const Bike& bike) {
    return bike.model + " in gear " + std::to_string(bike.gear);
}

int after(int minutes, int pause) {
    minutes += pause;
    return minutes;
}

int main() {
    Bike red{"Corsa", 3};
    shift_up(red);
    std::cout << describe(red) << "\n";
    std::cout << after(50, 15) << "\n";
}
```

```output
Corsa in gear 4
65
```

- `const Bike&`: I only look, and I do not copy. Use this for strings, vectors and your own structs.
- `Bike&`: I will change yours.
- `int`: I take a copy. Use this for small things such as numbers. A copy of an `int` is as cheap as an address, and it
  cannot surprise anybody.

One thing is missing: at the call, `shift_up(red)` looks the same as `describe(red)`. In C, the `&` in `shift_up(&red)`
warned the reader. So give functions that change something a name that says so, and prefer to return a result where you
can.

Pointers keep one job. If the thing may be missing, take `const Bike*` and test it. A reader who sees a pointer in C++
should be able to conclude: it can be `nullptr`.

## What a reference refuses

```cpp fails
#include <string>

void trim(std::string& text) {
    while (!text.empty() && text.back() == ' ') {
        text.pop_back();
    }
}

int main() {
    trim("hello  ");
}
```

```
main.cpp:10:10: error: cannot bind non-const lvalue reference of type 'std::string&' {aka 'std::__cxx11::basic_string<char>&'} to an rvalue of type 'std::string' {aka 'std::__cxx11::basic_string<char>'}
```

A `std::string&` wants a string that lives somewhere, so that the change can be seen afterwards. The text in quotes is
not a `std::string`. The compiler could make one for the length of the call, a **temporary**, but the change would
vanish with it. That is never what you meant, so it is refused. An **lvalue** in this message is something that has a
place you can come back to, such as a variable or an element of a vector. The l comes from the left side of `=`. An
**rvalue** is a value that is only passing by, like `2 + 3` or a string that a function returns.

A `const std::string&` does accept a temporary, because nobody wants to change it. That is why `describe` can also be
called with `Bike{"Tour", 2}`, and why functions with `const std::string&` can be called with text in quotes.

## Two names, one thing

Look at a function that moves money. It seems right. Now the two parameters are the same account.

```cpp run
#include <iostream>

void merge(int& into, int& from) {
    into += from;
    from = 0;
}

int main() {
    int savings = 80;
    merge(savings, savings);
    std::cout << savings << "\n";
}
```

```output
0
```

Everything is gone. `into` and `from` are two names for one `int`: it became 160, and then 0. This is **aliasing**.
Whenever a function takes two references of the same type, ask what happens if both are the same thing. Here one line at
the start would help: `if (&into == &from) return;`.

## A reference to something that has ended

A reference cannot be null, but it can outlive its thing. You know the mistake from pointers:

```cpp crash
#include <iostream>
#include <string>
#include <vector>

const std::string& last_word(const std::vector<std::string>& words) {
    std::string answer = words.empty() ? "none" : words.back();
    return answer;
}

int main() {
    std::vector<std::string> words = {"red", "green"};
    std::cout << last_word(words) << "\n";
}
```

```
main.cpp:7:12: warning: reference to local variable 'answer' returned [-Wreturn-local-addr]
main.cpp:7:12: runtime error: reference binding to null pointer of type 'const struct string'
```

`answer` ends with the function, and the caller gets a name for something that is no longer there. The compiler has seen
it and warned. GCC even returns an empty address on purpose in this case, so that the mistake shows at once. Do not rely
on that: another compiler hands you the dead string. Return a `std::string` by value here. It costs less than you fear,
because the string is handed over, not copied.

So when may a function return a reference? When the thing lives longer than the call: an element of a vector that was
passed in, or a member of an object. `words.back()` itself does that, and so does `words[0]`. That is why `words[0] =
"blue";` changes the vector.

The other source of dead references is a vector that grows. `std::string& first = words[0];` goes bad with the next
`push_back`, for the reason you saw when you built a growing array.

## Remember

- `T& r = x;` makes a second name for `x`, for good. A later `r = y;` changes `x`.
- Parameters: `const T&` to look, `T&` to change, plain `T` for small values. `T*` if it may be missing.
- A plain `T&` does not accept a temporary, a `const T&` does.
- With two references of one type, think about both being the same thing.
- Never return a reference to a local variable.
