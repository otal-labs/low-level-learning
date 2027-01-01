# Polymorphism

A program sends a message when something is ready. Some people want an email, some a text message, and next year there
will be something that nobody has thought of yet. The part that says "it is ready" should not know any of them. It
should say *send this* to something, and each kind should do it in its own way. That is **polymorphism**: one call, many
forms.

## Virtual functions

```cpp run
#include <iostream>
#include <memory>
#include <string>
#include <vector>

class Channel {
public:
    virtual ~Channel() = default;
    virtual void send(const std::string& text) = 0;
};

class Email : public Channel {
public:
    explicit Email(std::string address) : address_(std::move(address)) {}
    void send(const std::string& text) override {
        std::cout << "to " << address_ << ": " << text << "\n";
    }

private:
    std::string address_;
};

class Loudspeaker : public Channel {
public:
    void send(const std::string& text) override {
        std::cout << text << "! " << text << "!\n";
    }
};

void tell_all(const std::vector<std::unique_ptr<Channel>>& channels,
        const std::string& text) {
    for (const auto& channel : channels) {
        channel->send(text);
    }
}

int main() {
    std::vector<std::unique_ptr<Channel>> channels;
    channels.push_back(std::make_unique<Email>("dana@example.com"));
    channels.push_back(std::make_unique<Loudspeaker>());
    tell_all(channels, "dinner");
}
```

```output
to dana@example.com: dinner
dinner! dinner!
```

`Channel` is a **base class** and works as an **interface**. It says what every channel can do and not how. `= 0` means
that there is no body here. A class with such a function is **abstract**, and you cannot make an object of it.

`class Email : public Channel` says that every `Email` is a `Channel`. It is a **derived class**. A pointer or a
reference to a `Channel` may point at an `Email`, and a `unique_ptr<Email>` turns into a `unique_ptr<Channel>` by
itself. `override` says that this function takes the place of one in the base.

`virtual` is the word that makes it work. For an ordinary function, the compiler looks at the type in front of the
arrow, and here that is `Channel`. For a virtual one, the program looks at the object itself while it runs, and calls
the function that belongs to it. So `tell_all` works with channels that will be written next year. It does not even have
to be compiled again.

## How the object knows

```cpp run
#include <iostream>

struct Plain {
    int number = 0;
    int doubled() const { return number * 2; }
};

struct WithVirtual {
    int number = 0;
    virtual int doubled() const { return number * 2; }
    virtual ~WithVirtual() = default;
};

int main() {
    std::cout << sizeof(Plain) << " " << sizeof(WithVirtual) << "\n";
}
```

```output
4 16
```

An object with virtual functions carries a hidden pointer. (With the padding, that makes 16.) It leads to a table that
exists once for each class, with the addresses of its functions:

```memory
{"areas": [
  {"name": "an `Email` object", "cells": [{"label": "table", "to": "table of Email"}, {"label": "address_", "value": "\"ada\""}]},
  {"name": "table of `Email`", "cells": [{"label": "destructor", "to": "~Email"}, {"label": "send", "to": "Email::send"}]},
  {"name": "code", "cells": [{"value": "~Email", "address": "0x1180"}, {"value": "Email::send", "address": "0x1240"}]}
]}
```

It is a table of function pointers, which the compiler builds and keeps right. A call costs two extra steps, and the
compiler usually cannot build the function in. You will not notice that for a message. In the inner loop of a game with
a million objects, you may.

## Say override

Leave out `override` and get one detail wrong, and you have a bug that nobody reports. (The examples from here on use
`struct`, where everything is public, also the base. So `: Shape` means `: public Shape`.)

```cpp run
#include <iostream>

struct Shape {
    virtual ~Shape() = default;
    virtual double area() const { return 0; }
};

struct Square : Shape {
    double side = 3;
    double aera() const { return side * side; }
};

int main() {
    Square square;
    const Shape& shape = square;
    std::cout << shape.area() << "\n";
}
```

```output
0
```

The square has a typing error in the name of its function. For the compiler, `aera` is simply a new function. Nothing
was replaced, and the base answers with 0. A missing `const` or another type of parameter has the same effect: it makes
a different function. With `override`, the compiler checks your intention:

```cpp fails
struct Shape {
    virtual ~Shape() = default;
    virtual double area() const { return 0; }
};

struct Square : Shape {
    double side = 3;
    double aera() const override { return side * side; }
};

int main() {}
```

```
main.cpp:8:12: error: 'double Square::aera() const' marked 'override', but does not override
```

So write `override` every time. It also shows a second lesson: a base function with a made-up default like `return 0`
hides mistakes. Use `= 0`, and every derived class has to give an answer.

## The destructor of the base

Why does `Channel` have `virtual ~Channel() = default;`? Look at what happens without it:

```cpp crash mac=run
#include <iostream>
#include <string>

struct Channel {
    virtual void send() = 0;
};

struct Email : Channel {
    std::string address = "a.very.long.address.of.somebody@example.com";
    void send() override { std::cout << address << "\n"; }
};

int main() {
    Channel* channel = new Email;
    channel->send();
    delete channel;
}
```

```
ERROR: AddressSanitizer: new-delete-type-mismatch on 0x… in thread T0:
object passed to delete has wrong type:
```

<!-- mac: the program runs to its end without a report. But Apple's compiler warns about the `delete` when it compiles. -->

`delete` sees a pointer to a `Channel` and, since its destructor is not virtual, ends only a `Channel`. The `Email`
part, with its string, is never ended. That is undefined behaviour. A `unique_ptr<Channel>` does the same `delete`
inside. The rule: a class with virtual functions gets a virtual destructor.

## Slicing

Objects of different classes have different sizes. What if you put an `Email` where only a base fits?

```cpp run
#include <iostream>
#include <string>
#include <vector>

struct Animal {
    virtual ~Animal() = default;
    virtual std::string sound() const { return "..."; }
};

struct Owl : Animal {
    std::string sound() const override { return "hoo"; }
};

int main() {
    Owl owl;
    const Animal& same = owl;
    Animal copy = owl;
    std::cout << same.sound() << " " << copy.sound() << "\n";
}
```

```output
hoo ...
```

`copy` is an `Animal` and nothing else. The compiler copied the part of the owl that is an animal and cut off the rest.
That is called **slicing**, and it happens silently: in a parameter by value, and in a `std::vector<Animal>`.
Polymorphism needs references or pointers. That is why the vector of channels has `unique_ptr`s in it. An abstract base
protects you here too, because no object of it can exist.

## Or a variant

You already know another way to have several kinds in one place: `std::variant` with `std::visit`. When is which better?
Look at what is likely to be added.

| | virtual functions | `std::variant` |
| --- | --- | --- |
| A new **kind** | one new class, nothing else changes | all visitors have to change, and the compiler lists them |
| A new **operation** | all classes have to change | one new visitor, nothing else changes |
| Who can add kinds | anybody, also in another library | only you, in the list |
| In memory | each object on its own, on the heap | side by side in a vector, no pointer |
| Copying | needs extra work | just works |

So: an open set of kinds with a few fixed operations calls for virtual functions. Plugins, channels, devices are like
that. A closed set of kinds with more and more operations calls for a variant. The parts of a document, the messages of
a protocol, and the tokens of a calculator are of this sort.

If only one thing varies, a `std::function` as a member may be all you need. The next lesson takes this further.

## Inherit an interface, not a convenience

You can also put common code and data into a base class. Be careful with that. A derived class then depends on the
inside of the base, and a change there reaches all of them. Inherit when you can say "*is a*" and mean it in every place
where the base is used. If you only want to use some code, make the thing a member.

## Remember

- `virtual ... = 0` in a base class says what all kinds can do. The object decides at run time whose function runs.
- Always write `override`.
- A class with virtual functions needs a virtual destructor.
- Use references or `unique_ptr`. A copy into the base type cuts off the rest.
- Many kinds, few operations: virtual functions. Fixed kinds, many operations: `std::variant`.
