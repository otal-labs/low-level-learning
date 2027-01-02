# CMake

A Makefile is full of commands for one compiler on one kind of computer. A colleague on Windows has another compiler
with other flags. A library you use lies in a different folder on every machine. **CMake** goes one step up. You
describe *what* there is, a library, a program, what uses what, and CMake works out the commands. Nearly every C++
project you will meet is built with it. On Ubuntu you get it with `sudo apt install cmake`, and on Arch with `sudo pacman -S cmake`. You should have met
headers of your own before, in "Namespaces and headers".

<!-- mac: `brew install cmake` brings it, with [Homebrew](https://brew.sh). -->
<!-- windows: it came with the app. Press **Open the terminal** above. -->

## Two steps, two folders

Make a folder with a file `main.cpp` that prints something, and beside it a file with the exact name `CMakeLists.txt`:

```cmake
cmake_minimum_required(VERSION 3.20)
project(workshop LANGUAGES CXX)

add_executable(app main.cpp)
```

`CXX` is CMake's word for C++. `add_executable` says: there is a program `app`, made from `main.cpp`. A thing that is
built is called a **target**, as in Make. Now type:

```
cmake -S . -B build
cmake --build build
```

The first line **configures**. It reads `CMakeLists.txt` in the source folder (`-S .`), looks for your compiler, and
writes a Makefile into the folder `build` (`-B build`). The second line **builds**: it starts `make` in there, or
whatever tool was chosen. Your program is `build/app`.

```
CMakeLists.txt ── configure ──▶ build/Makefile ── build ──▶ build/app
```

Everything that is made lies in `build`, and your own folder stays clean. If something is strange, delete `build` and
start again. You cannot lose anything. `build` does not belong in git.

Afterwards you only need the second line. If you change `CMakeLists.txt`, it configures again by itself. It also keeps
track of the headers for you.

## A library with its headers

Real projects are made of parts. Suppose the sizes of rings are calculated in a part of their own:

```
CMakeLists.txt
main.cpp                      #include "ring/ring.h"
ring/include/ring/ring.h
ring/src/ring.cpp             #include "ring/ring.h"
```

Every part becomes a library target:

```cmake
add_library(ring ring/src/ring.cpp)

add_executable(app main.cpp)
```

Build it, and it fails:

```
ring/src/ring.cpp:1:10: fatal error: ring/ring.h: No such file or directory
```

The compiler looks for headers beside the file and in the system. Nobody told it about `ring/include`. So you say it,
and since `ring` is a target, you say it to the target:

```cmake
target_include_directories(ring PRIVATE ring/include)
target_link_libraries(app PRIVATE ring)
```

The second line says that `app` uses `ring`. Now `ring` builds. And then:

```
[ 50%] Built target ring
[ 75%] Building CXX object CMakeFiles/app.dir/main.cpp.o
main.cpp:2:10: fatal error: ring/ring.h: No such file or directory
```

The same message for another file. `main.cpp` includes that header too, but the folder was `PRIVATE` to `ring`.

## PRIVATE and PUBLIC

This is the idea that CMake is built around, so take a moment for it. Everything you say about a target answers two
questions: do I need this to build **myself**? And does everybody who **uses me** need it too?

| Word | For the target itself | For those who link to it |
| --- | --- | --- |
| `PRIVATE` | yes | no |
| `PUBLIC` | yes | yes |
| `INTERFACE` | no | yes |

The header `ring.h` is what the library offers, so its folder is `PUBLIC`:

```cmake
target_include_directories(ring PUBLIC ring/include)
```

Now it builds. `target_link_libraries(app PRIVATE ring)` did more than link. It gave `app` everything that is public
in `ring`. If tomorrow `ring` moves its headers, you change one line, and all fifty users follow.

What should be private? A folder with internal headers, a warning flag, a library that is used only in the `.cpp`
files. A good test: does it show up in my header? If not, `PRIVATE`. When too much is public, every program slowly
gets the flags and folders of all others, and in the end nobody dares to remove anything.

`INTERFACE` is for libraries that have only headers. They have nothing to build themselves.

Here is the same idea in three lines, for a macro. `target_compile_definitions` puts a `#define` into the compiler's
command:

```cmake
target_compile_definitions(ring PRIVATE RING_LOG=1)      # only ring.cpp
target_compile_definitions(ring PUBLIC RING_MAX_SIZE=70)  # app as well
target_compile_definitions(app PRIVATE APP_VERSION="${PROJECT_VERSION}")
```

`${NAME}` is the value of a variable. `PROJECT_VERSION` has one if you write
`project(workshop VERSION 1.4 LANGUAGES CXX)`.

## Which C++

GCC 13 uses C++17 if you do not ask for anything else. Say what you need:

```cmake
target_compile_features(ring PUBLIC cxx_std_20)
```

It means "at least C++20". `PUBLIC` is right if the header uses something of C++20. In many projects you find
`set(CMAKE_CXX_STANDARD 20)` near the top instead. That is for all targets that come after it.

## Build types

How should the compiler translate? For finding bugs or for speed? That is not part of the description. It is a choice
for each build folder:

```
cmake -S . -B build-debug   -DCMAKE_BUILD_TYPE=Debug
cmake -S . -B build-release -DCMAKE_BUILD_TYPE=Release
```

`-DNAME=VALUE` sets a variable from outside. This is what the compiler gets:

| Type | Flags of GCC | For |
| --- | --- | --- |
| none | nothing | nobody. It is slow and has no line numbers |
| `Debug` | `-g` | working on it |
| `Release` | `-O3 -DNDEBUG` | the people who use it |
| `RelWithDebInfo` | `-O2 -g -DNDEBUG` | measuring speed |

The first row is the usual mistake. If you say nothing, you get no optimisation, and a program that is several times
slower than it could be. And look at `NDEBUG`: with it, every `assert` disappears. So an assertion can stop your debug
build and be silent in the release build.

Both folders can live side by side. To see the real commands, use `cmake --build build --verbose`. That is the first
thing to do when a flag seems to have no effect.

## What it complains about

Look at which step is speaking. An error that begins with `CMake Error at` comes from configuring, and is about your
`CMakeLists.txt`:

```
CMake Error at CMakeLists.txt:12 (add_exe):
  Unknown CMake command "add_exe".
```

Everything else comes from the compiler or the linker. This one has fooled many people:

```
/usr/bin/ld: cannot find -lrng: No such file or directory
```

You wrote `target_link_libraries(app PRIVATE rng)`. There is no target `rng`, but CMake did not object. It thought
that you mean a library of the system, and passed the name on to the linker. So "cannot find -l…" with a name of your
own is a misspelled target.

## Remember

- `cmake -S . -B build` configures, `cmake --build build` builds. Everything made is in `build`, and you may delete
  it.
- Say things about targets: `add_library`, `add_executable`, `target_include_directories`, `target_link_libraries`.
- `PRIVATE`: only I need it. `PUBLIC`: my users need it too. Linking to a target brings along all that is public.
- `target_compile_features(... cxx_std_20)`, or you get the compiler's own choice.
- Always choose a build type. Without one there is neither debug information nor optimisation.
