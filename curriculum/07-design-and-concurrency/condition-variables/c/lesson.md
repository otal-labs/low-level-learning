# Condition variables

One thread reads orders, and others carry them out. When there is no order, what should the others do? A mutex keeps
them from disturbing each other, but it cannot say "wake me when something is there". They could look again and again,
and keep a processor core busy with nothing. A **condition variable** lets a thread sleep until another one tells it
that something has changed.

## Looking all the time

This is the first idea that everybody has:

```c crash
#include <pthread.h>
#include <stdio.h>

int plates = 0;
int ready = 0;

void *guest(void *arg) {
    while (!ready) {
        // wait for dinner
    }
    printf("eating from %d plates\n", plates);
    return arg;
}

int main(void) {
    pthread_t t;
    pthread_create(&t, NULL, guest, NULL);
    plates = 2;
    ready = 1;
    pthread_join(t, NULL);
    return 0;
}
```

```
WARNING: ThreadSanitizer: data race
```

It is a data race, so it is wrong. It may even wait for ever: the compiler sees a loop that never changes `ready`, so it
may read it once and never again. With a mutex around each look it would be correct, and it would still turn at full
speed.

## Sleep until told

```c run
#include <pthread.h>
#include <stdbool.h>
#include <stdio.h>

typedef struct {
    pthread_mutex_t lock;
    pthread_cond_t changed;
    bool ready;    // protected by lock
} kitchen;

void *guest(void *arg) {
    kitchen *k = arg;
    pthread_mutex_lock(&k->lock);
    while (!k->ready) {
        pthread_cond_wait(&k->changed, &k->lock);
    }
    pthread_mutex_unlock(&k->lock);
    puts("eating");
    return NULL;
}

int main(void) {
    kitchen k = {.ready = false};
    pthread_mutex_init(&k.lock, NULL);
    pthread_cond_init(&k.changed, NULL);
    pthread_t t;
    if (pthread_create(&t, NULL, guest, &k) != 0) {
        return 1;
    }

    pthread_mutex_lock(&k.lock);
    k.ready = true;
    pthread_mutex_unlock(&k.lock);
    pthread_cond_signal(&k.changed);

    pthread_join(t, NULL);
    pthread_cond_destroy(&k.changed);
    pthread_mutex_destroy(&k.lock);
    return 0;
}
```

```output
eating
```

Three things belong together: a **condition** in ordinary variables (`ready`), the **mutex** that protects it, and the
**condition variable** for sleeping and waking.

`pthread_cond_wait` does something remarkable. It gives the mutex back *and* goes to sleep, in one step. When it is
woken, it takes the mutex again before it returns. So the condition can be changed while you sleep, and is protected
again when you look at it.

Why must it be one step? Imagine the guest unlocks first and falls asleep afterwards. In the gap between, the kitchen
sets `ready` and signals. Nobody is asleep yet, so nobody hears it. Then the guest goes to sleep, for ever. A signal is
not stored. If nobody is waiting, it is gone. That is called a **lost wakeup**, and it is why `wait` wants the mutex,
and why `ready` has to be changed with the mutex held.

## Why while and not if

The loop around `wait` looks superfluous. You were woken, so it must be ready? There are two reasons why not.

First, somebody may have been faster. Two threads wait for an order. One order comes, and one of the two is woken.
Before it gets the mutex, a third thread comes by and takes the order. When the woken one looks, there is nothing.

Second, the system is allowed to wake a thread for no reason at all. This is called a **spurious wakeup**. It is rare,
and it makes the systems underneath simpler.

So being woken does not mean "it is true". It means "**look again**". Always write

```c
while (!condition) {
    pthread_cond_wait(&changed, &lock);
}
```

and you never have to think about either of the two.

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

```c run
#include <pthread.h>
#include <stdio.h>

enum { SIZE = 2 };

typedef struct {
    pthread_mutex_t lock;
    pthread_cond_t not_empty;
    pthread_cond_t not_full;
    int items[SIZE];
    int first;
    int count;
} queue;

void push(queue *q, int item) {
    pthread_mutex_lock(&q->lock);
    while (q->count == SIZE) {
        pthread_cond_wait(&q->not_full, &q->lock);
    }
    q->items[(q->first + q->count) % SIZE] = item;
    q->count++;
    pthread_cond_signal(&q->not_empty);
    pthread_mutex_unlock(&q->lock);
}

int pop(queue *q) {
    pthread_mutex_lock(&q->lock);
    while (q->count == 0) {
        pthread_cond_wait(&q->not_empty, &q->lock);
    }
    int item = q->items[q->first];
    q->first = (q->first + 1) % SIZE;
    q->count--;
    pthread_cond_signal(&q->not_full);
    pthread_mutex_unlock(&q->lock);
    return item;
}

void *reader(void *arg) {
    for (int i = 1; i <= 6; i++) {
        push(arg, i * 10);
    }
    return NULL;
}

int main(void) {
    queue q = {.first = 0};
    pthread_mutex_init(&q.lock, NULL);
    pthread_cond_init(&q.not_empty, NULL);
    pthread_cond_init(&q.not_full, NULL);
    pthread_t t;
    if (pthread_create(&t, NULL, reader, &q) != 0) {
        return 1;
    }
    for (int i = 0; i < 6; i++) {
        printf("%d ", pop(&q));
    }
    printf("\n");
    pthread_join(t, NULL);
    pthread_cond_destroy(&q.not_full);
    pthread_cond_destroy(&q.not_empty);
    pthread_mutex_destroy(&q.lock);
    return 0;
}
```

```output
10 20 30 40 50 60 
```

It is the ring buffer from stage 2, with a guard at each end. With one reader and one taker, the order is kept, whatever
the timing.

`pthread_cond_signal` wakes one waiting thread, and `pthread_cond_broadcast` all of them. One new item is enough for one
worker, so `signal` fits here. When something happens that concerns everybody, use `broadcast`. If you are not sure,
`broadcast` is always correct. It may only wake some for nothing.

## How does it end?

In the example, `main` knew that six items would come. Workers do not usually know that. They sleep in `pop` and wait
for an order that never comes, and the join waits for them, for ever. The end has to be a part of the condition. Give
the queue a member `closed`:

- `close` sets it, with the mutex held, and wakes **everybody**.
- `pop` waits `while (count == 0 && !closed)`. If it comes out and there is still nothing in the queue, it returns "no
  more".
- What is still in the queue when it is closed will be worked on. So `pop` looks for items first, and then asks whether
  it is closed.

This is the exercise.

## When a program stands still

A program that hangs shows no message. Ask it: start it in `gdb`, or attach with `gdb -p`, and let it print where every
thread stands, with `thread apply all bt`. If all of them are in `pthread_cond_wait`, somebody forgot a signal, or the
closing. If they are in `pthread_mutex_lock`, it is a deadlock.

## Remember

- A condition variable always comes with a mutex and a condition in ordinary variables.
- `while (!condition) pthread_cond_wait(&changed, &lock);` and never `if`.
- `wait` gives the mutex back while it sleeps, and has it again when it returns.
- Change the condition with the mutex held. Then `signal` for one, or `broadcast` for all.
- Think about the end: closing has to wake everybody.
