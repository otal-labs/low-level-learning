# Atomics

Four threads count what they have done. For one `+ 1`, each of them locks a mutex, adds, and unlocks. That is correct,
and it is a lot of ceremony for a single number. For exactly this case, processors have instructions that load, change
and store in **one** step which nobody can interrupt. C++ offers them as `std::atomic`. They are fast, and they are easy
to overestimate. This lesson shows both sides.

## A counter

```cpp run
#include <atomic>
#include <iostream>
#include <thread>

int main() {
    std::atomic<int> visitors = 0;
    auto count = [&visitors] {
        for (int i = 0; i < 100000; i++) {
            visitors++;
        }
    };
    {
        std::jthread north(count);
        std::jthread south(count);
    }
    std::cout << visitors << "\n";
}
```

```output
200000
```

This is the program with the race from the lesson on threads. Only the type has changed. No sanitizer complains, and the
result is right every time.

`visitors++` and `visitors += 1` are one step for an atomic. Behind them is `visitors.fetch_add(1)`, which returns the
value from *before*. That is more useful than it looks. If several threads call it on the same number, each gets a
different answer. So it can hand out work:

```cpp
const int mine = next.fetch_add(1);    // nobody else gets this number
```

## The step that is two steps

What does this do, with two threads?

```cpp
visitors = visitors + 1;
```

It compiles, there is no data race, and it loses visitors. Reading is one atomic step, and writing is another one. In
between, the other thread can do the same. Atomic means that *each single operation* is indivisible, not each line of
your program. Many people prefer to write `visitors.load()` and `visitors.store(...)`, so that every step can be seen.

Here is the same mistake with a condition. It should let at most 100 people in:

```cpp
if (inside < 100) {
    inside++;    // the other thread saw 99 as well
}
```

You know it from the lesson on mutexes: check, then act. An atomic type does not help against it.

## Compare and exchange

For such cases there is one more operation, on which nearly everything else is built. It says: "If the value is still
what I think it is, replace it. If not, tell me what it is now."

```cpp run
#include <atomic>
#include <iostream>
#include <thread>

class Hall {
public:
    // Returns false when 100 people are inside already.
    bool enter() {
        int seen = inside_.load();
        while (seen < 100) {
            if (inside_.compare_exchange_weak(seen, seen + 1)) {
                return true;
            }
        }
        return false;
    }

    int inside() const { return inside_; }

private:
    std::atomic<int> inside_ = 0;
};

int main() {
    Hall hall;
    std::atomic<int> refused = 0;
    auto door = [&] {
        for (int i = 0; i < 80; i++) {
            if (!hall.enter()) {
                refused++;
            }
        }
    };
    {
        std::jthread left(door);
        std::jthread right(door);
    }
    std::cout << hall.inside() << " inside, " << refused << " refused\n";
}
```

```output
100 inside, 60 refused
```

Go through `enter`. `seen` is what this thread believes. If `inside_` still has that value, it becomes `seen + 1`, and
the function returns true. If another thread was faster, nothing is changed, and `seen` now holds the new value, because
it is passed by reference. The loop looks at the condition again with the new number. That is the pattern: **read,
calculate, exchange if nothing has changed, otherwise try again.** With it you can make any change to *one* variable
atomic.

The `weak` in the name means that it may fail now and then without a reason. In a loop that does not matter.

## Flags

The other common use is a sign from one thread to another:

```cpp run
#include <atomic>
#include <iostream>
#include <string>
#include <thread>

int main() {
    std::string letter;
    std::atomic<bool> ready = false;

    std::jthread reader([&] {
        ready.wait(false);
        std::cout << letter << "\n";
    });

    letter = "see you on Friday";
    ready = true;
    ready.notify_one();
}
```

```output
see you on Friday
```

`letter` is an ordinary string. Two threads use it, and there is no lock. Why is that not a race? A flag gives you an
order. Everything that a thread wrote *before* it set the flag can be seen by a thread that has *seen* the flag set. The
reader looks at the string only after that.

`ready.wait(false)` sleeps as long as the value is `false`. It is new in C++20, and a small condition variable for one
atomic. Without it you would write `while (!ready) {}`, which turns at full speed.

With an ordinary `bool`, this would be a data race, and the compiler could turn the loop into one that never looks
again. Do not use `volatile` for it either. That word is for hardware. It does not make anything atomic and gives no
order between threads.

(You will read about `std::memory_order_relaxed` and its relatives. They allow the processor to give up a part of that
order, to save a little time. Leave them alone. The operations as you see them here use the strongest order, and that is
the one you can reason about.)

To ask a `std::jthread` to stop, you do not need a flag of your own. If its function takes a `std::stop_token` as the
first parameter, it can ask `token.stop_requested()`, and the destructor of the `jthread` makes that request before it
joins.

## What they do not give you

Here is a class of mistake that no tool will report:

```cpp
std::atomic<int> sold;
std::atomic<int> free_seats;

void sell() {
    sold++;
    // between these two lines, sold + free_seats is one too large
    free_seats--;
}
```

Each number is atomic. The pair is not. Another thread that looks in between sees a concert with 1001 seats. As soon as
an invariant ties **two** variables together, you need a mutex. The same is true for a vector, a string, or anything
else that is more than one number. `std::atomic<std::string>` does not even compile.

Ask these questions in this order:

1. Can each thread have its own? Then share nothing, and add up after the join.
2. Is it one number or one flag that stands for itself? Then an atomic is right.
3. Everything else: a mutex.

There are queues and lists that manage with atomics alone. They are called lock-free. They are hard to write, even for
people who do nothing else, and a mutex that is rarely fought over is nearly as fast. Use them from a library.

Atomics are not free of cost, by the way. If four threads change the same number all the time, the processor cores have
to pass it around among themselves, and each one waits. The first point on the list is the fastest for a reason.

You have used an atomic for a long time without knowing. The counter in a `std::shared_ptr` is one. That is why copying
a `shared_ptr` costs more than copying a raw pointer, and why it is safe with threads. What it points at is not
protected.

## Remember

- `std::atomic<int>` with `++` or `fetch_add`: one step that nobody can interrupt. `fetch_add` returns the old value.
- `x = x + 1` on an atomic is two steps. So is `if (x < 100) x++`.
- `compare_exchange_weak` in a loop makes any change to one variable atomic.
- What was written before a flag was set is visible to whoever sees the flag.
- Two variables that belong together need a mutex.
