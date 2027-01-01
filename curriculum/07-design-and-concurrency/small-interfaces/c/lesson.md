# Small interfaces

You know how to hide a struct behind functions. This lesson is about the harder question: *which* functions? Two modules
can both be split into tidy files, and one is a pleasure to use while the other makes every caller do its work. The
difference is how much you have to know before you can use it.

## A module that hides nothing

A phone keeps the numbers that were called last. Here is a header for that, written with the best intentions:

```c
struct history *history_create(void);
void history_grow_if_needed(struct history *h);
void history_shift_right(struct history *h);
void history_set_first(struct history *h, const char *number);
int  history_find(const struct history *h, const char *number);
void history_remove_at(struct history *h, int index);
int  history_count(const struct history *h);
```

The struct is hidden, and still nothing is. To add a number, a caller has to find it, remove it if it is there, make
room, shift, and then set the first. Five calls, in the right order. The rules of the module, *newest first* and *no
number twice*, are in no function of the module. They are in the heads of the callers, and there will be one who forgets
the second call.

Ask what the callers want to say. They want to say "this number was called":

```c run
#include <stdio.h>
#include <string.h>

// ---- history.h ----
// The numbers called last, newest first, each only once. Keeps up to 4.
typedef struct {
    char numbers[4][16];
    int count;
} history;

// Remembers that a number was called just now.
void history_called(history *h, const char *number);
// The number called so many calls ago, 0 for the last one. NULL if there is
// none.
const char *history_get(const history *h, int ago);

// ---- history.c ----
static int position(const history *h, const char *number) {
    int i = 0;
    while (i < h->count && strcmp(h->numbers[i], number) != 0) {
        i++;
    }
    return i;
}

void history_called(history *h, const char *number) {
    int from = position(h, number);
    if (from == h->count && h->count < 4) {
        h->count++;
    }
    if (from == 4) {
        from = 3;
    }
    memmove(h->numbers[1], h->numbers[0], from * sizeof h->numbers[0]);
    snprintf(h->numbers[0], sizeof h->numbers[0], "%s", number);
}

const char *history_get(const history *h, int ago) {
    return ago >= 0 && ago < h->count ? h->numbers[ago] : NULL;
}

// ---- main.c ----
int main(void) {
    history h = {0};
    history_called(&h, "555-01");
    history_called(&h, "555-02");
    history_called(&h, "555-01");
    for (int i = 0; history_get(&h, i) != NULL; i++) {
        printf("%s\n", history_get(&h, i));
    }
    return 0;
}
```

```output
555-01
555-02
```

Seven functions became two. All the work of the first version is still done, but on the inside, in one place. `position`
is `static`, and nobody else can see it. The caller has to know two sentences.

(`memmove` copies bytes, also when the old and the new place overlap. The struct is open here only so that the example
stays short.)

## Deep and shallow

Picture a module as a box. The top edge is what a user has to learn: functions, parameters, rules. The area is what it
does for them.

```
 shallow                          deep
┌──────────────────────────┐     ┌───────┐
│ create grow shift set... │     │called │
└──────────────────────────┘     │get    │
 much to learn, little done      │       │
                                 │       │
                                 └───────┘
                                  little to learn, much done
```

A good module is **deep**. Look at `fopen`, `fread`, `fclose`. Behind these three stand disks, buffers, permissions and
networks, and you got by with a page of explanation.

A function that only passes its parameters on to another one is as shallow as it can get. Each one adds something to
learn and saves nothing.

## What to hide: decisions

What belongs together in a module? Not "everything that happens first" and "everything that happens second". Put a
**decision** in each module: a thing that could have been done differently and may change one day. How is the history
stored? How many does it keep? What does the file look like? What counts as the same number?

Then test yourself: *if I change this decision, how many files do I have to open?* If the answer is one, the decision is
hidden. If the number 4 stands in the module and in the menu that draws the list, it has leaked.

Here is a leak that is easy to miss. The module is asked for the time of a call and returns text:

```c
const char *call_time(const call *c);    // "14:05"
```

Now each caller who wants to compare two times has to take the text apart, and so they all know the format. Return the
minutes since midnight. Turn them into text at the last moment, where they are shown.

## Names

A name is the shortest piece of documentation, and the only one that everybody reads. Some tests:

- Can you guess from the call what happens? `history_called(&h, number)` says what took place. `history_update(&h,
  number, 1)` says nothing.
- Is it hard to find a name? Then the function probably does two things. `check_and_store` is two functions.
- Does a yes or no parameter appear? `draw(menu, true, false)` cannot be read. Make two functions, or use an `enum`.
- A longer range needs a longer name. `i` is fine for three lines. A global function in a big program needs its module
  in front: `history_get`.

The unit is part of the name when the type does not say it: `timeout_ms`, `width_px`. A space probe was once lost
because one team sent its numbers in other units than the other team expected.

## The comment in the header

Write the comment of a function before its body. If you cannot say in one or two sentences what it does for the caller,
the function is not right yet, and at this moment it costs you nothing to change it.

Say what the signature cannot: what happens at the edges, what the unit is, who frees the result. Do not say how it is
done. "Searches the array from the front" is a decision you wanted to hide. "NULL if there is none" is something the
caller needs.

## One reason to change

A last test. Think about who could ask for a change. If the designer of the screen and the person who does the accounts
both make you edit the same function, it has two jobs. A function that works out a price *and* prints it changes when
the tax changes, and when somebody wants wider columns. Split it: one calculates and returns, the other prints. As a
present, you can now test the calculation without reading output.

Do not overdo it. Twenty modules with one tiny function each are as hard to understand as a single large one, because
now the difficulty is in how they fit together. Split when there are two decisions, not when there are forty lines.

## Remember

- A good module does much and asks its user to learn little.
- Put each decision that may change into one place. Count the files you would have to open.
- Let the interface say what the caller wants, not the steps you take.
- If a function is hard to name, it does two things.
- Write the comment first: what it does for the caller, the edges, the units, who frees.
