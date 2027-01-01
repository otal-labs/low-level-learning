# Ownership

You find this line in a library's header:

```c
char *user_name(struct user *u);
```

Do you have to `free` what it returns? If you do and should not, that is a double free. If you do not and should, that
is a leak. The compiler cannot tell you, because to C both are just an address. The answer is an agreement between
people, and this lesson is about making that agreement clear.

## One owner

For each piece of memory from `malloc`, decide who has the duty to `free` it. That part of the program is the **owner**.
Everybody else who has the address only **borrows** it: they may look at it, perhaps change it, but they neither free it
nor keep it for longer than the owner does.

With exactly one owner, there is exactly one `free`. No owner is a leak, and two owners are a double free. So most of
the bugs from the last lesson are really a question nobody answered.

Three things can happen to ownership in a function call. This program has all three.

```c run
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

struct sign {
    char *text;
};

// Borrows text. Only looks at it.
int count_spaces(const char *text) {
    int spaces = 0;
    for (const char *p = text; *p != '\0'; p++) {
        if (*p == ' ') {
            spaces++;
        }
    }
    return spaces;
}

// Returns a new string. The caller owns it and must free it. NULL when
// there is no memory.
char *with_border(const char *text) {
    size_t size = strlen(text) + 5;
    char *framed = malloc(size);
    if (framed != NULL) {
        snprintf(framed, size, "[ %s ]", text);
    }
    return framed;
}

// Takes text over. The sign frees it from now on.
void hang_up(struct sign *s, char *text) {
    free(s->text);
    s->text = text;
}

int main(void) {
    struct sign door = {NULL};
    char *text = with_border("Back at noon");
    if (text == NULL) {
        return 1;
    }
    printf("%d spaces\n", count_spaces(text));
    hang_up(&door, text);
    printf("%s\n", door.text);
    free(door.text);
    return 0;
}
```

```output
4 spaces
[ Back at noon ]
```

- `count_spaces` **borrows**. `main` owns the text before the call and after it.
- `with_border` **gives** ownership away. It makes something and hands it to the caller, with the duty to free it.
- `hang_up` **takes** ownership. After the call, `main` must not free `text`, because the sign will.

Follow the single piece of memory through the program. At every moment you can point at its owner: `with_border`, then
`main`, then `door`.

## How C code says it

There is no syntax for this, but there are habits that you will find almost everywhere.

**`const` means borrowed.** A function that takes `const char *` cannot be meant to free it. If a function returns
`const char *`, leave the result alone: it belongs to somebody else.

**Names come in pairs.** `cart_create` and `cart_destroy`, `open` and `close`. What came from the first goes back
through the second, and not through a plain `free`.

**A comment says the rest.** One line above the function: "The caller frees the result." It is the most useful comment
you can write in C. If you read the header from the beginning again, you see what it is missing.

## A struct that owns something

When a struct has a member it owns, copying the struct is a trap. Predict what this prints, and how it ends.

```c crash
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

struct badge {
    char *name;
};

int main(void) {
    struct badge mine = {strdup("Noor")};
    struct badge spare = mine;
    if (mine.name == NULL) {
        return 1;
    }
    spare.name[0] = 'M';
    printf("%s\n", mine.name);
    free(mine.name);
    free(spare.name);
    return 0;
}
```

(`strdup` does what you have written by hand so far: `malloc` with `strlen + 1`, and `strcpy`. The caller frees the
result.)

It prints `Moor`. Then it stops:

```
ERROR: AddressSanitizer: attempting double-free on 0x… in thread T0:
  #1 0x… in main main.c:18
freed by thread T0 here:
  #1 0x… in main main.c:17
```

`spare = mine` copied the member `name`, and the member is an address. So there are two badges, but one text.

```memory
{"areas": [
  {"name": "frame of `main`", "cells": [{"label": "mine.name", "to": "heap"}, {"label": "spare.name", "to": "heap"}]},
  {"name": "heap", "array": ["'N'", "'o'", "'o'", "'r'", "'\\0'"]}
]}
```

Each struct now believes that it owns the text. This is a **shallow copy**. If both should have their own, you need a
**deep copy**, which copies what the pointer leads to:

```c
struct badge spare = {strdup(mine.name)};
```

## Give the struct its own functions

It gets safe when only a few functions touch the member, and every one of them keeps this rule: *`name` is either `NULL`
or a piece that this badge owns.*

```c run
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

// A badge owns its name. NULL means that it has none.
struct badge {
    char *name;
};

// Copies name. The caller keeps its own. Returns 0 when there is no memory.
int badge_rename(struct badge *b, const char *name) {
    char *copy = strdup(name);
    if (copy == NULL) {
        return 0;
    }
    free(b->name);
    b->name = copy;
    return 1;
}

void badge_clear(struct badge *b) {
    free(b->name);
    b->name = NULL;
}

int main(void) {
    struct badge b = {NULL};
    if (badge_rename(&b, "Noor") && badge_rename(&b, "Noor Aldin")) {
        printf("%s\n", b.name);
    }
    badge_clear(&b);
    badge_clear(&b);
    return 0;
}
```

```output
Noor Aldin
```

Look at the details, because each prevents a bug.

- `badge_rename` frees the old name. Without that, every new name leaks the one before.
- It makes the copy **before** it frees. So `badge_rename(&b, b.name)` works too, and if there is no memory, the badge
  still has its old name.
- `badge_clear` stores `NULL` afterwards, so the rule still holds, and a second call does nothing. `free(NULL)` is
  allowed.

## Remember

- For every `malloc`, know who frees it. Exactly one place, at every moment.
- A function borrows, gives or takes. Say which in a comment.
- `const char *` is borrowed. Never free it.
- Copying a struct copies its pointers and not what they lead to.
- Replace an owned member in this order: make the new one, free the old one, store.
