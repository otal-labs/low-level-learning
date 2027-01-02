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
the line is what you type. If `g++` is not found, `sudo apt install build-essential`, or on Arch `sudo pacman -S gcc make`, brings the compiler, the linker
and `make`.

<!-- mac: `xcode-select --install` brings them. `gcc` and `g++` are other names for Apple's compiler clang there, so its messages have other words than the ones shown here. -->
<!-- windows: press **Open the terminal** above, and everything is there. `gcc` and `g++` are other names for the compiler clang in it, so its messages have other words than the ones shown here, and a program is called `app.exe`. `./app` starts it all the same. -->

This lesson needs only the first stage. gdb, sanitizers, profiling and caches go well with the stage on memory. CMake,
lldb, "Testing larger code" and "Reading a codebase" use classes and headers, so do them after the stage C++ bridge.

Here is the program for this lesson. Make a folder and put two files into it.

```cpp
// main.cpp
#include <iostream>

double shelf_load(double kilos, int shelves);
double shelf_load(double kilos);

int main() {
    std::cout << shelf_load(90.0, 4) << " kg on each shelf\n";
    std::cout << shelf_load(90.0) << " kg on one\n";
}
```

```cpp
// load.cpp
#include <cmath>

namespace {
double round_up(double kilos) {
    return std::ceil(kilos * 2) / 2;
}
}

double shelf_load(double kilos, int shelves) {
    return round_up(kilos / shelves);
}

double shelf_load(double kilos) {
    return round_up(kilos);
}
```

`std::ceil` rounds up to a whole number, so a load is rounded up to the next half kilo. There are two functions called
`shelf_load`. C++ allows that when their parameters differ. And `namespace { }` without a name makes everything in it
private to this file.

## Four steps

```
main.cpp ─ 1 preprocess ─▶ text ─ 2 compile ─▶ main.s ─ 3 assemble ─▶ main.o ─┐
                                                                              ├─ 4 link ─▶ app
load.cpp ─ 1 ──────────────▶ ... ─ 2 ──────────▶ load.s ─ 3 ──────────▶ load.o ─┘
```

`g++` is really a manager that starts a tool for each step. It can stop after any of them.

**1. Preprocess**, `g++ -std=c++20 -E main.cpp`. All lines with `#` are carried out, and nothing else happens. Your
ten lines become about 43 thousand, because `<iostream>` includes many others. This is why C++ takes long to compile,
and why you include only what you need.

**2. Compile**, `g++ -S load.cpp`. The real translation, from C++ to the instructions of your processor, still as
text. All type errors and warnings come from this step.

**3. Assemble**, `g++ -std=c++20 -c main.cpp load.cpp`. The text becomes numbers. `-c` does the steps 1 to 3 and
stops. You now have two **object files**, `main.o` and `load.o`. Each was made without knowing that the other exists.

**4. Link**, `g++ main.o load.o -o app`. The linker joins them:

```
22.5 kg on each shelf
90 kg on one
```

## Ask the object files

How did the linker know which `shelf_load` was meant? An object file has a table of names, and `nm` prints it.

```
$ nm load.o
                 U ceil
000000000000007c T _Z10shelf_loadd
0000000000000045 T _Z10shelf_loaddi
0000000000000000 t _ZN12_GLOBAL__N_18round_upEd
```

Such a name is called a **symbol**. The linker is an old tool that compares names and knows nothing about types. So
the compiler puts the types into the name: `_Z10shelf_loaddi` is `shelf_load`, ten letters long, with a `d`ouble and
an `i`nt. This is called **name mangling**. With `-C`, `nm` turns the names back:

```
$ nm -C load.o
                 U ceil
000000000000007c T shelf_load(double)
0000000000000045 T shelf_load(double, int)
0000000000000000 t (anonymous namespace)::round_up(double)
```

The letter says what the file has to do with the name:

| Letter | Meaning |
| --- | --- |
| `T` | defined here, and everybody may use it |
| `t` | defined here, but private |
| `U` | used here, undefined. Somebody else must have it |
| `W` | defined here, and it may be defined in others too. More about that below |

Linking is now a simple game: **every `U` needs a `T` with exactly the same name**. None is an `undefined reference`.
Two are a `multiple definition`.

## Nearly the same is not the same

Predict what is wrong here before you run it.

```cpp fails
#include <iostream>

int parcels_waiting(int room);

int main() {
    std::cout << parcels_waiting(3) << "\n";
}

int parcels_waiting(long room) {
    return room > 2 ? 7 : 0;
}
```

```
main.cpp:6: undefined reference to `parcels_waiting(int)'
collect2: error: ld returned 1 exit status
```

The function is there. But it takes a `long`, and the promise says `int`, so these are two different functions with
two different symbols. The compiler believed the promise. `collect2` and `ld` are the names of the linker. When you
see them, the syntax is fine. Compare the types in the message, letter by letter, with the definition. This happens
most often when a function is changed in the `.cpp` file and not in the header.

## Code in headers

A function body in a header is copied into every file that includes it. Two files, two `T`s:

```
/usr/bin/ld: b.o: in function `area(int, int)':
b.cpp:(.text+0x0): multiple definition of `area(int, int)'; a.o:a.cpp:(.text+0x0): first defined here
```

Write `inline` in front of the function, and `nm` shows a `W` instead. `W` stands for weak. It tells the linker: there
may be several of these, they are all the same, keep one. In C++, `inline` means that and little else. Functions
defined inside of a class are `inline` without saying so.

Templates are the other way round. (They get a lesson of their own in Modern C++. A **template** is a function that
leaves a type open, here called `T`.) They **must** be in the header:

```cpp fails
template <typename T>
T larger(T a, T b);        // in the header

int main() {
    return larger(1, 2);
}
```

```
main.cpp:5: undefined reference to `int larger<int>(int, int)'
```

A template is a recipe. The compiler makes `larger<int>` only when it sees somebody use it, and at that moment it has
to see the body. If the body is in another `.cpp` file, nobody ever makes the function.

## Calling C

A library written in C has plain names, since a C compiler does not mangle. If you declare `int gate_code(void);` in
your C++ file, the compiler looks for `_Z9gate_codev`, and the library has `gate_code`. You have to say that it comes
from C:

```cpp
extern "C" int gate_code(void);
```

Headers of C libraries usually do this for you. If you get an `undefined reference` to a C function **with parameter
types in parentheses**, that line is missing.

## Libraries

A library is a collection of finished object files. `ar` packs one, and `-l` asks for one:

```
ar rcs libload.a load.o
g++ main.o -L. -lload -o app
```

`-lload` stands for the library `libload`, and `-L.` says "look in this folder too". The linker walks from left to
right and takes from a library only what somebody has asked for up to now. With `-lload` in front of `main.o` it takes
nothing, and you get an `undefined reference` although all is there. **Libraries go at the end.**

`libload.a` is a **static** library: its code is copied into your program. A **shared** library, like the C++ library
itself, stays outside and is looked up each time the program starts. So it can be missing on another computer,
although the build was fine. The message then begins with `error while loading shared libraries`, and `ldd app` lists
what the program looks for.

<!-- mac: `otool -L app` does the work of `ldd`. -->
<!-- windows: `objdump -p app.exe | grep "DLL Name"` does the work of `ldd`. -->

## Remember

- Preprocess, compile, assemble, link. `-E`, `-S` and `-c` stop after the first, second and third.
- `nm -C file.o`: `T` has it, `t` keeps it private, `U` needs it. The parameter types are part of the name.
- `undefined reference`: a file or library is not in the command, or the types differ.
- In a header: `inline` functions and templates with their bodies. Ordinary functions only as declarations.
- `extern "C"` for functions from C. Libraries at the end of the command.
