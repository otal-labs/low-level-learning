# The preprocessor

Every line that starts with `#` is an instruction to a tool that runs before the compiler. It is called the
**preprocessor**, and it knows nothing about C. It copies text, replaces text and leaves out text. That is all, and most
of the surprises come from forgetting it.

## It pastes files

`#include <stdio.h>` means: put the whole text of the file `stdio.h` here. The compiler then sees one long text, as if
you had typed it. You can look at that text yourself, in a terminal:

```
gcc -E main.c
```

For a program of five lines you get several hundred. Yours are at the very end.

With `< >` the file is looked up where the compiler keeps the system's headers. With `" "` it is looked up beside your
own file first.

## It replaces words

`#define` gives a name to a piece of text. From there on, the preprocessor writes the text wherever it finds the name.
Such a name is a **macro**. By habit it is written in capitals, so that readers are warned.

```c run
#include <stdio.h>

#define SEATS 12

int main(void) {
    int taken[SEATS] = {0};
    taken[3] = 1;
    int free_seats = 0;
    for (int i = 0; i < SEATS; i++) {
        if (!taken[i]) {
            free_seats++;
        }
    }
    printf("%d of %d free\n", free_seats, SEATS);
    return 0;
}
```

```output
11 of 12 free
```

There is no variable `SEATS`. The compiler sees `int taken[12]`, `i < 12` and so on. Text between quotes is left alone,
so `"SEATS"` would stay as it is.

There is no `=` and no `;`. If you write `#define SEATS 12;`, the semicolon becomes part of the text, and you get `int
taken[12;]`.

## Macros with parameters

A macro can have parameters. It looks like a function and is still only text. Predict both lines.

```c run
#include <stdio.h>

#define DOUBLE(x) x + x

int main(void) {
    printf("%d\n", DOUBLE(5));
    printf("%d\n", 10 * DOUBLE(5));
    return 0;
}
```

```output
10
55
```

The second should have been 100. Do the replacement by hand, as the preprocessor does it: `10 * 5 + 5`. The
multiplication comes first, and the result is 55. The macro does not calculate anything. It pastes.

The repair is parentheses: around each parameter, and around the whole.

```c
#define DOUBLE(x) ((x) + (x))
```

Now it is `10 * ((5) + (5))`. The inner ones matter when somebody writes `DOUBLE(late ? 2 : 1)`. A `+` is done before
the `?`, and without them the first `+` would end up in the wrong half.

Parentheses do not help with the next trap. What should this print?

```c run
#include <stdio.h>

#define MAX(a, b) ((a) > (b) ? (a) : (b))

int next_ticket(void) {
    static int number = 0;
    number++;
    return number;
}

int main(void) {
    int biggest = MAX(next_ticket(), 0);
    printf("ticket %d\n", biggest);
    return 0;
}
```

```output
ticket 2
```

Two tickets were drawn. The text of `a` stands in the macro twice, and so the function is called twice: once for the
comparison, once for the result. A real function gets a value that was worked out once. So here is the rule for today's
C: **if a function can do it, write a function.** The compiler makes small functions as fast as macros.

## What only a macro can do

Some things a function cannot know, because they are about the text of the program.

```c run
#include <stdio.h>

#define SHOW(expression) \
    printf("line %d: %s = %d\n", __LINE__, #expression, (expression))

int main(void) {
    int width = 6;
    int height = 7;
    SHOW(width);
    SHOW(width * height);
    return 0;
}
```

```output
line 9: width = 6
line 10: width * height = 42
```

`#expression` turns the text of the parameter into a string. `__LINE__` is replaced by the number of the line, and
`__FILE__` by the name of the file. `assert` is built from exactly these pieces. That is how it can tell you what failed
and where.

## A macro of several lines

When a macro needs more than one instruction, an `if` without braces shows the trouble:

```c fails
#include <stdio.h>

#define WARN(text) { printf("warning: "); printf("%s\n", text); }

int main(void) {
    int load = 95;
    if (load > 90)
        WARN("almost full");
    else
        printf("fine\n");
    return 0;
}
```

```
main.c:9:5: error: 'else' without a previous 'if'
```

After the replacement there is `{ ... }` and then the `;` that you typed. That semicolon is an empty instruction of its
own. It ends the `if`, and the `else` has nothing to belong to. The usual answer looks odd the first time:

```c
#define WARN(text) \
    do { \
        printf("warning: "); \
        printf("%s\n", text); \
    } while (0)
```

A `do ... while (0)` runs once, and it is one single instruction that needs exactly the `;` you type after it. A
backslash at the end of a line continues the macro on the next. It must be the very last character.

## Leaving text out

`#if` and its relatives decide which text the compiler gets to see.

```c run
#include <stdio.h>

#ifdef VERBOSE
#define LOG(text) printf("log: %s\n", text)
#else
#define LOG(text) ((void)0)
#endif

int main(void) {
    LOG("starting");
    printf("done\n");
    return 0;
}
```

```output
done
```

`VERBOSE` was never defined, so the second `LOG` is used, and it does nothing. Compile with `gcc -DVERBOSE main.c`,
which is like a `#define` at the top of the file, and the message appears. Programs that run on several systems use the
same tool: `#ifdef __linux__` and so on. Remember that the text which was left out is not even checked for mistakes.

## Guards

If a header is pasted twice into the same file, everything in it is defined twice, and a `struct` must not be. It
happens quickly, because headers include other headers. So every header begins with a **guard**:

```c
#ifndef SEATS_H
#define SEATS_H

struct seat {
    int row;
    int number;
};

#endif
```

The first time, `SEATS_H` is unknown, so it gets defined and the text is used. The second time it is known, and
everything up to `#endif` is skipped. The name only has to be unique, so the name of the file is a good choice. Many
projects write `#pragma once` instead. That is not in the C standard, but nearly every compiler has it.

## Remember

- The preprocessor edits text. `gcc -E` shows the result.
- Put parentheses around each parameter and around the whole macro.
- A parameter that appears twice is worked out twice. Prefer a function.
- `#x` makes a string, `__LINE__` and `__FILE__` tell the place.
- `do { ... } while (0)` for macros with several instructions. A guard in every header.
