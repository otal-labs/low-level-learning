# Operators

You have a type for a length of time, in minutes. Adding two of them reads like this: `add(add(walk, train), wait)`. The
same with numbers would be `walk + train + wait`. C++ lets you define what `+`, `==`, `<` or `<<` mean for your own
type. Used well, code with your type reads like arithmetic. Used badly, nobody knows what a line does. This lesson shows
both.

## An operator is a function

```cpp run
#include <iostream>

class Minutes {
public:
    explicit Minutes(int count) : count_(count) {}
    int count() const { return count_; }

private:
    int count_;
};

Minutes operator+(Minutes a, Minutes b) {
    return Minutes(a.count() + b.count());
}

int main() {
    Minutes walk(12);
    Minutes train(45);
    Minutes total = walk + train + Minutes(5);
    std::cout << total.count() << "\n";
}
```

```output
62
```

The function has a strange name, `operator+`, and otherwise it is an ordinary function with two parameters. When the
compiler sees `walk + train`, and the types are yours, it looks for such a function and calls it. `walk + train +
Minutes(5)` becomes two calls. You cannot invent new signs, and you cannot change how strongly they bind: `*` is always
done before `+`.

`explicit` on the constructor shows its worth now. `walk + 5` does not compile, so nobody can add 5 of something and
hope that it was minutes.

## += first, then +

If a type has `+`, people expect `+=`. Write that one as a member, because it changes the object, and let `+` use it:

```cpp run
#include <iostream>

class Minutes {
public:
    explicit Minutes(int count) : count_(count) {}
    int count() const { return count_; }

    Minutes& operator+=(Minutes other) {
        count_ += other.count_;
        return *this;
    }

private:
    int count_;
};

Minutes operator+(Minutes a, Minutes b) {
    a += b;
    return a;
}

int main() {
    Minutes day(0);
    day += Minutes(30);
    day += Minutes(15);
    std::cout << day.count() << " " << (day + day).count() << "\n";
}
```

```output
45 90
```

`operator+` gets `a` as a copy, changes the copy and returns it. So the arithmetic stands in one place only. `+=`
returns `*this`, as the assignment in the last lesson did.

Notice that `count_ += other.count_` reaches into the private part of *another* object. That is allowed. Private means
private to the class, not to the single object.

## Comparing: one line for six signs

There are six comparisons: `==`, `!=`, `<`, `<=`, `>`, `>=`. Since C++20 you ask for all of them at once.

```cpp run
#include <algorithm>
#include <compare>
#include <iostream>
#include <string>
#include <vector>

struct Date {
    int year = 0;
    int month = 0;
    int day = 0;

    auto operator<=>(const Date&) const = default;
};

int main() {
    std::vector<Date> dates = {{2027, 3, 1}, {2026, 12, 31}, {2027, 1, 15}};
    std::sort(dates.begin(), dates.end());
    for (const Date& d : dates) {
        std::cout << d.year << "-" << d.month << "-" << d.day << "\n";
    }
    std::cout << (dates[0] == dates[1]) << (dates[0] != dates[1])
              << (dates[0] < dates[1]) << "\n";
}
```

```output
2026-12-31
2027-1-15
2027-3-1
011
```

`<=>` compares two things and says less, equal or greater, all in one answer. People call it the **spaceship**. `=
default` tells the compiler to compare the members in the order in which they are declared. That order matters: year,
then month, then day is right. With `day` first, the first of any month would come before the second of any other.

`std::sort` uses `<`, so it works with your type now without being told how.

When the members in order are not what you mean, write it yourself. Suppose a match result ranks by points, and equal
points by the *smaller* number of cards:

```cpp run
#include <compare>
#include <iostream>

struct Result {
    int points = 0;
    int cards = 0;

    std::strong_ordering operator<=>(const Result& other) const {
        if (points != other.points) {
            return points <=> other.points;
        }
        return other.cards <=> cards;
    }
    bool operator==(const Result&) const = default;
};

int main() {
    Result ours{7, 2};
    Result theirs{7, 5};
    std::cout << (ours > theirs) << (ours == theirs) << "\n";
}
```

```output
10
```

The two sides are swapped for the cards, so fewer is greater. For `int`, `<=>` is built in and gives a
`std::strong_ordering`. When you write `<=>` by hand, you have to ask for `==` separately, as here. With `= default` you
get both.

Make sure that the two agree. If `a == b` is true while `a < b` is true as well, sorting and searching give nonsense.

## Printing

`std::cout << total` should work too. What stands on the left is not your class, so this one cannot be a member. It is a
free function that takes the stream and returns it:

```cpp run
#include <iomanip>
#include <iostream>

class Minutes {
public:
    explicit Minutes(int count) : count_(count) {}
    int count() const { return count_; }

private:
    int count_;
};

std::ostream& operator<<(std::ostream& out, Minutes m) {
    return out << m.count() / 60 << ":" << std::setw(2)
               << std::setfill('0') << m.count() % 60;
}

int main() {
    std::cout << "film " << Minutes(125) << ", break " << Minutes(9)
              << "\n";
}
```

```output
film 2:05, break 0:09
```

`std::setw(2)` makes the next thing two characters wide, and `std::setfill('0')` fills the gap with a 0 instead of a
space.

`std::ostream` is the type of `std::cout`, and a `std::ofstream` counts as one too. So this one function prints to the
screen and into files. It is a reference, because a stream cannot be copied. Returning it is what makes the chain work:
`std::cout << "film " << Minutes(125)` hands the stream back, and the next `<<` goes on with it. Forget it, and you get
this:

```cpp fails
#include <iostream>

struct Minutes {
    int count = 0;
};

void operator<<(std::ostream& out, Minutes m) {
    out << m.count << " min";
}

int main() {
    std::cout << Minutes{9} << "\n";
}
```

```
main.cpp:12:29: error: invalid operands of types 'void' and 'const char [2]' to binary 'operator<<'
```

Read the types in the message: on the left stands `void`. The first `<<` gave nothing back, so there is nothing for the
second one to print to.

For reading there is `operator>>` with `std::istream&`, and there the second parameter is a reference that can be
changed.

## When not to

The signs carry a meaning everybody already knows. `a + b` does not change `a`. `a == b` has no side effect, and is the
same as `b == a`. Keep these promises.

- Do not define a sign because it is short. What is `customer + order`? Write `customer.place(order)`.
- If you have to look up what your own operator does, it should have a name.
- Leave `&&` and `||` alone. The built-in ones stop early when the answer is known, and yours could not.

Good candidates are things that behave like numbers or have an order: money, dates, lengths, vectors in geometry,
versions.

## Remember

- `a + b` calls `operator+(a, b)`. Define `+=` as a member and build `+` on it.
- `auto operator<=>(const T&) const = default;` gives all six comparisons, member by member in order.
- If you write `<=>` yourself, add `==`, and let the two agree.
- `std::ostream& operator<<(std::ostream& out, const T& x)` prints, and returns `out`.
- If the meaning is not obvious, use a function with a name.
