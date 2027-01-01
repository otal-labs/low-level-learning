# Many files

A program of three thousand lines in one file still works. But every change compiles all of it again, every name can be
used everywhere, and two people cannot work on it without getting in each other's way. So real programs are split. C has
a simple way to do that, and it only makes sense once you know what happens between your text and the finished program.

## Each file is compiled alone

```
main.c   ──  compiler  ──▶  main.o   ──┐
                                       ├──  linker  ──▶  app
stock.c  ──  compiler  ──▶  stock.o  ──┘
```

The compiler takes one `.c` file, with the headers pasted into it, and makes an **object file**. While it works on
`main.c`, it does not know that `stock.c` exists. If `main.c` calls a function that is not there, the compiler leaves a
note: "address of `stock_add` goes here". At the end the **linker** collects all object files and fills in the
addresses.

In a terminal, you can do the steps one by one:

```
gcc -c main.c
gcc -c stock.c
gcc main.o stock.o -o app
```

`-c` means "compile, do not link". If you change `stock.c`, only the second and third line have to run again.

## Declaration and definition

How can the compiler accept a call to a function it cannot see? You promise it that the function exists, and what it
looks like. That promise is a **declaration**. The function itself, with its body, is the **definition**.

```c
int stock_add(int count);        // declaration: a promise

int stock_add(int count) {       // definition: the thing itself
    total += count;
    return total;
}
```

You may repeat a declaration as often as you like. There must be exactly one definition in the whole program. Break the
promise and see who notices:

```c fails
#include <stdio.h>

int stock_add(int count);

int main(void) {
    printf("%d\n", stock_add(5));
    return 0;
}
```

```
main.c:6:(.text+0xe): undefined reference to `stock_add'
collect2: error: ld returned 1 exit status
```

There is no line with `error:` and a place, because this message does not come from the compiler. It was satisfied. `ld`
is the linker, and it looked in every object file for `stock_add` and found nothing. When you read `undefined
reference`, do not search for a typing error in the syntax. Ask: which file defines this, and was that file part of the
build? Is the name spelled the same in both places?

## Headers carry the promises

`main.c` needs the declarations of what `stock.c` offers. You do not type them again in each file. They go into a
header, and both sides include it. Here are three files:

```c
// stock.h
#ifndef STOCK_H
#define STOCK_H

// Adds count pieces and returns how many there are now.
int stock_add(int count);

#endif
```

```c
// stock.c
#include "stock.h"

static int total = 0;

int stock_add(int count) {
    total += count;
    return total;
}
```

```c
// main.c
#include <stdio.h>
#include "stock.h"

int main(void) {
    printf("%d\n", stock_add(5));
    return 0;
}
```

Why does `stock.c` include its own header? It would work without. But this way the compiler sees the promise and the
definition together. If you change a parameter in one place and forget the other, you get an error at once:

```c fails
int stock_add(int count);

int stock_add(int count, int weight) {
    return count * weight;
}

int main(void) {
    return stock_add(0, 0);
}
```

```
main.c:3:5: error: conflicting types for 'stock_add'; have 'int(int,  int)'
```

Without the include, each file would be correct for itself. The program would link, and `main` would call the function
with the wrong number of arguments. The linker compares only names.

A header is for others to read. So put in it what others need, declarations, structs and a comment for each function,
and nothing else.

## One definition

What goes wrong if you put a definition into a header? Each `.c` file that includes it gets a copy, and compiles it.
Then two object files both contain `stock_add`, and the linker does not know which one you mean. This is what it says
when `main.c` and `stock.c` both include a header with a function body:

```
/usr/bin/ld: stock.o: in function `stock_add':
stock.c:(.text+0x0): multiple definition of `stock_add'; main.o:main.c:(.text+0x0): first defined here
```

It names the two files that were compiled, not the header where the text really stands. The guard does not help here. It
works inside one file, and these are two. Function bodies belong in `.c` files. The exceptions are `static` functions,
which come next.

## Private to a file

`static` in front of a function or a global variable means that its name is known only in this file. The linker never
sees it.

```c run
#include <stdio.h>

// Only this file can use these two.
static int total = 0;

static int is_sensible(int count) {
    return count > -1000 && count < 1000;
}

int stock_add(int count) {
    if (is_sensible(count)) {
        total += count;
    }
    return total;
}

int main(void) {
    printf("%d\n", stock_add(5));
    printf("%d\n", stock_add(70000));
    printf("%d\n", stock_add(2));
    return 0;
}
```

```output
5
5
7
```

This is how C keeps things private. Nobody outside of `stock.c` can change `total` behind your back, and another file
can have an `is_sensible` of its own. Make every function `static` unless the header offers it.

(Inside a function, `static` means something else, as you have seen: the variable lives as long as the program. The word
was used twice.)

## Sharing a variable

Sometimes several files need the same global variable. The header must not define it, for the reason above. `extern`
makes a declaration out of it:

```c run
#include <stdio.h>

extern int verbose;     // in the header: it exists somewhere

int main(void) {
    printf("verbose is %d\n", verbose);
    return 0;
}

int verbose = 1;        // in exactly one .c file: here it is
```

```output
verbose is 1
```

Use it rarely. A variable that every file can change is hard to follow, because the answer to "who changed this?" is
"anyone". A function that returns the value is nearly always better.

## Remember

- Every `.c` file is compiled alone. The linker joins the results by name.
- Declarations may be repeated. There is one definition in the whole program.
- `undefined reference`: promised, but nobody defines it, or its file is not in the build.
- `multiple definition`: a body or a variable stands in a header.
- Include a file's own header in it, and make everything `static` that the header does not offer.
