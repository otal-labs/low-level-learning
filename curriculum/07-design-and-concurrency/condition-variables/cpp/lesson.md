# Condition variables

One thread reads orders, and others carry them out. When there is no order, what should the others do? A mutex keeps
them from disturbing each other, but it cannot say "wake me when something is there". They could look again and again,
and keep a processor core busy with nothing. A **condition variable** lets a thread sleep until another one tells it
that something has changed.

## Looking all the time

This is the first idea that everybody has:

```cpp crash
#include <iostream>
#include <thread>

int main() {
    int plates = 0;
    bool ready = false;
    std::jthread guest([&] {
        while (!ready) {
            // wait for dinner
        }
        std::cout << "eating from " << plates << " plates\n";
    });
    plates = 2;
    ready = true;
}
```

```
WARNING: ThreadSanitizer: data race
```

It is a data race, so it is wrong. It may even wait for ever: the compiler sees a loop that never changes `ready`, so it
may read it once and never again. With a mutex around each look it would be correct, and it would still turn at full
speed.

## Sleep until told

```cpp run
#include <condition_variable>
#include <iostream>
#include <mutex>
#include <thread>

int main() {
    std::mutex mutex;
    std::condition_variable changed;
    bool ready = false;  // protected by mutex

    std::jthread guest([&] {
        std::unique_lock lock(mutex);
        changed.wait(lock, [&] { return ready; });
        std::cout << "eating\n";
    });

    {
        std::lock_guard guard(mutex);
        ready = true;
    }
    changed.notify_one();
}
```

```output
eating
```

Three things belong together: a **condition** in ordinary variables (`ready`), the **mutex** that protects it, and the
**condition variable** for sleeping and waking.

`changed.wait(lock, f)` means: if `f()` is false, sleep, and look again each time you are woken, until it is true. While
it sleeps, it does something remarkable. It gives the mutex back *and* falls asleep, in one step. When it wakes up, it
takes the mutex again. So the condition can be changed while you sleep, and it is protected again when you look at it.

For this, `wait` has to be able to unlock and lock. A `lock_guard` cannot do that. A `std::unique_lock` can. Apart from
that, it is the same guard.

Why must it be one step? Imagine the guest unlocks first and falls asleep afterwards. In the gap between, the kitchen
sets `ready` and notifies. Nobody is asleep yet, so nobody hears it. Then the guest goes to sleep, for ever. A
notification is not stored. If nobody is waiting, it is gone. That is called a **lost wakeup**, and it is why `ready`
has to be changed with the mutex held.

## Woken is not the same as true

There is also a `wait(lock)` without a condition. With it, you would have to write the loop yourself:

```cpp
while (!ready) {
    changed.wait(lock);
}
```

People like to write `if` there. You were woken, so it must be ready? There are two reasons why not.

First, somebody may have been faster. Two threads wait for an order. One order comes, and one of the two is woken.
Before it gets the mutex, a third thread comes by and takes the order. When the woken one looks, there is nothing.

Second, the system is allowed to wake a thread for no reason at all. This is called a **spurious wakeup**. It is rare,
and it makes the systems underneath simpler.

So being woken means "**look again**". The version with the function does that by itself. Use it always.

## A queue between threads

The most useful thing you can build with this is a queue. Some threads put work in, and others take it out. Neither has
to know the other.

```
readers  ──push──▶  [ order | order | order |       ]  ──pop──▶  workers
                     at most so many places
```

Why "at most"? If the readers are faster, a queue without a limit grows until the memory is full. With a limit, a fast
reader has to wait. So there are two conditions to wait for: *there is something in it* for the workers, and *there is
room* for the readers. Give each its own condition variable.

```cpp run
#include <condition_variable>
#include <cstddef>
#include <iostream>
#include <mutex>
#include <queue>
#include <thread>
#include <utility>

template <typename T>
class BoundedQueue {
public:
    explicit BoundedQueue(std::size_t capacity) : capacity_(capacity) {}

    void push(T item) {
        {
            std::unique_lock lock(mutex_);
            not_full_.wait(lock,
                [this] { return items_.size() < capacity_; });
            items_.push(std::move(item));
        }
        not_empty_.notify_one();
    }

    T pop() {
        std::unique_lock lock(mutex_);
        not_empty_.wait(lock, [this] { return !items_.empty(); });
        T item = std::move(items_.front());
        items_.pop();
        lock.unlock();
        not_full_.notify_one();
        return item;
    }

private:
    std::size_t capacity_;
    std::mutex mutex_;
    std::condition_variable not_empty_;
    std::condition_variable not_full_;
    std::queue<T> items_;  // protected by mutex_
};

int main() {
    BoundedQueue<int> queue(2);
    std::jthread reader([&queue] {
        for (int i = 1; i <= 6; i++) {
            queue.push(i * 10);
        }
    });
    for (int i = 0; i < 6; i++) {
        std::cout << queue.pop() << " ";
    }
    std::cout << "\n";
}
```

```output
10 20 30 40 50 60 
```

With one reader and one taker, the order is kept, whatever the timing.

`notify_one` wakes one waiting thread, and `notify_all` all of them. One new item is enough for one worker, so
`notify_one` fits here. When something happens that concerns everybody, use `notify_all`. If you are not sure,
`notify_all` is always correct. It may only wake some for nothing.

You may notify after unlocking, as here. Then the one who wakes up does not have to wait for the mutex right away. What
must be inside of the lock is the change.

## How does it end?

In the example, `main` knew that six items would come. Workers do not usually know that. They sleep in `pop` and wait
for an order that never comes, and the join waits for them, for ever. The end has to be a part of the condition. Give
the queue a member `closed_`:

- `close()` sets it, with the mutex held, and wakes **everybody**.
- `pop()` waits until there is something in it **or** it is closed. It returns a `std::optional<T>`, and an empty one
  means "no more".
- What is still in the queue when it is closed will be worked on. So `pop` looks for items first, and then asks whether
  it is closed.

This is the exercise.

## When a program stands still

A program that hangs shows no message. Ask it: start it in `gdb`, or attach with `gdb -p`, and let it print where every
thread stands, with `thread apply all bt`. If all of them are in `condition_variable::wait`, somebody forgot to notify,
or to close. If they are in `mutex::lock`, it is a deadlock.

## Remember

- A condition variable always comes with a mutex and a condition in ordinary variables.
- `cv.wait(lock, [&] { return condition; });` with a `std::unique_lock`. Never wait without a condition.
- `wait` gives the mutex back while it sleeps, and has it again when it returns.
- Change the condition with the mutex held. Then `notify_one` or `notify_all`.
- Think about the end: closing has to wake everybody.
