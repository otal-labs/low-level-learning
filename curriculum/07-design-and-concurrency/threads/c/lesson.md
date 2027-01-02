# Threads

Your computer has several processor cores, and your program uses one of them. The others are idle while it counts
through ten million numbers. Or it waits for a slow disk, and meanwhile the window does not react. A **thread** is a
second path through the same program that runs at the same time. This lesson starts some, waits for them, and then looks
at the mistake that makes threads famous.

## Start and wait

```c run
#include <pthread.h>
#include <stdio.h>

typedef struct {
    int from;
    int to;
    long long sum;    // filled by the thread
} job;

void *add_up(void *arg) {
    job *j = arg;
    for (int n = j->from; n < j->to; n++) {
        j->sum += n;
    }
    return NULL;
}

int main(void) {
    job low = {.from = 0, .to = 500000};
    job high = {.from = 500000, .to = 1000000};
    pthread_t first;
    pthread_t second;
    if (pthread_create(&first, NULL, add_up, &low) != 0) {
        return 1;
    }
    if (pthread_create(&second, NULL, add_up, &high) != 0) {
        pthread_join(first, NULL);
        return 1;
    }
    pthread_join(first, NULL);
    pthread_join(second, NULL);
    printf("%lld\n", low.sum + high.sum);
    return 0;
}
```

```output
499999500000
```

`pthread_create` starts a function in a new thread and comes back at once. Its four arguments are: where to store the
handle of the thread, settings (`NULL` for the usual ones), the function, and **one** pointer that is given to the
function. From this moment on, `main` and `add_up` run at the same time. The function always takes a `void *` and
returns a `void *`. If you want to give it more, put it in a struct, as here. The results come back in the same struct.

`pthread_join` waits until that thread has ended. After it, and not before, `low.sum` is finished and may be read.
Without the join, `main` would print whatever is there so far, and when `main` returns, the whole program ends, with all
of its threads.

When you compile this yourself, add `-pthread`: `gcc -pthread main.c -o app`.

```
main     ──create──create──────────join────join── print
              │       │              ▲       ▲
first         └───────┼── add_up ────┘       │
                      │                      │
second                └────── add_up ────────┘
```

## Who runs when?

Nobody can say. The operating system decides, and it decides anew each time. If the threads printed something, the order
could be different on every run. Look at this program and list what it can print:

```c
void *say(void *arg) {
    puts(arg);
    return NULL;
}
// main: create a thread that says "a", create a thread that says "b", say
// "c", join both
```

All six orders of a, b and c are possible. On your machine you may see the same one a thousand times, and another one on
the day you show it to somebody. So never conclude from "it always worked" that a program with threads is right. The
only order you can rely on is the one you force. Everything before `pthread_create` happens before the thread, and
everything in the thread happens before `pthread_join` returns.

## What they share

Each thread has its own stack, so its local variables belong to it alone. Everything else is shared: global variables,
the heap, and everything somebody has a pointer to. That is what makes threads fast, and dangerous. Two of them count
together here:

```c crash
#include <pthread.h>
#include <stdio.h>

int visitors = 0;

void *count(void *arg) {
    (void)arg;
    for (int i = 0; i < 100000; i++) {
        visitors++;
    }
    return NULL;
}

int main(void) {
    pthread_t north;
    pthread_t south;
    pthread_create(&north, NULL, count, NULL);
    pthread_create(&south, NULL, count, NULL);
    pthread_join(north, NULL);
    pthread_join(south, NULL);
    printf("%d\n", visitors);
    return 0;
}
```

You expect 200000. Without the sanitizer, four runs printed 200000, 130084, 184856 and 188293. Note the first one: it
was right by luck. Why? `visitors++` looks like one step. For the processor it is three: load the number, add one, store
it.

```
north            south            visitors
load   41                           41
                 load   41          41
add    42        add    42
store  42                           42
                 store  42          42     ← two visitors, counted once
```

This is a **data race**: two threads use the same memory at the same time, at least one of them writes, and nothing puts
them in an order. In C, that is undefined behaviour. It is not only "sometimes one too few". The compiler assumes that
it never happens.

The lessons about threads use another sanitizer, the thread sanitizer. It watches who touched which memory. It says:

```
WARNING: ThreadSanitizer: data race
Read of size 4 at 0x… by thread T2:
  #0 count main.c:9
Previous write of size 4 at 0x… by thread T1:
  #0 count main.c:9
```

Two accesses, two threads, the same place. It even finds races that did no harm this time. But it can only judge what
the program really did in this run, so a run without a report is not a proof. It cannot be used together with the
address sanitizer, so for a real project you build twice.

## The simplest cure: do not share

You have already seen the cure in the first program. Each thread had a `job` of its own. Nobody else touched it until
after the join, and then `main` put the results together. Whenever you can, cut the work so that everyone has their own
piece and their own result. Then you need nothing from the next lessons, and it is also the fastest way.

Reading together is fine. Ten threads may read the same table as long as nobody changes it.

## The loop that hands out the wrong number

One more trap, which catches nearly everybody:

```c crash
#include <pthread.h>
#include <stdio.h>

int seen[4];

void *work(void *arg) {
    int number = *(int *)arg;
    seen[number % 4]++;
    return NULL;
}

int main(void) {
    pthread_t threads[4];
    for (int i = 0; i < 4; i++) {
        pthread_create(&threads[i], NULL, work, &i);
    }
    for (int i = 0; i < 4; i++) {
        pthread_join(threads[i], NULL);
    }
    printf("%d %d %d %d\n", seen[0], seen[1], seen[2], seen[3]);
    return 0;
}
```

```
WARNING: ThreadSanitizer: data race
```

All four threads get the address of the **same** `i`. When a thread gets around to reading it, the loop has moved on.
Some numbers come twice and some never. Give each thread something that belongs to it: an element of an array of jobs,
which lives until after the join.

That is also the answer to a question about lifetime. The thing you pass has to live as long as the thread uses it. A
local variable of a function that returns before the join is gone too early.

## Is it worth it?

Starting a thread and waiting for it costs time, about twenty microseconds on the computer where this was written. For
adding up a thousand numbers, that is far more than the work. Threads pay off with large pieces of work and about as
many threads as there are cores. With twice as many cores you get at best twice the speed. Usually less, because some
parts have to be done one after the other.

## Remember

- `pthread_create(&t, NULL, f, arg)` starts `f(arg)`. `pthread_join(t, NULL)` waits for its end.
- Between these two, nothing is known about the order.
- Two threads, the same memory, one of them writes, no order: a data race, and undefined behaviour.
- Give each thread its own struct with its input and its result. Put the results together after the join.
- Never pass the address of the loop variable.
