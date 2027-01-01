# Structs

A cinema has rooms. For each one it knows a name, the number of seats, and whether it is being cleaned. With what you
know so far you would keep three vectors and hope that index 4 means the same room in all of them. Sort one of them, and
everything is mixed up. What belongs together should be stored together. A **struct** is a type that you make yourself,
out of other types.

```cpp run
#include <iostream>
#include <string>

struct Room {
    std::string name;
    int seats = 0;
    bool cleaning = false;
};

int main() {
    Room blue{"Blue", 120};
    blue.cleaning = true;
    std::cout << blue.name << ", " << blue.seats << " seats, cleaning: "
              << blue.cleaning << "\n";
}
```

```output
Blue, 120 seats, cleaning: 1
```

The part above `main` makes no variable. It is a plan: it tells the compiler what a `Room` consists of. The parts are
its **members**. Note the semicolon after the closing brace.

`Room blue{...}` makes one and fills the members in the order of the plan. `cleaning` was not mentioned, so it gets the
value from the plan, `false`. Give every number and every `bool` in a struct such a first value, and no member ever
holds rubbish. A `std::string` starts empty by itself.

A dot reaches into the struct. `blue.seats` behaves like any `int`.

## Naming what you fill in

`{"Blue", 120}` depends on the order. Six months later, what was the number again? You can write the names, with a dot
in front:

```cpp
Room blue{.name = "Blue", .seats = 120};
```

They have to stand in the order of the plan, but you may leave some out. This came with C++20.

## A struct is one value

A struct can go into a function and come back, like a number. Predict the last line:

```cpp run
#include <iostream>
#include <string>

struct Room {
    std::string name;
    int seats = 0;
};

Room without_front_row(Room room) {
    room.seats -= 12;
    return room;
}

void add_seats(Room& room, int count) {
    room.seats += count;
}

int main() {
    Room blue{.name = "Blue", .seats = 120};
    const Room small = without_front_row(blue);
    add_seats(blue, 5);
    std::cout << blue.seats << " " << small.seats << "\n";
}
```

```output
125 108
```

`without_front_row` got a copy, with everything in it, the text too. It changed the copy and returned it, and `blue`
never noticed. `add_seats` has the `&` you know from vectors, so `room` is another name for `blue` itself, and the
change stays.

Reading a `Room` without changing it calls for `const Room&`, as with vectors: no copy, and a promise to leave it alone.

This also solves a small problem. A function has only one return value, but that value may be a struct with as many
parts as you need.

## Are two of them equal?

```cpp fails
#include <iostream>

struct Seat {
    int row = 0;
    int number = 0;
};

int main() {
    Seat mine{4, 12};
    Seat yours{4, 12};
    if (mine == yours) {
        std::cout << "We have a problem\n";
    }
}
```

```
main.cpp:11:14: error: no match for 'operator==' (operand types are 'Seat' and 'Seat')
```

"No match for operator==" means that nobody has said what `==` should do with two seats. C++ does not guess. In this
case the obvious meaning is right, compare all the members, and you can ask for it with one line in the plan:

```cpp run
#include <iostream>

struct Seat {
    int row = 0;
    int number = 0;

    bool operator==(const Seat&) const = default;
};

int main() {
    const Seat mine{4, 12};
    const Seat yours{4, 12};
    std::cout << (mine == yours) << "\n";
}
```

```output
1
```

The line looks strange, and for now you may use it as a fixed phrase. It says: two seats can be compared with `==`, in
the way you would expect. How you define your own signs comes in a later stage.

## One of a few choices

`cleaning` had two answers, so a `bool` was enough. Now a room can also be closed for repairs. You could use 0, 1 and 2
and try to remember what they mean. Or give them names:

```cpp run
#include <iostream>
#include <string>

enum class State { open, cleaning, closed };

std::string to_text(State state) {
    switch (state) {
    case State::open:
        return "open";
    case State::cleaning:
        return "being cleaned";
    case State::closed:
        return "closed";
    }
    return "";
}

int main() {
    State now = State::cleaning;
    std::cout << to_text(now) << "\n";
}
```

```output
being cleaned
```

An **enum class** is a type with a fixed list of values. You write them with the name of the type in front. They are not
numbers: `std::cout << now` does not compile, and neither does `now = 2`. That is the point. Nobody can put in a value
that has no meaning.

Notice that the `switch` has no `default`. If you add a fourth state later, the compiler warns
`enumeration value 'lost' not handled in switch` and shows you each place you forgot. With a `default` it would keep
quiet. Each case returns, so none needs a `break`. The last `return` is never reached, and it is there because the
compiler wants an answer on every way through.

## Many of them

Now the point of it all: a vector in which every box is a whole room.

```cpp run
#include <iostream>
#include <string>
#include <vector>

struct Room {
    std::string name;
    int seats = 0;
};

int main() {
    std::vector<Room> rooms;
    Room next;
    while (std::cin >> next.name >> next.seats) {
        rooms.push_back(next);
    }

    int total = 0;
    for (const Room& room : rooms) {
        std::cout << room.name << " has " << room.seats << "\n";
        total += room.seats;
    }
    std::cout << rooms.size() << " rooms, " << total << " seats\n";
}
```

```input
Blue 120
Gold 80
Attic 24
```

```output
Blue has 120
Gold has 80
Attic has 24
3 rooms, 224 seats
```

`push_back` puts a copy of `next` into the vector, so `next` can be used again for the following line. The loop says
`const Room&` because a copy of every room, only to look at it, would be a waste. For an int it does not matter, for
bigger things it does.

With an index, `rooms[1].seats` reads from the left: the vector, the box number 1, its seats.

## Remember

- `struct Room { ... };` is a plan. `Room blue{...};` makes one. A dot reaches a member.
- Give the members first values in the plan.
- Structs are copied as a whole. `Room&` changes the original, `const Room&` only looks.
- `bool operator==(const Room&) const = default;` lets you compare them.
- `enum class` for a fixed set of choices. A `switch` over it needs no `default`.
