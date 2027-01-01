# Exceptions

Deep inside a program, a function finds that a line of a file makes no sense. It cannot solve that. Neither can the
function that called it, nor the one above. Three levels up, somebody could show a message. In C, every function between
them has to pass an error code on, and one that forgets breaks the chain. An **exception** goes the whole way by itself.

## Throw and catch

```cpp run
#include <iostream>
#include <stdexcept>
#include <string>

int read_percent(const std::string& text) {
    int value = std::stoi(text);
    if (value < 0 || value > 100) {
        throw std::out_of_range(text + " is not a percentage");
    }
    return value;
}

int average(const std::string& a, const std::string& b) {
    return (read_percent(a) + read_percent(b)) / 2;
}

int main() {
    try {
        std::cout << average("40", "60") << "\n";
        std::cout << average("40", "140") << "\n";
        std::cout << average("1", "2") << "\n";
    } catch (const std::out_of_range& e) {
        std::cout << "problem: " << e.what() << "\n";
    }
    std::cout << "still running\n";
}
```

```output
50
problem: 140 is not a percentage
still running
```

`throw` makes an object and leaves the function at once, without a return value. `average` is left as well, in the
middle of its line. It knows nothing about the problem and has no code for it. The search stops at the first `catch`
around the calls whose type fits. After the `catch` block, the program goes on **below** it. It does not go back into
the `try`, and the third line is never printed.

`what()` gives the text. Catch by `const&`. Catching by value makes a copy, and cuts off what a more special type had to
add.

`std::stoi` turns text into a number and throws too: `std::invalid_argument` for `"abc"`, and `std::out_of_range` for a
number that is too large. It accepts `"12abc"`, though, and gives 12.

## If nobody catches it

```cpp crash
#include <stdexcept>

int main() {
    throw std::runtime_error("the printer is on fire");
}
```

```
terminate called after throwing an instance of 'std::runtime_error'
what():  the printer is on fire
```

The program is ended with `std::terminate`. That is no accident to be ashamed of. A program that stops with a clear
message is better than one that goes on with nonsense. But it means that `main` of a real program often has a last
`catch` which prints the message and returns 1.

## Which types

The library's exceptions form a family. `std::exception` is at the top, and `std::runtime_error` and `std::logic_error`
are below it, with `std::invalid_argument` and `std::out_of_range` below the second. A `catch` for one type also takes
everything below it, and the first `catch` that fits wins. So put the special ones first:

```cpp
try {
    load(file);
} catch (const std::invalid_argument& e) {
    // the input is wrong: tell the user which line
} catch (const std::exception& e) {
    // anything else that has a what()
}
```

You can make a type of your own. Usually you need nothing but a name: `struct ParseError : std::runtime_error { using
std::runtime_error::runtime_error; };`. The colon says that a `ParseError` is a special `std::runtime_error`. More about
this in the lesson on polymorphism.

## What happens on the way

Between `throw` and `catch`, functions are left in the middle. What about their files, their memory, their locks? You
know the answer already. All local objects end, and their destructors run:

```cpp run
#include <iostream>
#include <stdexcept>
#include <string>

struct Door {
    std::string name;
    explicit Door(std::string n) : name(std::move(n)) {
        std::cout << "open " << name << "\n";
    }
    ~Door() { std::cout << "close " << name << "\n"; }
};

void deliver(bool parcel_fits) {
    Door van("van");
    Door house("house");
    if (!parcel_fits) {
        throw std::runtime_error("too large");
    }
    std::cout << "delivered\n";
}

int main() {
    try {
        deliver(false);
    } catch (const std::exception& e) {
        std::cout << "sorry, " << e.what() << "\n";
    }
}
```

```output
open van
open house
close house
close van
sorry, too large
```

Both doors are closed before the `catch` begins. This is called **stack unwinding**. It is the reason why RAII and
exceptions belong together, and why `new` and `delete` by hand do not go with exceptions: an exception between the two
jumps over the `delete`.

There has to be a `catch` somewhere, though. If there is none, GCC ends the program on the spot, and no destructor runs.

## Half done is worse than not done

Memory is not everything. Look for the mistake:

```cpp run
#include <iostream>
#include <map>
#include <stdexcept>
#include <string>

void move_money(std::map<std::string, int>& accounts,
        const std::string& from, const std::string& to, int amount) {
    accounts.at(from) -= amount;
    accounts.at(to) += amount;
}

int main() {
    std::map<std::string, int> accounts = {{"alice", 100}, {"bob", 20}};
    try {
        move_money(accounts, "alice", "carol", 70);
    } catch (const std::out_of_range&) {
        std::cout << "no such account\n";
    }
    std::cout << "alice has " << accounts["alice"] << "\n";
}
```

```output
no such account
alice has 30
```

`at` throws for a key that is not there. By then, Alice had already paid. The 70 are gone. No leak, no crash, and still
wrong.

So for every function that can throw, ask in what state it leaves things. There are three answers, called
**guarantees**:

| Guarantee | Meaning |
| --- | --- |
| basic | nothing leaks and all objects are usable, but something may have changed |
| strong | either it worked, or everything is as before |
| no-throw | it never throws |

Everything should give at least the first. RAII gives you that nearly for free. For the strong one, there is a simple
recipe: **do everything that can fail first, on the side. Then change the state with steps that cannot fail.** Here you
would find both accounts before touching either. For larger changes, work on a copy and swap it with the original at the
end.

## noexcept

`noexcept` after a function's parameters promises that it throws nothing. If it does anyway, the program is ended at
once. You have used it for moves, where the vector relies on it. Destructors are `noexcept` without saying so. Never let
an exception out of one: it might be running because of another exception, and there is no way to have two at once.

Do not put it on everything. It is a promise to the callers, and hard to take back.

## Exception or return value?

Exceptions are cheap as long as none is thrown, and slow when one is. That fits what they are meant for: things that do
not normally happen.

- The caller will nearly always have to deal with it, and right there: return it. A search without a result, input that
  a person typed. `std::optional` or a small struct with the result and the error.
- It cannot go on, and somebody further up has to decide: throw. A file that has to be there, a damaged record, a
  constructor that cannot make a correct object.
- It is a bug in the program itself, an index that cannot be: `assert`. There is nobody to catch it. The code has to be
  corrected.

Some projects, many games and most code in cars and kernels, do not use exceptions at all. Then follow the rules of the
project.

And never write a `catch` that does nothing. It turns an error that has a name and a place into a mystery.

## Remember

- `throw std::runtime_error("...")` leaves all functions up to a `catch` that fits.
- Catch by `const&`, the special types first.
- On the way, all local objects end. That is why RAII is enough for cleaning up.
- Strong guarantee: do what can fail first, then change things.
- Throw for what the caller cannot be expected to handle. Return what is an ordinary answer.
