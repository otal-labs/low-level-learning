# A thread pool

A photo program makes small versions of 2000 pictures. One thread for each picture would mean 2000 threads for 8 cores.
They fight for the processors, and each needs time to start and a stack of its own. One thread for everything would
leave seven cores idle. What you want is a small team that stays, and a pile of work from which everybody takes the next
piece. That is a **thread pool**, and you have all the parts for it: threads, a mutex, a condition variable,
`std::function` and RAII.

## What should it look like from outside?

Start with the user, as in the lesson on small interfaces. What do they want to say? "Do this, when somebody has time."
And at the end: "Wait until everything is done."

```cpp
Pool pool(4);
for (const Picture& p : pictures) {
    pool.submit([&p] { make_small(p); });
}
// at the end of the block, the pool finishes all work and stops
```

One function and a constructor. The user does not see a mutex, a thread or a queue. And the end needs no function at
all, because it is a scope. That is the interface to aim for.

## What is inside

```
submit ──▶  queue of std::function<void()>  ──▶  worker 1
             protected by one mutex         ──▶  worker 2
             condition: not empty           ──▶  worker 3
                        or closing          ──▶  worker 4
```

Each worker runs the same loop: *wait until there is a job or the pool is closing. If there is a job, take it out, and
run it. If there is none, the pool is closing, so go home.* You know this queue from the lesson about condition
variables. What is new is only that its elements are functions.

Here is the heart of it. Read it slowly, because a detail is wrong on purpose.

```cpp
void work() {
    std::unique_lock lock(mutex_);
    while (true) {
        wake_.wait(lock, [this] { return !jobs_.empty() || closing_; });
        if (jobs_.empty()) {
            return;
        }
        std::function<void()> job = std::move(jobs_.front());
        jobs_.pop();
        job();
    }
}
```

It gives the right results, and only one core is busy. Did you find it? The job runs with the mutex held. While one
worker works, nobody else can get a job, and nobody can submit one. Even worse, a job that calls `submit` itself waits
for its own lock, for ever. The remedy is to give the lock back before `job();` and to take it again afterwards. **Hold
the lock for the queue, never for the work.**

## The end

The destructor has to do three things in the right order.

1. Take the lock, set `closing_`, give the lock back.
2. Wake everybody with `notify_all`.
3. Join all threads.

Now a question about the members. The threads use the mutex, the queue and the condition variable. When the pool ends,
which of the members has to end first? The threads. Members end in the reverse order of their declaration, so **the
threads have to be declared last**. The destructors of the `jthread`s do the joining, and after that nobody uses the
mutex any more. If you put the vector of threads at the top, the mutex ends while workers are still waiting for it.

It is the same at the beginning. The first thread starts running while the constructor is still busy. Everything it
touches has to be there by then.

## Waiting inside the pool

There is one deadlock that every pool invites. A job submits a second job and waits for its result. With four workers,
four such jobs can be running at the same time. All four wait for jobs that are still in the queue, and nobody is left
to run them. So a job must never wait for another job of the same pool. Let the first job end, and let whoever needs
both results wait outside.

## How many threads?

For work that calculates, about as many as there are cores: `std::thread::hardware_concurrency()`, which may return 0 if
it does not know. More only get in each other's way. For work that mostly waits, for a disk or a network, more can make
sense.

And how large should a job be? Each one costs a lock, a wakeup and often a piece of heap memory. That is a few
microseconds. If a job only adds two numbers, the pool is slower than a loop. Put many small pieces together, so that a
job takes at least some tens of microseconds.

Finding such numbers by guessing does not work. The lesson on profiling shows how to measure them.

## Optional: getting something back

The exercise does not need this. Come back to it when a job of yours can fail, or has a result.

A job can throw. An exception that leaves the function of a thread ends the whole program. So a pool has to decide
something. The simplest rule is to say in the comment that a job must not throw. The better one is to hand the exception
to the person who submitted the job, together with the result. The library has the parts for this:

```cpp run
#include <functional>
#include <future>
#include <iostream>
#include <memory>
#include <stdexcept>
#include <thread>
#include <vector>

int main() {
    std::vector<std::function<void()>> jobs;

    auto half = [&jobs](int n) {
        auto task = std::make_shared<std::packaged_task<int()>>([n] {
            if (n % 2 != 0) {
                throw std::invalid_argument("odd");
            }
            return n / 2;
        });
        jobs.push_back([task] { (*task)(); });
        return task->get_future();
    };

    std::future<int> eight = half(8);
    std::future<int> seven = half(7);
    std::jthread worker([&jobs] {
        for (auto& job : jobs) {
            job();
        }
    });

    std::cout << eight.get() << "\n";
    try {
        std::cout << seven.get() << "\n";
    } catch (const std::invalid_argument& e) {
        std::cout << "sorry: " << e.what() << "\n";
    }
}
```

```output
4
sorry: odd
```

A `std::packaged_task<int()>` wraps a function. When it is called, it puts the result, or the exception, into a
`std::future`, and whoever holds the future gets it with `get()`. It can be moved and not copied, and `std::function`
only accepts what can be copied. That is why it is in a `shared_ptr`: all copies of the job lead to the same task. The
future does not need the task any more. The result waits in a place that belongs to both of them.

## Remember

- A pool is a queue of `std::function<void()>` and a few threads that stay.
- Hold the lock to take a job out. Run the job without it.
- Closing: set the flag with the lock held, `notify_all`, join. Jobs that were submitted are still done.
- Declare the threads last, so that they end first.
- A job must not wait for another job of the same pool.
