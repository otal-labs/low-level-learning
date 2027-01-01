# Optional and variant

A function looks up a phone extension and there is none. What does it return? In C, people take -1, or 0, or an extra
parameter. Whoever calls it has to know the secret number, and the compiler stays silent when they forget. The same
happens with a value that can be one of three different things. C++ has a type for each case, and with them the question
cannot be overlooked.

## Maybe there is one

```cpp run
#include <iostream>
#include <map>
#include <optional>
#include <string>

std::optional<int> extension_of(const std::string& name) {
    static const std::map<std::string, int> numbers
        = {{"dana", 214}, {"bob", 0}};
    if (auto it = numbers.find(name); it != numbers.end()) {
        return it->second;
    }
    return std::nullopt;
}

int main() {
    for (const std::string name : {"dana", "bob", "erin"}) {
        if (std::optional<int> number = extension_of(name)) {
            std::cout << name << " has " << *number << "\n";
        } else {
            std::cout << name << " has none\n";
        }
    }
}
```

```output
dana has 214
bob has 0
erin has none
```

`std::optional<int>` holds an `int`, or nothing. `std::nullopt` is the nothing. In an `if`, an optional is true when
there is something in it, and `*` gets it out. Look at Bob: his number is 0, and that is a real number. With "0 means
none", he would have no phone.

(`static` in front of the map keeps it from one call to the next. It is made in the first call and ends with the
program, although its name is only known in the function.)

The type is part of the declaration, so everyone who reads `std::optional<int> extension_of(...)` knows that there may
be no answer. And they cannot ignore it by accident:

```cpp fails
#include <optional>

std::optional<int> extension_of(int room) {
    return room == 7 ? std::optional<int>(214) : std::nullopt;
}

int main() {
    int number = extension_of(7);
    return number == 214 ? 0 : 1;
}
```

```
main.cpp:8:30: error: cannot convert 'std::optional<int>' to 'int' in initialization
```

To turn it into an `int`, you have to decide what happens when it is empty:

- `value_or(100)` gives the content, or 100 if there is none.
- `*number` gives the content and trusts you. If it is empty, that is undefined behaviour. In this app the program is
  stopped.
- `value()` gives the content, or throws an exception if there is none.

An optional is not a pointer, although it is used like one. The value is inside of it, not on the heap. It costs a
little more space than the value alone, for the note whether something is there.

Use it for results that may be missing, and for members that may not be set. Do not use it to hide an error. If the
caller needs to know *why* there is nothing, an empty optional does not tell.

## One of several

Now a value that can be different *things*. A shop accepts cash, or a card, or a voucher. With one struct for all of
them, most members would be unused at any time, and nothing would stop you from reading the wrong ones. A `std::variant`
holds exactly one of the types you list.

```cpp run
#include <iostream>
#include <string>
#include <variant>

struct Cash {
    int given = 0;
};
struct Card {
    std::string last_digits;
};
struct Voucher {
    int code = 0;
};

using Payment = std::variant<Cash, Card, Voucher>;

int main() {
    Payment payment = Card{"4711"};
    if (const Card* card = std::get_if<Card>(&payment)) {
        std::cout << "card ending in " << card->last_digits << "\n";
    }
    payment = Cash{2000};
    std::cout << std::holds_alternative<Card>(payment) << " "
              << payment.index() << "\n";
    std::cout << std::get<Cash>(payment).given << "\n";
}
```

```output
card ending in 4711
0 0
2000
```

A variant always knows which type is in it. It is as large as the largest of them, plus a small note.
`std::get_if<Card>(&payment)` gives a pointer to the card, or `nullptr` if something else is in there.
`std::get<Cash>(payment)` gives the content directly, and throws when you are wrong. `index()` is the position in the
list, and it is there mostly for debugging.

If you know `union` from C: this is one that keeps track.

## Visiting

A chain of `get_if`s works, but it has a weakness. If somebody adds a fourth kind of payment, nothing reminds you of the
chain. `std::visit` does. You give it one function for each type, and it calls the one that fits.

```cpp run
#include <iostream>
#include <string>
#include <variant>
#include <vector>

struct Cash {
    int given = 0;
};
struct Card {
    std::string last_digits;
};
struct Voucher {
    int code = 0;
};

using Payment = std::variant<Cash, Card, Voucher>;

struct Describe {
    std::string operator()(const Cash& c) const {
        return "cash, " + std::to_string(c.given) + " cents";
    }
    std::string operator()(const Card& c) const {
        return "card *" + c.last_digits;
    }
    std::string operator()(const Voucher& v) const {
        return "voucher " + std::to_string(v.code);
    }
};

int main() {
    std::vector<Payment> today = {Cash{500}, Voucher{77}, Card{"4711"}};
    for (const Payment& payment : today) {
        std::cout << std::visit(Describe{}, payment) << "\n";
    }
}
```

```output
cash, 500 cents
voucher 77
card *4711
```

`Describe` is a struct with three functions that are all called `operator()`, so an object of it can be called with any
of the three types. What if you forget one? Then it does not compile. This program lacks the voucher:

```cpp fails
#include <iostream>
#include <string>
#include <variant>

struct Cash {};
struct Voucher {};

struct Describe {
    std::string operator()(const Cash&) const { return "cash"; }
};

int main() {
    std::variant<Cash, Voucher> payment = Cash{};
    std::cout << std::visit(Describe{}, payment) << "\n";
}
```

```
/usr/include/c++/13/type_traits:3073:11: error: no type named 'type' in 'struct std::invoke_result<Describe, Voucher&>'
```

It does not say it in plain words, but the type is in there: `Describe` cannot be called with a `Voucher&`. When
`std::visit` complains, look for the names of your own types in the message.

You will often see the same written with lambdas. It needs two helper lines, which many projects have somewhere:

```cpp run
#include <iostream>
#include <string>
#include <variant>

template <typename... Fs>
struct Overloaded : Fs... {
    using Fs::operator()...;
};

int main() {
    std::variant<int, std::string> answer = "forty";
    std::visit(Overloaded{
                   [](int n) { std::cout << "a number: " << n << "\n"; },
                   [](const std::string& s) {
                       std::cout << "a word: " << s << "\n";
                   },
               },
               answer);
}
```

```output
a word: forty
```

`Overloaded` joins several lambdas into one object that has all of their `operator()`s. The three dots mean "any number
of types". You may take these lines as a fixed phrase. The gain is that the code stands where it is used, and can
capture local variables.

## Which one?

- Something may be missing: `std::optional<T>`.
- One of a few named choices without further data: `enum class`.
- One of a few choices, each with its own data: `std::variant`.
- An open list, to which others will add kinds that you do not know yet: virtual functions, which come in the next
  stage.

These types push the question "what is it?" to the edge of your program. Read the input, turn it into the right type
once, and everything behind it works with something that cannot be wrong. The exercise does this.

## Remember

- `std::optional<T>` is a `T` or nothing. Test it, then `*o`. Or use `value_or`.
- An empty optional says that there is nothing, but not why.
- `std::variant<A, B>` holds exactly one of them and knows which.
- `std::visit` needs a function for each type, and the compiler checks that.
- `get_if` when only one kind interests you.
