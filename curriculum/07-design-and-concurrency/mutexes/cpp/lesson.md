# Mutexes

Giving every thread its own data is the best way, and sometimes it is not possible. Three ticket windows sell seats for
the same concert. There is one number of free seats, and all three have to change it. So they must not do it at the same
moment. They need a key to the room, and there is only one key. In a program, the key is called a **mutex**, short for
"mutual exclusion".

## One at a time

```cpp run
#include <iostream>
#include <mutex>
#include <thread>
#include <vector>

class Concert {
public:
    explicit Concert(int seats) : free_seats_(seats) {}

    // Returns false when there are not enough seats left.
    bool sell(int seats) {
        std::lock_guard guard(mutex_);
        if (seats > free_seats_) {
            refused_++;
            return false;
        }
        free_seats_ -= seats;
        return true;
    }

    void print() const {
        std::lock_guard guard(mutex_);
        std::cout << free_seats_ << " free, " << refused_ << " refused\n";
    }

private:
    mutable std::mutex mutex_;  // protects everything below
    int free_seats_;
    int refused_ = 0;
};

int main() {
    Concert concert(1000);
    {
        std::vector<std::jthread> windows;
        for (int i = 0; i < 3; i++) {
            windows.emplace_back([&concert] {
                for (int n = 0; n < 400; n++) {
                    concert.sell(1);
                }
            });
        }
    }
    concert.print();
}
```

```output
0 free, 200 refused
```

`std::lock_guard guard(mutex_);` takes the key. If another thread has it, this line waits until the key is back. At the
end of the block, the destructor of `guard` gives it back. That is RAII again, and it matters here more than anywhere
else: the first `return` in `sell` cannot forget to unlock, and neither can an exception. A mutex also has the functions
`lock()` and `unlock()`. Do not call them yourself.

The part of the program in which the key is held is called the **critical section**. Only one thread at a time can be in
it.

Which window sells which seat is different on each run. The total is not: 1200 tries, 1000 seats, 200 refused.

`mutable` allows `print`, a `const` function, to lock the mutex. That is what the word is for: something that changes
inside and that nobody outside can see.

A mutex knows nothing about what it protects. The connection exists only in your head, and in the comment. That is why
both are private members of the same class. Nobody can reach `free_seats_` without going through a function, and every
public function locks. If you ever return a reference to a protected member, you have handed out a way around the lock.

## Too small is as bad as none

You might want to lock as little as possible. Look at this version of `sell`. Each access is protected, and the thread
sanitizer finds no race. What can still go wrong?

```cpp
if (seats <= concert.free_seats()) {    // locks, looks, unlocks
    // here another thread can sell the last seat
    concert.take(seats);                // locks, changes, unlocks
}
```

Two windows ask, both hear "one is left", and both sell it. The answer was out of date as soon as the lock was given
back. This is called **check, then act**, and the two belong into *one* critical section. So a class for several threads
needs functions that do the whole thing. `sell`, which may say no, is such a function. `free_seats` and `take` are not.

The rule: hold the lock from the moment you look until the moment you have changed everything that has to fit together.
An invariant such as "sold plus free is 1000" may be broken inside, for a moment. It has to be true again before you
unlock.

No tool finds this mistake for you. The sanitizer looks for memory without an order. Here there is an order, only a
wrong one.

## The guard without a name, again

```cpp
std::lock_guard{mutex_};    // locked, and unlocked at the semicolon
```

You know this one from the lesson about scope. With parentheses it is stranger still. The compiler reads
`std::unique_lock<std::mutex>(mutex_);` as a new variable that is called `mutex_`. (A `unique_lock` is a guard that may
also be empty. You will need it in the next lesson.) So this line locks nothing at all, and all you get is a warning
about parentheses. Give the guard a name.

A thread that locks the same mutex a second time waits for itself. That happens when one public function calls another.
Split off a private function that expects the lock to be held already, and say so in its name: `refuse_locked()`.

## Waiting in a circle

With two mutexes, a new problem appears. One thread moves something from shelf A to shelf B, and another one from B to
A.

```
thread 1:  lock A  ✓      lock B  … waits for thread 2
thread 2:  lock B  ✓      lock A  … waits for thread 1
```

Each has what the other one needs, and nobody ever gives in. That is a **deadlock**. The program does not crash. It just
stands still, perhaps once a month. In the program below it cannot happen, because the two threads run one after the
other. The sanitizer warns all the same, because it remembers in which order locks were taken:

```cpp crash mac=run
#include <mutex>
#include <thread>

int main() {
    std::mutex shelf_a;
    std::mutex shelf_b;
    std::jthread([&] {
        std::lock_guard first(shelf_a);
        std::lock_guard second(shelf_b);
    }).join();
    std::jthread([&] {
        std::lock_guard first(shelf_b);
        std::lock_guard second(shelf_a);
    }).join();
}
```

```
WARNING: ThreadSanitizer: lock-order-inversion (potential deadlock)
Cycle in lock order graph: M0 (0x…) => M1 (0x…) => M0
```

<!-- mac: this program ends without a report. Apple's sanitizer finds two threads at the same memory, but it does not remember the order of locks. -->

`M0 => M1 => M0`: somebody took the second while holding the first, and somebody did the opposite.

The cure is to take both in one step. `std::scoped_lock` accepts several mutexes and gets them in a way that cannot end
in a circle, whatever order you write:

```cpp run
#include <iostream>
#include <mutex>
#include <thread>

struct Shelf {
    std::mutex mutex;
    int books = 100;
};

void move_book(Shelf& from, Shelf& to) {
    std::scoped_lock lock(from.mutex, to.mutex);
    from.books--;
    to.books++;
}

int main() {
    Shelf a;
    Shelf b;
    {
        std::jthread there([&] {
            for (int i = 0; i < 1000; i++) {
                move_book(a, b);
            }
        });
        std::jthread back([&] {
            for (int i = 0; i < 990; i++) {
                move_book(b, a);
            }
        });
    }
    std::cout << a.books << " " << b.books << "\n";
}
```

```output
90 110
```

It must not get the same mutex twice, so think about `move_book(a, a)`.

If the two locks are taken in different functions, `scoped_lock` cannot help. Then you need a rule for everybody:
**always take locks in the same order**, for example the one with the lower number first. Better still, hold only one
lock at a time. And never call a function you do not know, such as a `std::function` that somebody gave you, while you
hold one. Who knows what it locks.

## One big lock or many small ones?

Start with one mutex for one class with its invariants. As long as the critical sections are short, a few lines and no
reading of files, threads rarely meet. Taking a free mutex costs very little. What is expensive is waiting. Only when
you have measured that threads wait for each other, divide the data, with a lock for each part. More locks mean more
orders, and more chances for a deadlock.

If all threads spend their time in the same critical section, they work one after the other, and you could have done
without them. The best critical section is still the one you do not need: let each thread add up its own part, and lock
once at the end.

## Remember

- `std::lock_guard guard(mutex_);` locks until the end of the block. It needs a name.
- Checking and changing belong into one critical section, and so into one function of the class.
- The mutex is a private member next to the data it protects. All access goes through it, also reading.
- `std::scoped_lock lock(a, b);` takes several without a deadlock. Otherwise, the same order everywhere.
- Keep critical sections short, and call nothing unknown in them.
