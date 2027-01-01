# Composition

An alarm clock rings. Then somebody needs one that blinks, and you write `class BlinkingAlarm : public Alarm`. Then one
that repeats, so there is a `RepeatingAlarm`. Now a customer wants one that blinks *and* repeats. From which of the two
does it inherit? With three signals and two ways of repeating you need six classes, and with the next signal eight. This
lesson goes another way: one alarm, made of **parts** that can be exchanged.

## The part that varies

Look at the models. What is the same? They all wait for a time and then do something. What varies? The something. So
make that a member which is handed in from outside:

```cpp run
#include <functional>
#include <iostream>
#include <utility>

class Alarm {
public:
    using Signal = std::function<void(int minute)>;

    Alarm(int at, int repeat_after, Signal signal)
        : at_(at), repeat_after_(repeat_after),
          signal_(std::move(signal)) {}

    void minute(int now) {
        if (now == at_) {
            signal_(now);
            if (repeat_after_ > 0) {
                at_ += repeat_after_;
            }
        }
    }

private:
    int at_;
    int repeat_after_;  // 0 for never
    Signal signal_;
};

int main() {
    auto beep = [](int minute) { std::cout << minute << ": ping\n"; };
    auto flash = [count = 0](int minute) mutable {
        std::cout << minute << ": flash number " << ++count << "\n";
    };

    Alarm eggs(3, 0, beep);
    Alarm wake_up(2, 2, flash);
    for (int now = 0; now < 6; now++) {
        eggs.minute(now);
        wake_up.minute(now);
    }
}
```

```output
2: flash number 1
3: ping
4: flash number 2
```

`Alarm` *has* a signal. It does not know what kind, and does not ask. Blinking and repeating go together without a class
for both. A signal that sends a message is one new lambda, and `Alarm` stays as it is. This is **composition**. "Has a"
instead of "is a".

The signal here is a `std::function`, because it consists of one action. If a part has several functions that belong
together, make it an abstract class like `Channel` in the last lesson, and hold it in a `std::unique_ptr`. The idea is
the same.

## Hand it in

There is a second reason for handing parts in. Here is a function that nobody can test:

```cpp
std::string greeting() {
    const std::time_t now = std::time(nullptr);
    return std::localtime(&now)->tm_hour < 12 ? "Good morning" : "Good day";
}
```

To see whether it is right at 11:59, you have to get up in the morning. The function has a dependency that its
declaration does not show: the clock in the wall. The same goes for a class that opens a certain file in its
constructor, or prints in the middle of a calculation, or reads a global variable.

The cure is to turn the hidden thing into a parameter:

```cpp run
#include <iostream>
#include <string>

std::string greeting(int hour) {
    return hour < 12 ? "Good morning" : "Good day";
}

int main() {
    std::cout << greeting(0) << ", " << greeting(11) << ", "
              << greeting(12) << "\n";
}
```

```output
Good morning, Good morning, Good day
```

Often it is that simple: hand in the *value* and not the thing that delivers it. The one place that asks the real clock
is then in `main`, a single line with nothing in it that can go wrong.

When a class needs a fresh value again and again, hand in something that delivers it. In the real program that is the
real clock. In a test, it is one that you control:

```cpp run
#include <functional>
#include <iostream>
#include <utility>

// Locks a screen after so many seconds without a touch.
class ScreenLock {
public:
    ScreenLock(int seconds, std::function<int()> now)
        : seconds_(seconds), now_(std::move(now)), last_touch_(now_()) {}

    void touch() { last_touch_ = now_(); }
    bool locked() const { return now_() - last_touch_ >= seconds_; }

private:
    int seconds_;
    std::function<int()> now_;
    int last_touch_;
};

int main() {
    int time = 1000;
    ScreenLock lock(30, [&time] { return time; });
    time += 29;
    std::cout << lock.locked();
    lock.touch();
    time += 29;
    std::cout << lock.locked();
    time += 1;
    std::cout << lock.locked() << "\n";
}
```

```output
001
```

A minute has passed in this test, and it took no time at all. It gives the same answer every day. People call this
**dependency injection**, a big name for a parameter.

(The order of the members matters here. `last_touch_` is made by calling `now_`, so `now_` has to be declared before
it.)

## Parts around parts

A part may contain another one of the same kind. Say you want a signal that stays silent at night, whatever it does
otherwise:

```cpp run
#include <functional>
#include <iostream>
#include <utility>

using Signal = std::function<void(int minute)>;

Signal quiet_between(int from, int to, Signal inner) {
    return [from, to, inner = std::move(inner)](int minute) {
        if (minute < from || minute >= to) {
            inner(minute);
        }
    };
}

Signal twice(Signal inner) {
    return [inner = std::move(inner)](int minute) {
        inner(minute);
        inner(minute);
    };
}

int main() {
    Signal beep = [](int minute) { std::cout << minute << ": ping\n"; };
    Signal polite = quiet_between(10, 20, twice(beep));
    for (int minute = 5; minute <= 25; minute += 10) {
        polite(minute);
    }
}
```

```output
5: ping
5: ping
25: ping
25: ping
```

`polite` looks like any other signal. Whoever uses it does not notice the layers. The functions capture by copy or by
move, so every layer owns the one inside of it, and none can outlive its inner part. Small parts with the *same*
interface can be plugged into each other in ways nobody planned.

## Who owns the parts?

With `std::function` by value, the question does not come up: the alarm owns its signal. With classes as parts, choose:

- The part belongs to this object alone: a plain member, or a `std::unique_ptr` if it is an abstract class.
- The part is shared by many and lives longer than all of them, like a log or a database: a reference in the
  constructor. Make it in `main`, before everything that uses it. Objects end in the opposite order, so it ends last.

What happens when a part is missing? A `std::function` can be empty, and calling an empty one throws
`std::bad_function_call`:

```cpp crash
#include <functional>

int main() {
    std::function<void(int)> signal;
    signal(5);
}
```

```
terminate called after throwing an instance of 'std::bad_function_call'
what():  bad_function_call
```

Decide once what a missing part means. Either it is not allowed, and the constructor checks it, or the default is a part
that does nothing: `Signal signal = [](int) {}`. That is better than an `if` at every place where the part is used.

## Is inheritance wrong, then?

No. Inheriting an *interface*, as `Email` does from `Channel`, is how you make several kinds of a part. What often goes
wrong is inheriting to *reuse code*. A `Stack` that inherits from `std::vector` gets `push` nearly for free, and also
`insert` in the middle, which a stack must not have. With a vector as a private member, a `Stack` offers exactly what a
stack can do.

And do not make everything exchangeable in advance. Each such part makes the code a little harder to follow, because you
cannot see from the call what will run. Wait for the second kind. A clock, a file, a network and chance itself are worth
handing in from the beginning, because your tests are the second kind.

## Remember

- Find what varies and make it a member that is handed in. The rest is written once.
- One action: `std::function`. Several that belong together: an abstract class.
- Hand in clocks, files and random numbers. A value is better than a function, if a value is enough.
- Parts with the same interface can wrap each other.
- "Is a" for an interface, "has a" for everything you only want to use.
