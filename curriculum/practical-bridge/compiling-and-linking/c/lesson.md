# Compiling and linking

You press Run, and text becomes a program. On your first day in a real codebase, that one step falls apart. A message
says `undefined reference`, the function it names is right there in front of you, and no change to the code helps. The
code is not the problem. The build is, and to repair it you have to know the four steps it is made of.

## A terminal

This track runs beside the stages, and leaves the Run button for a **terminal**: a window in which you type commands.
On Ubuntu, Ctrl+Alt+T opens one. You need very little:

| Command | Does |
| --- | --- |
| `mkdir shelves` | makes a folder |
| `cd shelves` | goes into it. `cd ..` goes back out |
| `ls` | lists the files that are here |
| `./app` | starts the program `app` from this folder |

Write the files with any text editor and save them in that folder. Where you see a `$` in front of a line, the rest of
the line is what you type. If `gcc` is not found, `sudo apt install build-essential`, or on Arch `sudo pacman -S gcc make`, brings the compiler, the linker
and `make`.

<!-- mac: `xcode-select --install` brings them. `gcc` and `g++` are other names for Apple's compiler clang there, so its messages have other words than the ones shown here. -->
<!-- windows: press **Open the terminal** above, and everything is there. `gcc` and `g++` are other names for the compiler clang in it, so its messages have other words than the ones shown here, and a program is called `app.exe`. `./app` starts it all the same. -->

This lesson needs only the first stage. The debuggers, sanitizers, profiling and caches go well with the stage on
memory. "Make", "Testing larger code" and "Reading a codebase" use headers and pointers to functions, so do them after
"Many files" and "Function pointers" in the stage C systems.

Here is the program for this lesson. Make a folder and put two files into it.

```c
// main.c
#include <stdio.h>

#define SHELVES 4

double shelf_load(double kilos, int shelves);

int main(void) {
    printf("%.1f kg on each shelf\n", shelf_load(90.0, SHELVES));
    return 0;
}
```

```c
// load.c
#include <math.h>

static double round_up(double kilos) {
    return ceil(kilos * 2) / 2;
}

double shelf_load(double kilos, int shelves) {
    return round_up(kilos / shelves);
}
```

`ceil` from `<math.h>` rounds up to a whole number. The load is rounded up to the next half kilo. `static` in front of
a function means: only this file may use it.

## Four steps

```
main.c ─ 1 preprocess ─▶ text ─ 2 compile ─▶ main.s ─ 3 assemble ─▶ main.o ─┐
                                                                            ├─ 4 link ─▶ app
load.c ─ 1 ──────────────▶ ... ─ 2 ──────────▶ load.s ─ 3 ──────────▶ load.o ─┘
```

`gcc` is really a manager that starts a tool for each step. It can stop after any of them, so you can look at what
lies between.

**1. Preprocess**, `gcc -E main.c`. All lines with `#` are carried out. Ten lines become more than 800, because
`stdio.h` was pasted in. At the end you find your own, slightly changed:

```c
int main(void) {
    printf("%.1f kg on each shelf\n", shelf_load(90.0, 4));
    return 0;
}
```

`SHELVES` is gone. No later step has ever heard of it. That is why an error message about a macro can look so strange.

**2. Compile**, `gcc -S -O1 load.c`. This is the real translation, from C to the instructions of your processor. The
result, `load.s`, is still text. Here are three of its lines, which divide the kilos by the shelves:

```
	cvtsi2sdl	%edi, %xmm0
	divsd	%xmm0, %xmm1
	addsd	%xmm1, %xmm1
```

You do not have to read this language. Know that it exists, and that each line is one tiny step: turn the int into a
double, divide, add the result to itself. The last one is your `* 2`. The compiler found something quicker. All type
errors and warnings come from this step.

**3. Assemble**, `gcc -c main.c load.c`. The text becomes numbers. `-c` does the steps 1 to 3 and stops. You now have
`main.o` and `load.o`, two **object files**.

**4. Link**, `gcc main.o load.o -o app`. The linker joins the pieces. Try it, and you get the first surprise:

```
/usr/bin/ld: load.o: in function `round_up':
load.c:(.text+0x25): undefined reference to `ceil'
collect2: error: ld returned 1 exit status
```

## Ask the object files

You included `math.h`, and still `ceil` is missing. Do not guess. An object file has a table of names, and `nm` prints
it. Which names do you expect for each file?

```
$ nm main.o
0000000000000000 T main
                 U printf
                 U shelf_load
$ nm load.o
                 U ceil
0000000000000000 t round_up
0000000000000045 T shelf_load
```

Such a name is called a **symbol**. The letter says what the file has to do with it:

| Letter | Meaning |
| --- | --- |
| `T` | defined here, and everybody may use it |
| `t` | defined here, but private. That is what `static` does |
| `D`, `B` | like `T`, for a variable outside of all functions |
| `U` | used here, undefined. Somebody else must have it |

Linking is now a simple game: **every `U` needs exactly one `T`**. None is an `undefined reference`. Two are a
`multiple definition`. `shelf_load` is a `U` in one file and a `T` in the other, so it fits. For `ceil` there is no
`T` at all.

## A header is not a library

`math.h` contains the declaration of `ceil`: a promise and no code. The code is in a **library**, a collection of
finished object files. The one with the mathematics is called `libm`, and you have to ask for it with `-lm`:

```
$ gcc main.o load.o -lm -o app
$ ./app
22.5 kg on each shelf
```

`-l` and a name `m` stand for the library `libm`. Why does `printf` work without that? It is in `libc`, and `gcc`
always adds this one by itself.

So there are two different mistakes, and they come from two different steps:

| What you forgot | Who complains | Message |
| --- | --- | --- |
| the header | the compiler, step 2 | `implicit declaration of function` |
| the library or the `.o` file | the linker, step 4 | `undefined reference to` |

Here is the second kind in one file. The compiler is content with it. Read who complains.

```c fails
#include <stdio.h>

int parcels_waiting(void);

int main(void) {
    printf("%d\n", parcels_waiting());
    return 0;
}
```

```
main.c:6:(.text+0x9): undefined reference to `parcels_waiting'
collect2: error: ld returned 1 exit status
```

`collect2` and `ld` are the names of the linker. When you see them, stop looking at the syntax and look at the list of
files and libraries in the command.

## The order matters

Now put the library first: `gcc -lm main.o load.o -o app`. The same `undefined reference to 'ceil'` is back, although
`-lm` is there.

The linker walks through the command once, from left to right. At a library, it takes only what somebody has asked for
**up to now**. When it met `-lm`, nobody had asked for anything. By the time `load.o` asks for `ceil`, the library is
behind it. The rule: first who needs something, then who has it. Libraries go at the end.

## A library of your own

`ar` packs object files into a library:

```
ar rcs libload.a load.o
gcc main.o -L. -lload -lm -o app
```

`libload.a` is no more than an archive with `load.o` in it. `-L.` says "look for libraries in this folder too". Of an
archive, the linker copies only those object files that are needed into your program. This is a **static** library.

The other kind is **shared**: its code stays outside. The program only notes the name of the file, and it is looked up
each time the program starts. `ldd` lists them:

```
$ ldd app
	linux-vdso.so.1 (0x…)
	libm.so.6 => /lib/x86_64-linux-gnu/libm.so.6 (0x…)
	libc.so.6 => /lib/x86_64-linux-gnu/libc.so.6 (0x…)
	/lib64/ld-linux-x86-64.so.2 (0x…)
```

All programs share one `libc.so.6`, so `app` has 16 kB. With everything inside, `gcc -static`, it has 785 kB. The
price of sharing is a third moment at which something can be missing. This message comes from a program that was built
without any error and then moved to another computer:

```
./app: error while loading shared libraries: libload.so: cannot open shared object file: No such file or directory
```

It is not a mistake in the code either. A file the program needs is not where the system looks for it.

<!-- mac: `otool -L app` does the work of `ldd`. Everything of the system stands in one line there, `libSystem.B.dylib`, and `-static` does not work. -->
<!-- windows: `objdump -p app.exe | grep "DLL Name"` does the work of `ldd`. -->

## Remember

- Preprocess, compile, assemble, link. `gcc -E`, `-S` and `-c` stop after the first, second and third.
- `nm file.o`: `T` has it, `t` keeps it private, `U` needs it. Every `U` needs exactly one `T`.
- A header has the promise, a library has the code. `undefined reference` is about the files and `-l` in the command.
- Libraries go at the end of the command, behind the files that use them.
- `ldd app` shows which shared libraries are looked up when the program starts.
