# The stack

Here is a function that makes a label and returns it. It looks reasonable, and a lot of people write it once.

```c crash
#include <stdio.h>

char *shelf_label(int number) {
    char text[16];
    snprintf(text, sizeof text, "shelf-%02d", number);
    char *result = text;
    return result;
}

int main(void) {
    char *label = shelf_label(7);
    printf("%s\n", label);
    return 0;
}
```

(You know `snprintf` from the lesson on text: `printf` into an array of the given size. `%02d` asks for at least two
digits and fills up with a zero.)

The program is stopped in `printf`. To see why, you need to know where `text` was, and for how long.

## Every call gets a frame

When a function is called, it needs room for its parameters, its local variables, and a note about where to go on after
`return`. This room is called its **frame**. Frames lie on top of each other in a part of memory called the **stack**. A
call puts a frame on top. A return takes it away.

You have seen this stack before, when you drew the calls of a recursive function. Now look at it as memory:

```memory
{"steps": [
  {"title": "during `shelf_label(7)`", "areas": [
    {"name": "frame of `shelf_label`", "cells": [{"label": "number", "value": "7"}, {"label": "text", "value": "\"shelf-07\""}]},
    {"name": "frame of `main`", "below": true, "cells": [{"label": "label"}]}]},
  {"title": "after it returned", "areas": [
    {"name": "free for the next call", "cells": [{"label": "number", "value": "7", "bad": true}, {"label": "text", "value": "\"shelf-07\"", "bad": true}]},
    {"name": "frame of `main`", "below": true, "cells": [{"label": "label", "to": "text"}]}]}
]}
```

`text` lives in the frame of `shelf_label`. Its address is copied to `main`, correctly. But by the time `main` uses it,
the frame is gone, and with it `text`. The next call, here `printf`, builds its own frame in the same place.

The time from when a variable begins to exist until it ends is its **lifetime**. A local variable lives until the end of
the block `{ }` it was declared in. An address does not keep it alive. A pointer to something whose lifetime is over is
called **dangling**.

## Reading the report

```
ERROR: AddressSanitizer: stack-use-after-return on address 0x…
READ of size 9 at 0x… thread T0
Address 0x… is located in stack of thread T0 at offset 32 in frame
  #0 0x… in shelf_label main.c:3
  [32, 48) 'text' (line 4) <== Memory access at offset 32 is inside this variable
```

`stack-use-after-return` is the name of this mistake: something used memory of a stack frame after its function
returned. The report even names the variable that is gone, `text`, and the line that declared it.

What would happen without the sanitizer? Perhaps it prints `shelf-07`, because nothing has overwritten the bytes yet.
Perhaps it prints rubbish. It can be right on your computer for a year and break when you change something else. That is
what **undefined behaviour** means: C makes no promise at all about what the program does.

If you return the array directly, with `return text;`, GCC sees it at once and says `function returns address of local
variable`. In the program above, the detour through `result` was already enough to hide it at compile time. Do not rely
on the warning.

## A block is enough

A lifetime can end before the function does. Predict whether this one is caught.

```c crash
#include <stdio.h>

int main(void) {
    int *biggest = NULL;
    int seen[3] = {4, 9, 2};
    for (int i = 0; i < 3; i++) {
        int value = seen[i];
        if (biggest == NULL || value > *biggest) {
            biggest = &value;
        }
    }
    printf("%d\n", *biggest);
    return 0;
}
```

```
ERROR: AddressSanitizer: stack-use-after-scope on address 0x…
READ of size 4 at 0x… thread T0
  #0 0x… in main main.c:12
  [48, 52) 'value' (line 7) <== Memory access at offset 48 is inside this variable
```

`value` is declared inside the loop, so it lives for one turn of the loop. The next turn has a new `value`, in the same
place. After the loop there is none, and line 12 still goes there. `&seen[i]` would have been right, because `seen`
lives as long as `main`.

## How to do it right

There are two good ways, and you know both.

**Return the value itself.** A returned value is copied to the caller, so it does not matter that the original goes
away. That works for numbers and for structs, even for a struct with an array inside.

**Let the caller bring the room.** This is what C code does for text:

```c run
#include <stdio.h>

void shelf_label(char *out, size_t size, int number) {
    snprintf(out, size, "shelf-%02d", number);
}

int main(void) {
    char first[16];
    char second[16];
    shelf_label(first, sizeof first, 7);
    shelf_label(second, sizeof second, 12);
    printf("%s and %s\n", first, second);
    return 0;
}
```

```output
shelf-07 and shelf-12
```

`first` and `second` live in the frame of `main`, which is still there when `printf` runs. Handing an address **into** a
call is always fine: the caller's frame lies underneath and cannot go away before the call is over. The trouble is only
in the other direction. `size_t` is the type of sizes, the one `sizeof` gives you.

Now you can also read `fgets(line, sizeof line, stdin)` with new eyes. It has the same shape, for the same reason.

## What about static?

You may find advice to write `static char text[16];` in the first program. A `static` variable does not live in a frame.
There is one of it, and it lives as long as the program. The report goes away, and a new problem comes:

```c run
#include <stdio.h>

char *shelf_label(int number) {
    static char text[16];
    snprintf(text, sizeof text, "shelf-%02d", number);
    return text;
}

int main(void) {
    char *first = shelf_label(7);
    char *second = shelf_label(12);
    printf("%s and %s\n", first, second);
    return 0;
}
```

```output
shelf-12 and shelf-12
```

Both pointers hold the same address, because there is only one `text`. The second call wrote over the first label.

## The stack is small

On Linux, the stack usually has 8 megabytes. That is plenty for many frames of a few hundred bytes, but not for `int
samples[4000000];`, which needs 16 megabytes in a single frame. Such a program ends with `stack-overflow`, like
recursion without a base case. Large things, and things that must outlive the function that made them, belong somewhere
else. That is the heap, and it comes next.

## Remember

- Each call gets a frame on the stack for its local variables. Returning ends their lifetime.
- An address does not keep a variable alive. Never return the address of a local variable.
- Return a value, or fill room that the caller brings.
- Handing the address of a local into a call is fine.
- `stack-use-after-return` and `stack-use-after-scope` name the variable that is already gone.
