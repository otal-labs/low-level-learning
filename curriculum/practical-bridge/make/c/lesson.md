# Make

A program with two files needs three commands to build, and you type them again after every change. With two hundred
files nobody types that. You could put all commands into a script, but the script would compile all two hundred
because of one changed comment. What you want is a tool that knows what depends on what. That is `make`.

Try it in a terminal, in a folder with these three files. `prices.h` is a header of your own. It holds what both `.c`
files have to know, and `#include` with quotes looks for it in the same folder. ("Many files" in the stage C systems
is about that.)

```c
// prices.h
#define STAMP 85

int stamps(int count);
```

```c
// prices.c
#include "prices.h"

int stamps(int count) {
    return count * STAMP;
}
```

```c
// main.c
#include <stdio.h>
#include "prices.h"

int main(void) {
    printf("3 stamps: %d cents\n", stamps(3));
    return 0;
}
```

## A rule

`make` reads a file with the name `Makefile`. It consists of rules:

```make
app: main.o prices.o
	gcc main.o prices.o -o app

main.o: main.c
	gcc -c main.c

prices.o: prices.c
	gcc -c prices.c
```

In front of the colon stands the **target**, the file that the rule makes. Behind it stand the **prerequisites**, the
files it is made from. Below, after a tab, is the command, called the **recipe**. Read the first rule as "`app` is
made from `main.o` and `prices.o`, like this".

Type `make`. Without a name, it makes the target of the first rule:

```
gcc -c main.c
gcc -c prices.c
gcc main.o prices.o -o app
```

You wrote the link command first and it ran last. A Makefile is not a script that runs from top to bottom. `make`
wants `app`, sees that it needs `main.o`, looks for a rule for that, and so on. It works backwards from the goal.

```
app ◀── main.o   ◀── main.c
    ◀── prices.o ◀── prices.c
```

## Only what is needed

Now type `make` again, then change something in `prices.c` and type it a third time. What will each of them do?

```
$ make
make: 'app' is up to date.
$ make
gcc -c prices.c
gcc main.o prices.o -o app
```

There is no magic, only one question for every rule: **does the target exist, and is it newer than all of its
prerequisites?** If so, there is nothing to do. `prices.c` was newer than `prices.o`, so that recipe ran. Then
`prices.o` was newer than `app`. `main.o` was left alone. `make` does not look into the files. It only compares the
times at which they were last written.

## The mistake that costs an afternoon

The price of a stamp goes up. You change 85 to 90 in `prices.h`, and build:

```
$ make
make: 'app' is up to date.
$ ./app
3 stamps: 255 cents
```

255 is 3 times 85. The program still has the old price, and `make` insists that all is well. It is right, according to
what you told it: no rule mentions `prices.h`. Think of a struct in a header, where one file is compiled with the old
layout and another with the new one. The program then crashes in a way that no debugger explains.

If an old result ever survives a change of your code, suspect this first. `make clean` and a full build hide the
problem. The repair is to name every header in the rule:

```make
main.o: main.c prices.h
	gcc -c main.c
```

You can ask `make` what it would do if a file had changed. `-n` prints the recipes without running them, and
`-W prices.h` means "act as if `prices.h` was new". With the repaired rules for both files:

```
$ make -n -W prices.h
gcc -c main.c
gcc -c prices.c
gcc main.o prices.o -o app
```

## Let the compiler write the list

Nobody keeps such lists right by hand. But the compiler reads every header anyway, so it can write them down. This is
the whole Makefile again, as you may find it in a real project:

```make
CC     = gcc
CFLAGS = -Wall -Wextra -g -MMD
OBJ    = main.o prices.o

app: $(OBJ)
	$(CC) $^ -o $@

%.o: %.c
	$(CC) $(CFLAGS) -c $< -o $@

-include $(OBJ:.o=.d)

.PHONY: clean
clean:
	rm -f app $(OBJ) $(OBJ:.o=.d)
```

Go through it piece by piece.

- `CC`, `CFLAGS` and `OBJ` are **variables**. `$(OBJ)` puts in the text. Now the flags stand in one place, and you can
  replace them from outside: `make CFLAGS=-O2`.
- `%.o: %.c` is a **pattern rule**. It stands for "any `.o` is made from the `.c` with the same name".
- In a recipe, three short variables stand for the parts of the rule: `$@` is the target, `$<` the first prerequisite,
  `$^` all of them. To remember them: `@` looks like the bull's eye of a target, `<` points to the left, to the first.
- `-MMD` tells GCC to write a file `prices.d` beside `prices.o`. It is a rule for `make`:

```
prices.o: prices.c prices.h
```

- `-include $(OBJ:.o=.d)` reads those rules. `$(OBJ:.o=.d)` is the list with `.d` instead of `.o`. The `-` in front
  means that it is no mistake if they do not exist yet, as in the first build.

The first time, no `.d` files are needed, because everything has to be compiled anyway. From the second time on they
are there, and always as fresh as the last compilation. Two details: if you add `-MMD` to an old project, run
`make clean` once, or the existing `.o` files never get their `.d`. And a changed flag is no changed file, so after
editing `CFLAGS` you have to clean as well.

## Targets that are not files

`clean` makes no file. You run it with `make clean`. But what if someone creates a file called `clean`? Then the
target exists, has no prerequisites, and:

```
make: 'clean' is up to date.
```

`.PHONY: clean` says that this is only a name for a job and never a file.

## What make complains about

```
Makefile:2: *** missing separator. Stop.
```

A recipe line starts with spaces instead of a tab. The editor here puts a real tab into a Makefile. Others may not.

```
make: *** No rule to make target 'price.o', needed by 'app'. Stop.
```

`price.o` does not exist, and no rule says how to get it. Usually the name is misspelled, here without the `s`.

When a recipe fails, `make` stops, because everything after it depends on it. With many files, `make -j8` runs up to
eight recipes at the same time. That only works when the prerequisites are right. A build that works with `make` and
fails with `make -j8` is missing one.

## Remember

- `target: prerequisites`, then a tab and the recipe. `make` starts from the first target and works backwards.
- A recipe runs if the target is missing or older than one of its prerequisites.
- A header that no rule mentions leads to old code in a new program. `-MMD` and `-include` solve that for good.
- `$@` target, `$<` first prerequisite, `$^` all of them. `%.o: %.c` covers every file.
- `make -n` shows what would run. `.PHONY` is for targets that are not files.
