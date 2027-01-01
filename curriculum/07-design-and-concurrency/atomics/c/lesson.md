# Atomics

Four threads count what they have done. For one `+ 1`, each of them locks a mutex, adds, and unlocks. That is correct,
and it is a lot of ceremony for a single number. For exactly this case, processors have instructions that load, change
and store in **one** step which nobody can interrupt. C offers them as **atomic** types. They are fast, and they are
easy to overestimate. This lesson shows both sides.

## A counter

```c run
#include <pthread.h>
#include <stdatomic.h>
#include <stdio.h>

atomic_int visitors = 0;

void *count(void *arg) {
    for (int i = 0; i < 100000; i++) {
        atomic_fetch_add(&visitors, 1);
    }
    return arg;
}

int main(void) {
    pthread_t north;
    pthread_t south;
    if (pthread_create(&north, NULL, count, NULL) != 0
            || pthread_create(&south, NULL, count, NULL) != 0) {
        return 1;
    }
    pthread_join(north, NULL);
    pthread_join(south, NULL);
    printf("%d\n", visitors);
    return 0;
}
```

```output
200000
```

This is the program with the race from the lesson on threads, with two changes: the type is `atomic_int`, and the
addition is `atomic_fetch_add`. No sanitizer complains, and the result is right every time. `visitors++` does the same
for an atomic variable.

`atomic_fetch_add` returns the value from *before*. That is more useful than it looks. If several threads call it on the
same number, each gets a different answer. So it can hand out work:

```c
int mine = atomic_fetch_add(&next, 1);    // nobody else gets this number
```

## The step that is two steps

What does this do, with two threads?

```c
visitors = visitors + 1;
```

It compiles, there is no data race, and it loses visitors. Reading is one atomic step, and writing is another one. In
between, the other thread can do the same. Atomic means that *each single operation* is indivisible, not each line of
your program.

Here is the same mistake with a condition. It should let at most 100 people in:

```c
if (inside < 100) {
    inside++;    // the other thread saw 99 as well
}
```

You know it from the lesson on mutexes: check, then act. An atomic type does not help against it.

## Compare and exchange

For such cases there is one more operation, on which nearly everything else is built. It says: "If the value is still
what I think it is, replace it. If not, tell me what it is now."

```c run
#include <pthread.h>
#include <stdatomic.h>
#include <stdbool.h>
#include <stdio.h>

atomic_int inside = 0;
atomic_int refused = 0;

bool enter(void) {
    int seen = atomic_load(&inside);
    while (seen < 100) {
        if (atomic_compare_exchange_weak(&inside, &seen, seen + 1)) {
            return true;
        }
    }
    return false;
}

void *door(void *arg) {
    for (int i = 0; i < 80; i++) {
        if (!enter()) {
            atomic_fetch_add(&refused, 1);
        }
    }
    return arg;
}

int main(void) {
    pthread_t doors[2];
    for (int i = 0; i < 2; i++) {
        if (pthread_create(&doors[i], NULL, door, NULL) != 0) {
            return 1;
        }
    }
    for (int i = 0; i < 2; i++) {
        pthread_join(doors[i], NULL);
    }
    printf("%d inside, %d refused\n", inside, refused);
    return 0;
}
```

```output
100 inside, 60 refused
```

Go through `enter`. `seen` is what this thread believes. If `inside` still has that value, it becomes `seen + 1`, and
the function returns true. If another thread was faster, nothing is changed, and `seen` now holds the new value, because
the address of `seen` was passed. The loop looks at the condition again with the new number. That is the pattern:
**read, calculate, exchange if nothing has changed, otherwise try again.** With it you can make any change to *one*
variable atomic.

The `weak` in the name means that it may fail now and then without a reason. In a loop that does not matter.

## Flags

The other common use is a sign from one thread to another:

```c run
#include <pthread.h>
#include <stdatomic.h>
#include <stdbool.h>
#include <stdio.h>

atomic_bool stop = false;
atomic_long rounds = 0;

void *work(void *arg) {
    while (!stop) {
        rounds++;
    }
    return arg;
}

int main(void) {
    pthread_t t;
    if (pthread_create(&t, NULL, work, NULL) != 0) {
        return 1;
    }
    while (rounds < 1000) {
        // let it work a little
    }
    stop = true;
    pthread_join(t, NULL);
    printf("%s\n",
        rounds >= 1000 ? "stopped after some work" : "too early");
    return 0;
}
```

```output
stopped after some work
```

With an ordinary `bool`, that would be a data race, and the compiler could turn the loop into one that never looks
again. Do not use `volatile` for it either. That word is for hardware. It does not make anything atomic and gives no
order between threads.

A flag gives you an order as well. Everything that a thread wrote *before* it set the flag can be seen by a thread that
has *seen* the flag set. So you may fill an ordinary struct, set the atomic flag, and another thread that finds the flag
set may read the struct. No lock is needed.

(You will read about `memory_order_relaxed` and its relatives. They allow the processor to give up a part of that order,
to save a little time. Leave them alone. The operations as you see them here use the strongest order, and that is the
one you can reason about.)

And do not wait in such a loop for long. It turns at full speed. If the wait may take time, use a condition variable.

## What they do not give you

Here is a class of mistake that no tool will report:

```c
atomic_int sold;
atomic_int free_seats;

void sell(void) {
    sold++;
    // between these two lines, sold + free_seats is one too large
    free_seats--;
}
```

Each number is atomic. The pair is not. Another thread that looks in between sees a concert with 1001 seats. As soon as
an invariant ties **two** variables together, you need a mutex. The same is true for a list, a string, or anything else
that is more than one number.

Ask these questions in this order:

1. Can each thread have its own? Then share nothing, and add up after the join.
2. Is it one number or one flag that stands for itself? Then an atomic is right.
3. Everything else: a mutex.

There are queues and lists that manage with atomics alone. They are called lock-free. They are hard to write, even for
people who do nothing else, and a mutex that is rarely fought over is nearly as fast. Use them from a library.

Atomics are not free of cost, by the way. If four threads change the same number all the time, the processor cores have
to pass it around among themselves, and each one waits. The first point on the list is the fastest for a reason.

## Remember

- `atomic_int` with `atomic_fetch_add`: one step that nobody can interrupt. It returns the old value.
- `x = x + 1` on an atomic is two steps. So is `if (x < 100) x++`.
- `atomic_compare_exchange_weak` in a loop makes any change to one variable atomic.
- What was written before a flag was set is visible to whoever sees the flag.
- Two variables that belong together need a mutex.
