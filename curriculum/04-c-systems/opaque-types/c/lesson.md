# Opaque types

You have worked with `FILE *` and never wondered what is in a `FILE`. That is intended. The authors of the library can
change its members tomorrow, and your program still compiles. They could do that because you never had the chance to
depend on them. When you write a part that others use, or that you will use yourself in half a year, you want the same
freedom.

## The problem with an open struct

Suppose a header shows everything:

```c
struct timer {
    int minutes;
    int seconds;
};
```

Everyone can write `t.seconds = 95;`, and somebody will. Your own functions count on `seconds` being below 60, and from
then on they give wrong answers, far away from the line that broke the rule. And if you later want to store only one
number of seconds, you have to find and change every program that uses `t.minutes`.

A rule that the members always obey is called an **invariant**. "Seconds are between 0 and 59" is one. "`count` is never
larger than `capacity`" was one in the growing array. An invariant is only worth something if nobody can break it from
outside.

## A struct without its members

C lets you name a struct without saying what is in it:

```c
struct timer;
```

This is an **incomplete type**. The compiler knows that there is such a struct, and not how large it is. What can you do
with it? Try to make one.

```c fails
struct timer;

int main(void) {
    struct timer t;
    return 0;
}
```

```
main.c:4:18: error: storage size of 't' isn't known
```

The size is unknown, so there can be no variable of it. You cannot reach a member either. But a **pointer** to it is
fine, because the address of a struct takes the same room, whatever is in the struct. That is all you need. Others hold
the address, and only you know what is there.

## The header and the source

Here is the timer as an **opaque type**. This is what others see:

```c
// timer.h
#ifndef TIMER_H
#define TIMER_H

typedef struct timer timer;

// Makes a timer that shows 0:00. The caller ends it with timer_destroy.
// NULL when there is no memory.
timer *timer_create(void);
void timer_destroy(timer *t);

// Moves the timer forward. Negative numbers are ignored.
void timer_add(timer *t, int seconds);

int timer_minutes(const timer *t);
int timer_seconds(const timer *t);

#endif
```

`typedef struct timer timer;` gives the type a short name, so that you can write `timer *` instead of `struct timer *`.

And here is all of it in one file, so that you can run it. In a real program, the middle part would be `timer.c`, and
the last part another file.

```c run
#include <stdio.h>
#include <stdlib.h>

// ---- timer.h ----
typedef struct timer timer;
timer *timer_create(void);
void timer_destroy(timer *t);
void timer_add(timer *t, int seconds);
int timer_minutes(const timer *t);
int timer_seconds(const timer *t);

// ---- timer.c ----
struct timer {
    int total;    // in seconds, never negative
};

timer *timer_create(void) {
    return calloc(1, sizeof(timer));
}

void timer_destroy(timer *t) {
    free(t);
}

void timer_add(timer *t, int seconds) {
    if (seconds > 0) {
        t->total += seconds;
    }
}

int timer_minutes(const timer *t) {
    return t->total / 60;
}

int timer_seconds(const timer *t) {
    return t->total % 60;
}

// ---- main.c ----
int main(void) {
    timer *tea = timer_create();
    if (tea == NULL) {
        return 1;
    }
    timer_add(tea, 95);
    timer_add(tea, -20);
    timer_add(tea, 100);
    printf("%d:%02d\n", timer_minutes(tea), timer_seconds(tea));
    timer_destroy(tea);
    return 0;
}
```

```output
3:15
```

The struct itself is defined in `timer.c`. It holds one number and not two. Nobody who uses the timer can tell. It could
change back tomorrow, and no other file would have to be touched. If you compile `timer.c` again and link, that is
enough.

What happens when somebody tries to look inside anyway? They only have the header:

```c fails
#include <stdio.h>

typedef struct timer timer;
timer *timer_create(void);

int main(void) {
    timer *tea = timer_create();
    tea->total = -5;
    return 0;
}
```

```
main.c:8:8: error: invalid use of incomplete typedef 'timer'
```

The mistake does not get as far as running. That is the whole point: the rule "the total is never negative" is kept by
five functions in one file, and you can read all five in a minute to convince yourself.

## Create and destroy

The caller cannot make the struct, so the module has to. That gives the usual pair:

- `timer_create` asks for the memory and puts the thing into a valid state. There is never a half finished timer.
- `timer_destroy` gives back everything the timer owns, and then the timer itself. The caller cannot do this with
  `free`, because they cannot know what else there is to free.

It is polite to let `destroy` accept `NULL` and do nothing, as `free` does. Then the code that cleans up needs no `if`.

When the struct owns more pieces, `create` can fail in the middle. Then it has to give back what it already has:

```c
log *log_create(size_t capacity) {
    log *l = malloc(sizeof *l);
    if (l == NULL) {
        return NULL;
    }
    l->entries = malloc(capacity * sizeof *l->entries);
    if (l->entries == NULL) {
        free(l);
        return NULL;
    }
    l->count = 0;
    l->capacity = capacity;
    return l;
}
```

## Choosing the functions

The header is a promise, and every function in it is one that you will have to keep. Some advice that lasts:

- Begin each name with the name of the type. C has no other way to keep your `add` and somebody else's `add` apart.
- Hand the object over as the first parameter, `const` when the function only looks.
- Offer what people want to **do**, not what is inside. `timer_set_total` would give away the secret, and with it the
  freedom to change it.
- Say in a comment what the names cannot: who frees, what happens with bad values, what `NULL` means.

## What it costs

Every opaque object lives on the heap, since only the module knows its size. And reading a member is a function call.
For a timer or a file nobody notices. For ten million points in space you would, and a small struct with two numbers has
no secret worth keeping. Hide things that have an invariant, or that you may want to change. Leave plain data plain.

## Remember

- `struct timer;` names a struct without showing it. Others can only hold pointers to it.
- The header has the name and the functions. The struct is defined in the `.c` file.
- `create` returns a valid object or `NULL`. `destroy` gives back everything it owns.
- Only the functions in one file can break the invariant, so only those have to be right.
- Do not hide simple data.
