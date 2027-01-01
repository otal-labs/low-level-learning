# Mutexes

Giving every thread its own data is the best way, and sometimes it is not possible. Three ticket windows sell seats for
the same concert. There is one number of free seats, and all three have to change it. So they must not do it at the same
moment. They need a key to the room, and there is only one key. In a program, the key is called a **mutex**, short for
"mutual exclusion".

## One at a time

```c run
#include <pthread.h>
#include <stdio.h>

typedef struct {
    pthread_mutex_t lock;
    int free_seats;    // protected by lock
    int refused;       // protected by lock
} concert;

void sell(concert *c, int seats) {
    pthread_mutex_lock(&c->lock);
    if (seats <= c->free_seats) {
        c->free_seats -= seats;
    } else {
        c->refused++;
    }
    pthread_mutex_unlock(&c->lock);
}

void *ticket_window(void *arg) {
    for (int i = 0; i < 400; i++) {
        sell(arg, 1);
    }
    return NULL;
}

int main(void) {
    concert c = {.free_seats = 1000};
    pthread_mutex_init(&c.lock, NULL);
    pthread_t windows[3];
    for (int i = 0; i < 3; i++) {
        pthread_create(&windows[i], NULL, ticket_window, &c);
    }
    for (int i = 0; i < 3; i++) {
        pthread_join(windows[i], NULL);
    }
    printf("%d free, %d refused\n", c.free_seats, c.refused);
    pthread_mutex_destroy(&c.lock);
    return 0;
}
```

```output
0 free, 200 refused
```

`pthread_mutex_lock` takes the key. If another thread has it, the call waits until the key is back.
`pthread_mutex_unlock` gives it back. What stands between the two is called the **critical section**, and only one
thread at a time can be in it.

Which window sells which seat is different on each run. The total is not: 1200 tries, 1000 seats, 200 refused.

A mutex knows nothing about what it protects. The connection between `lock` and `free_seats` exists only in your head,
and in the comment. If one function changes `free_seats` without the lock, all the others lock for nothing. So write the
comment, keep the struct opaque, and let every function that offers something lock by itself.

## Too small is as bad as none

You might want to lock as little as possible. Look at this version. Each access is protected, and the thread sanitizer
finds no race. What can still go wrong?

```c
int seats_left(concert *c) {
    pthread_mutex_lock(&c->lock);
    int n = c->free_seats;
    pthread_mutex_unlock(&c->lock);
    return n;
}

void sell(concert *c, int seats) {
    if (seats <= seats_left(c)) {
        // here another thread can sell the last seat
        pthread_mutex_lock(&c->lock);
        c->free_seats -= seats;
        pthread_mutex_unlock(&c->lock);
    }
}
```

Two windows ask, both hear "one is left", and both sell it. The answer was out of date as soon as the lock was given
back. This is called **check, then act**, and the two belong into *one* critical section.

The rule: hold the lock from the moment you look until the moment you have changed everything that has to fit together.
An invariant such as "sold plus free is 1000" may be broken inside, for a moment. It has to be true again before you
unlock.

No tool finds this mistake for you. The sanitizer looks for memory without an order. Here there is an order, only a
wrong one.

## Every way out

What happens here with an odd number?

```c
int add_even(counter *c, int n) {
    pthread_mutex_lock(&c->lock);
    if (n % 2 != 0) {
        return -1;    // the key is still in your pocket
    }
    c->total += n;
    pthread_mutex_unlock(&c->lock);
    return 0;
}
```

The next one who calls `lock` waits for ever. C has no destructor to help you. So give every critical section one way
out, with `goto` if there are many errors, or do the checks before you lock.

A thread that locks the same mutex a second time waits for itself. That happens easily when one public function calls
another. Split off a `static` helper that expects the lock to be held already, and say so in its name: `sell_locked`.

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

```c crash mac=run
#include <pthread.h>

pthread_mutex_t shelf_a = PTHREAD_MUTEX_INITIALIZER;
pthread_mutex_t shelf_b = PTHREAD_MUTEX_INITIALIZER;

void *a_to_b(void *arg) {
    pthread_mutex_lock(&shelf_a);
    pthread_mutex_lock(&shelf_b);
    pthread_mutex_unlock(&shelf_b);
    pthread_mutex_unlock(&shelf_a);
    return arg;
}

void *b_to_a(void *arg) {
    pthread_mutex_lock(&shelf_b);
    pthread_mutex_lock(&shelf_a);
    pthread_mutex_unlock(&shelf_a);
    pthread_mutex_unlock(&shelf_b);
    return arg;
}

int main(void) {
    pthread_t t;
    pthread_create(&t, NULL, a_to_b, NULL);
    pthread_join(t, NULL);
    pthread_create(&t, NULL, b_to_a, NULL);
    pthread_join(t, NULL);
    return 0;
}
```

```
WARNING: ThreadSanitizer: lock-order-inversion (potential deadlock)
Cycle in lock order graph: M0 (0x…) => M1 (0x…) => M0
```

<!-- mac: this program ends without a report. Apple's sanitizer finds two threads at the same memory, but it does not remember the order of locks. -->

`M0 => M1 => M0`: somebody took the second while holding the first, and somebody did the opposite.
(`PTHREAD_MUTEX_INITIALIZER` is for mutexes that are global or `static`, instead of `pthread_mutex_init`.)

The cure is one rule for everybody: **always take locks in the same order**. If you need A and B, take A first, no
matter which way the goods move. For things in an array, take the one with the lower index first. Then there can be no
circle, because everyone who waits is waiting for something further up.

Better still, hold only one lock at a time. And never call a function you do not know, such as a callback, while you
hold one. Who knows what it locks.

## One big lock or many small ones?

Start with one mutex for one thing with its invariants. As long as the critical sections are short, a few lines and no
reading of files, threads rarely meet. Taking a free mutex costs very little. What is expensive is waiting. Only when
you have measured that threads wait for each other, divide the data, with a lock for each part. More locks mean more
orders, and more chances for a deadlock.

If all threads spend their time in the same critical section, they work one after the other, and you could have done
without them. The best critical section is still the one you do not need: let each thread add up its own part, and lock
once at the end.

## Remember

- Lock, look, change, unlock. Checking and changing belong into one critical section.
- Write next to the data which mutex protects it. All access goes through it, also reading.
- Unlock on every way out.
- With several mutexes: everybody takes them in the same order.
- Keep critical sections short, and call nothing unknown in them.
