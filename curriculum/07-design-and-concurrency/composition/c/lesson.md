# Composition

An alarm clock rings. A second model blinks instead, for people who hear badly. A third repeats after five minutes. Then
somebody wants one that blinks *and* repeats. If each model is a copy of the first with a few changes, you soon have
eight of them, and every bug has to be corrected eight times. This lesson builds one alarm out of **parts**, and lets
you exchange a part without touching the rest.

## The part that varies

Look at the models. What is the same? They all wait for a time and then do something. What varies? The something. So
make that a part which is handed in. In C, a thing that can be done is a function pointer, together with a `void *` for
what the function needs to know:

```c run
#include <stdio.h>

typedef struct {
    void (*ring)(void *context, int minute);
    void *context;
} signal;

typedef struct {
    int at;
    int repeat_after;    // 0 for never
    signal signal;
} alarm;

void alarm_minute(alarm *a, int now) {
    if (now == a->at) {
        a->signal.ring(a->signal.context, now);
        if (a->repeat_after > 0) {
            a->at += a->repeat_after;
        }
    }
}

void beep(void *context, int minute) {
    const char *sound = context;
    printf("%d: %s\n", minute, sound);
}

typedef struct {
    int flashes;
} lamp;

void flash(void *context, int minute) {
    lamp *l = context;
    l->flashes++;
    printf("%d: flash number %d\n", minute, l->flashes);
}

int main(void) {
    lamp bedside = {0};
    alarm eggs = {.at = 3, .signal = {beep, "ping"}};
    alarm wake_up = {.at = 2, .repeat_after = 2,
        .signal = {flash, &bedside}};
    for (int now = 0; now < 6; now++) {
        alarm_minute(&eggs, now);
        alarm_minute(&wake_up, now);
    }
    return 0;
}
```

```output
2: flash number 1
3: ping
4: flash number 2
```

`alarm` has a `signal`. It does not know what kind, and does not ask. Blinking and repeating go together without anybody
having written a blinking and repeating alarm. A signal that sends a message needs one new function, and `alarm_minute`
stays as it is.

This is **composition**: a thing *has* parts, and its behaviour comes from them. Compare the numbers. Three signals and
two ways of repeating are five pieces that you write. As copied models they would be six, and with the next signal
eight.

The struct with a function pointer and a context is a small interface. You have seen its larger brother: a struct full
of function pointers, as the Linux kernel uses for files and devices.

## Hand it in

There is a second reason for handing parts in. Here is a function that nobody can test:

```c
const char *greeting(void) {
    time_t now = time(NULL);
    int hour = localtime(&now)->tm_hour;
    return hour < 12 ? "Good morning" : "Good day";
}
```

To see whether it is right at 11:59, you have to get up in the morning. The function has a dependency that its
declaration does not show: the clock in the wall. The same goes for a function that opens a certain file, or prints in
the middle of a calculation, or reads a global variable.

The cure is to turn the hidden thing into a parameter:

```c run
#include <stdio.h>

const char *greeting(int hour) {
    return hour < 12 ? "Good morning" : "Good day";
}

int main(void) {
    printf("%s, %s, %s\n", greeting(0), greeting(11), greeting(12));
    return 0;
}
```

```output
Good morning, Good morning, Good day
```

Often it is that simple: hand in the *value* and not the thing that delivers it. The one place that asks the real clock
is then in `main`, a single line with nothing in it that can go wrong.

When the function needs a fresh value again and again, hand in a function that delivers it. In the real program that is
the real clock. In a test, it is one that you control:

```c run
#include <stdio.h>

typedef struct {
    int (*now)(void *context);    // seconds
    void *context;
} clock_source;

// Counts how many steps fit into so many seconds.
int steps_within(clock_source clock, int seconds, void (*step)(void)) {
    int end = clock.now(clock.context) + seconds;
    int steps = 0;
    while (clock.now(clock.context) < end) {
        step();
        steps++;
    }
    return steps;
}

// A clock for tests: each look at it takes three seconds.
int slow_clock(void *context) {
    int *time = context;
    *time += 3;
    return *time;
}

void do_nothing(void) {}

int main(void) {
    int time = 100;
    clock_source clock = {slow_clock, &time};
    printf("%d steps\n", steps_within(clock, 10, do_nothing));
    return 0;
}
```

```output
3 steps
```

The test takes no time at all and gives the same answer every day. The next lesson is about such tests. People call this
**dependency injection**, a big name for a parameter.

## Parts around parts

A part may contain another one of the same kind. Say you want a signal that stays silent at night, whatever it does
otherwise:

```c run
#include <stdio.h>

typedef struct {
    void (*ring)(void *context, int minute);
    void *context;
} signal;

void beep(void *context, int minute) {
    printf("%d: %s\n", minute, (const char *)context);
}

typedef struct {
    int from;
    int to;
    signal inner;
} quiet_hours;

void ring_unless_quiet(void *context, int minute) {
    const quiet_hours *q = context;
    if (minute < q->from || minute >= q->to) {
        q->inner.ring(q->inner.context, minute);
    }
}

int main(void) {
    signal loud = {beep, "ping"};
    quiet_hours night = {.from = 10, .to = 20, .inner = loud};
    signal polite = {ring_unless_quiet, &night};
    for (int minute = 5; minute <= 25; minute += 10) {
        polite.ring(polite.context, minute);
    }
    return 0;
}
```

```output
5: ping
25: ping
```

`polite` looks like any other signal. Whoever uses it does not notice that there are two layers. You can put a third
around it. Small parts with the *same* interface can be plugged into each other in ways nobody planned.

## Who owns the parts?

A `context` is a pointer, so ask the usual question. In all the programs above, the parts are local variables in `main`,
and they live longer than the things that use them. The alarm only borrows them. That is the easiest arrangement, so
choose it if you can: make everything at the top, plug it together there, and let the inner parts know nothing about it.

If a function makes such a part and returns it, its context has to live on the heap, and somebody has to free it. Then a
third function pointer, `destroy`, joins the struct. The exercise solves it in another way: it takes the parts from an
array that `main` owns.

What if you forget the function pointer? It is `NULL`, and calling it ends the program:

```c crash
#include <stdio.h>

typedef struct {
    void (*ring)(void *context, int minute);
    void *context;
} signal;

int main(void) {
    signal nothing = {0};
    nothing.ring(nothing.context, 5);
    return 0;
}
```

```
ERROR: AddressSanitizer: SEGV on unknown address 0x… (pc 0x… bp 0x… sp 0x… T0)
```

Decide once what a missing part means. Either it is not allowed, and the function that builds the thing checks it, or
there is a part that does nothing, such as `do_nothing` above. That is better than an `if` at every place where the part
is used.

## When not to

Each exchangeable part makes the code a little harder to follow, because you cannot see from the call which function
runs. So do not make everything exchangeable in advance. Wait for the second kind. A clock, a file, a network and chance
itself are worth handing in from the beginning, because your tests are the second kind.

## Remember

- Find what varies and make it a part. The rest is written once.
- In C, such a part is a function pointer with a `void *context`.
- Hand in clocks, files and random numbers. A value is better than a function, if a value is enough.
- Parts with the same interface can wrap each other.
- Make the parts at the top, let them live longest, and let everybody else borrow them.
