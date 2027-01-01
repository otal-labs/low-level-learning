# Classes

A struct with an hour and a minute can hold 14:30. It can also hold 14:75 and -3:00, because anybody can write anything
into its members. So every function that uses it has to check again, or hope. A **class** lets you make a rule once and
be sure of it everywhere: from outside, the data can only be changed through functions that you wrote.

## Functions that belong to the data

Start with something small: a counter for a car park with a fixed number of places.

```cpp run
#include <iostream>

class CarPark {
public:
    explicit CarPark(int places) : places_(places) {}

    bool enter() {
        if (cars_ == places_) {
            return false;
        }
        cars_++;
        return true;
    }

    int free_places() const {
        return places_ - cars_;
    }

private:
    int places_;
    int cars_ = 0;
};

int main() {
    CarPark north(2);
    std::cout << north.enter() << north.enter() << north.enter() << "\n";
    std::cout << north.free_places() << " free\n";
}
```

```output
110
0 free
```

There is a lot here, so take it piece by piece.

`CarPark` is a type, like a struct. `north` is one **object** of it. `enter` and `free_places` are **member functions**.
You call them on an object, `north.enter()`, and inside them `cars_` means the `cars_` of that object. In C you would
write `car_park_enter(&north)`. The compiler does the same thing: it passes the address of `north` along without showing
it. Inside, that address is called `this`, and `cars_` is short for `this->cars_`.

`public:` begins the part everyone may use. `private:` begins the part that only the member functions may use. The
underscore at the end of `cars_` has no meaning for the compiler. It is a habit that helps you see which names are
members.

## The door is locked

What if somebody wants to help the counter along?

```cpp fails
class CarPark {
public:
    explicit CarPark(int places) : places_(places) {}

    int free_places() const {
        return places_ - cars_;
    }

private:
    int places_;
    int cars_ = 0;
};

int main() {
    CarPark north(2);
    north.cars_ = -100;
    return north.free_places();
}
```

```
main.cpp:16:11: error: 'int CarPark::cars_' is private within this context
```

This is the point of the whole thing. `CarPark` has a rule: `cars_` is never below 0 and never above `places_`. Such a
rule is called an **invariant**. Because only the member functions can touch `cars_`, you can prove the rule by reading
about twenty lines. With a plain struct you would have to read the whole program, and read it again after each change.

If you find `cars_` with a wrong value one day, the bug is in this class. Nowhere else.

## Constructors

An object should be correct from its first moment. That is the work of the **constructor**. It has the name of the class
and no return type, and it runs when an object is made.

```cpp run
#include <iostream>

class Clock {
public:
    Clock() = default;

    Clock(int hour, int minute) : minutes_((hour * 60 + minute) % 1440) {}

    void advance(int minutes) {
        minutes_ = (minutes_ + minutes) % 1440;
    }

    int hour() const { return minutes_ / 60; }
    int minute() const { return minutes_ % 60; }

private:
    int minutes_ = 0;  // since midnight, always 0 to 1439
};

int main() {
    Clock midnight;
    Clock train(23, 50);
    train.advance(25);
    std::cout << midnight.hour() << ":" << midnight.minute() << "\n";
    std::cout << train.hour() << ":" << train.minute() << "\n";
}
```

```output
0:0
0:15
```

The part after the colon is the **initialiser list**. It gives each member its first value before the body in braces
runs. Prefer it to `minutes_ = ...` in the body: a `const` member or a reference cannot be set later at all.

The members are always set in the order in which they are *declared* in the class, whatever order the list has. If one
uses another, that matters, and `-Wall` warns when the two orders differ.

`Clock() = default;` says: there is also a way to make one without any arguments, and the first values given with the
members are right for it. As soon as you write any constructor yourself, the compiler stops giving you that one for
free.

`explicit` in the first program belongs in front of constructors that take one argument. Without it, the compiler may
use the constructor to turn an `int` into a `CarPark` silently, for example when you pass a 5 by mistake to a function
that wants a car park.

Notice something else. Inside, there is no hour and no minute. There is one number, because that makes `advance` one
line. The user of the class cannot tell and does not need to. You could change it tomorrow, and no other code would have
to change with it.

## const functions

`hour() const` promises not to change the object. That is more than a note to the reader. Take it away and see what
follows:

```cpp fails
#include <iostream>

class Clock {
public:
    explicit Clock(int minutes) : minutes_(minutes) {}
    int hour() { return minutes_ / 60; }

private:
    int minutes_;
};

void print(const Clock& clock) {
    std::cout << clock.hour() << "\n";
}

int main() {
    print(Clock(75));
}
```

```
main.cpp:13:28: error: passing 'const Clock' as 'this' argument discards qualifiers [-fpermissive]
```

`print` promised to leave the clock alone. `hour` does not promise it, so `print` may not call it. "Discards qualifiers"
is the compiler's way to say that the `const` would be lost. The cure is one word after the parentheses. Write `const`
on every member function that only looks, from the start. Otherwise your class cannot be used through a `const&`, and
that is how most of it will be used.

## What about bad arguments?

The constructor of `Clock` accepts `Clock(-5, 0)`, and in C++ the remainder of a negative number is negative. The rule
in the comment is broken. `CarPark(-1)` is worse: it never has exactly -1 cars, so it lets in every car that comes. What
should a constructor do with nonsense? It cannot return an error. You have three honest choices:

- Make it impossible to say something wrong, or bring it into range, as the `% 1440` does for large numbers.
- Say in a comment what the caller has to respect, and check it with `assert`.
- Refuse, by throwing an exception. A later lesson is about that.

Do not choose the fourth: an object that exists and is not usable, with an `is_valid()` that everybody has to remember.

## struct or class?

To the compiler they are nearly the same. In a `struct` everything is public unless you say otherwise, in a `class`
everything is private. People use the words to tell each other something. A `struct` is a bundle of values without a
rule between them: a point, a row of a table. As soon as there is a rule, make it a `class`, with private data.

You do not need a `get_` and a `set_` for every member. A class where everything can be read and written from outside is
a struct with more typing. Ask what somebody wants to *do*: `enter`, `advance`, `pay`.

## Remember

- `private` data can only be touched by the member functions, so a rule about it can be checked in one place.
- The constructor makes a correct object, with `: member_(value)`.
- Mark each function that only looks as `const`.
- `explicit` for constructors with one argument.
- `struct` for plain values, `class` as soon as there is a rule to keep.
