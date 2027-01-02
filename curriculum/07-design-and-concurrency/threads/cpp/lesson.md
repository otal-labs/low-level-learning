# Threads

Your computer has several processor cores, and your program uses one of them. The others are idle while it counts
through ten million numbers. Or it waits for a slow disk, and meanwhile the window does not react. A **thread** is a
second path through the same program that runs at the same time. This lesson starts some, waits for them, and then looks
at the mistake that makes threads famous.

## Start and wait

```cpp run
#include <iostream>
#include <thread>

long long add_up(int from, int to) {
    long long sum = 0;
    for (int n = from; n < to; n++) {
        sum += n;
    }
    return sum;
}

int main() {
    long long low = 0;
    long long high = 0;
    {
        std::jthread first([&low] { low = add_up(0, 500000); });
        std::jthread second([&high] { high = add_up(500000, 1000000); });
    }
    std::cout << low + high << "\n";
}
```

```output
499999500000
```

A `std::jthread` takes something that can be called and runs it in a new thread. The constructor comes back at once, so
from then on `main` and the lambdas run at the same time. Here each lambda captures a reference to the variable for its
result.

Waiting for a thread to end is called **joining**, and that is what the `j` stands for. The destructor of a `jthread`
joins. So the inner block is not decoration: at its closing brace, `main` waits for both threads. After it, and not
before, `low` and `high` are finished and may be read. You can also call `first.join()` yourself.

You will often see `std::thread` without the `j`. It is older, and its destructor does not wait. If you forget the
`join()`, it ends the whole program. Take `jthread`. It is RAII for threads.

```
main     ── first ── second ─────── } ─────────── print
              │        │            ▲     ▲
first         └────────┼── add_up ──┘     │
                       │                  │
second                 └────── add_up ────┘
```

If you compile this yourself with an older system, add `-pthread` to the command.

## Who runs when?

Nobody can say. The operating system decides, and it decides anew each time. If the threads printed something, the order
could be different on every run. Look at this and list what it can print:

```cpp
std::jthread a([] { std::cout << "a\n"; });
std::jthread b([] { std::cout << "b\n"; });
std::cout << "c\n";
```

All six orders of a, b and c are possible. On your machine you may see the same one a thousand times, and another one on
the day you show it to somebody. So never conclude from "it always worked" that a program with threads is right. The
only order you can rely on is the one you force. Everything before the thread was made happens before the thread, and
everything in it happens before the join is over.

## What they share

Each thread has its own stack, so its local variables belong to it alone. Everything else is shared: global variables,
the heap, and everything that a lambda captured by reference. That is what makes threads fast, and dangerous. Two of
them count together here:

```cpp crash
#include <iostream>
#include <thread>

int main() {
    int visitors = 0;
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

You expect 200000. Without the sanitizer, four runs of the same program in C printed 200000, 130084, 184856 and 188293.
Note the first one: it was right by luck. Why? `visitors++` looks like one step. For the processor it is three: load the
number, add one, store it.

```
north            south            visitors
load   41                           41
                 load   41          41
add    42        add    42
store  42                           42
                 store  42          42     ← two visitors, counted once
```

This is a **data race**: two threads use the same memory at the same time, at least one of them writes, and nothing puts
them in an order. In C++, that is undefined behaviour. It is not only "sometimes one too few". The compiler assumes that
it never happens.

The lessons about threads use another sanitizer, the thread sanitizer. It watches who touched which memory. It says:

```
WARNING: ThreadSanitizer: data race
Read of size 4 at 0x… by thread T2:
  #0 operator() main.cpp:8
Previous write of size 4 at 0x… by thread T1:
  #0 operator() main.cpp:8
```

Two accesses, two threads, the same place. It even finds races that did no harm this time. But it can only judge what
the program really did in this run, so a run without a report is not a proof. It cannot be used together with the
address sanitizer, so for a real project you build twice.

A container does not protect itself, by the way. Two threads that call `push_back` on the same vector race for its size
and its memory.

## The simplest cure: do not share

You have already seen the cure in the first program. Each thread had a variable of its own for the result. Nobody else
touched it until after the join, and then `main` put the results together. Whenever you can, cut the work so that
everyone has their own piece and their own result. Then you need nothing from the next lessons, and it is also the
fastest way.

With more than two threads, use vectors:

```cpp run
#include <algorithm>
#include <cstddef>
#include <iostream>
#include <span>
#include <string>
#include <thread>
#include <vector>

int main() {
    const std::string text =
        "a thread is a second path through the same program";
    constexpr std::size_t parts = 3;
    std::vector<long> found(parts);
    {
        std::vector<std::jthread> threads;
        for (std::size_t i = 0; i < parts; i++) {
            const std::size_t from = text.size() * i / parts;
            const std::size_t to = text.size() * (i + 1) / parts;
            threads.emplace_back([&found, i,
                    piece = std::span(text).subspan(from, to - from)] {
                found[i] = std::count(piece.begin(), piece.end(), 'a');
            });
        }
    }
    std::cout << found[0] + found[1] + found[2] << " times\n";
}
```

```output
6 times
```

Look at the captures. `i` is copied. With `[&]`, all threads would refer to the **same** `i`, and by the time a thread
reads it, the loop has moved on or has ended. That mistake catches nearly everybody once. The vector `found` is captured
by reference, and that is fine for two reasons. It lives longer than the threads, because it was declared before them.
And each thread writes only its own element. Different elements are different memory, so there is no race.

`emplace_back` makes the thread right in the vector, from the lambda.

Reading together is always fine. Ten threads may read the same `text` as long as nobody changes it.

## Exceptions stay in their thread

An exception cannot leave a thread. If nobody catches it inside, the program ends. If you want a result or an exception
to come back, there is `std::async`. It runs a function, possibly in another thread, and gives you a `std::future`:

```cpp run
#include <future>
#include <iostream>
#include <stdexcept>

int parse(int line) {
    if (line == 3) {
        throw std::runtime_error("line 3 is damaged");
    }
    return line * 10;
}

int main() {
    std::future<int> good = std::async(std::launch::async, parse, 2);
    std::future<int> bad = std::async(std::launch::async, parse, 3);
    std::cout << good.get() << "\n";
    try {
        std::cout << bad.get() << "\n";
    } catch (const std::runtime_error& e) {
        std::cout << e.what() << "\n";
    }
}
```

```output
20
line 3 is damaged
```

`get()` waits for the result, and throws here what was thrown there. For a single calculation on the side, this is the
most comfortable tool.

## Is it worth it?

Starting a thread and waiting for it costs time, about twenty microseconds on the computer where this was written. For
adding up a thousand numbers, that is far more than the work. Threads pay off with large pieces of work and about as
many threads as there are cores, a number that `std::thread::hardware_concurrency()` tells you. With twice as many cores
you get at best twice the speed. Usually less, because some parts have to be done one after the other.

## Remember

- `std::jthread t(f);` runs `f` at the same time. The end of `t` waits for it.
- Until then, nothing is known about the order.
- Two threads, the same memory, one of them writes, no order: a data race, and undefined behaviour.
- Give each thread its own piece and its own place for the result. Put the results together after the join.
- Capture loop variables by copy. What you capture by reference has to live longer than the thread.
