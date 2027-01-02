# Sanitizers

Every program you have run here was guarded. When you left a vector, a report told you so. In your own terminal nobody
does that. The same mistake prints a strange number, or nothing, or it crashes a week later. The guards are called
**sanitizers**. They are part of the compiler, you have to ask for them, and each one sees only its own kind of
mistake. To rely on them, you should know how they look at your program.

## Asking for them

```
g++ -std=c++20 -g -fsanitize=address,undefined \
    -D_GLIBCXX_ASSERTIONS main.cpp -o app
```

The backslash at the end of a line says that the command goes on. The compiler writes extra checks into your program, and links a small library that keeps the books. `-g` gives the
reports their line numbers. These are the ones you should know:

| Name | Flag | Finds |
| --- | --- | --- |
| AddressSanitizer | `address` | use of memory that is not yours: overflow, use after free, double free |
| LeakSanitizer | comes with `address` | memory that was never freed, at the end of the program |
| UndefinedBehaviorSanitizer | `undefined` | calculations and accesses that C++ does not define |
| ThreadSanitizer | `thread` | two threads that touch the same thing without a rule |

<!-- mac: Apple's compiler has all of them but the LeakSanitizer. `gcc` and `g++` are only other names for it there, and its messages have other words than the ones shown here. -->
<!-- windows: `gcc` and `g++` are other names for the compiler clang in the terminal of the app, and its messages have other words than the ones shown here. The LeakSanitizer and the ThreadSanitizer do not exist for Windows. This app has its own in their place: that for memory works in its terminal too, and that for threads only in the lessons. -->

`_GLIBCXX_ASSERTIONS` is no sanitizer. It switches on checks inside the standard library, such as the index of a
vector.

## A C++ mistake

`std::string_view` looks at characters that belong to somebody else. To whom here?

```cpp crash
#include <iostream>
#include <string>
#include <string_view>

std::string make_label(int number) {
    return "Gate " + std::to_string(number) + ", platform side";
}

int main() {
    std::string_view label = make_label(7);
    std::cout << label << "\n";
}
```

It compiles without a warning. Without a sanitizer, it printed some unreadable bytes and then the end of the text.
With one:

```
ERROR: AddressSanitizer: heap-use-after-free on address 0x503000000040 …
READ of size 21 at 0x503000000040 thread T0
    #0 … in fwrite …
    #3 … in main main.cpp:11
freed by thread T0 here:
    …
    … in main main.cpp:10
```

`make_label` returns a string. Nobody keeps it, so it is destroyed at the end of line 10, and the view is left with
the address. In C++ you rarely write `delete`, so a use after free usually looks like this: something was destroyed at
a `}` or at a `;`, and a reference, a view or an iterator is still pointing there. The repair is `std::string label`.

## How the address sanitizer sees

For every 8 bytes of your memory it keeps one byte of notes, the **shadow memory**. The note says whether those bytes
may be used. Around each piece from `new`, and around each local array, it puts forbidden zones, the **red zones**.
For a vector with four ints the notes look like this, copied from a real report:

```
=>0x502000000000: fa fa 00 00[fa]fa fa fa fa fa fa fa fa fa fa fa
```

Each `00` means "all eight bytes may be used". Two of them are the 16 bytes of the vector. `fa` is red zone. The
access went to the place in brackets, directly behind the end. Before each read and write, the compiler has added this
question: what does the shadow say about the address? When memory is given back, its notes are painted `fd`, for
freed, and it is not handed out again for a while. That is how the label above was caught.

## Its blind spots

If you know this picture, you know what it cannot see. Predict what happens here. `far_away` is a long way behind the
end of `a`.

```cpp run
#include <iostream>
#include <vector>

int main() {
    std::vector<int> a = {1, 2, 3, 4};
    std::vector<int> b = {7, 8, 9, 10};
    const int* first = a.data();
    long far_away = b.data() - first;
    std::cout << first[far_away] << "\n";
}
```

```output
7
```

No report. The access jumped over the red zone and landed inside of `b`, and `b` may be used. The shadow does not know
which pointer you came with. It only knows whether the **place** is good. The usual mistakes are off by one or two,
and those hit the red zone.

The second blind spot is a vector with spare room:

```cpp run mac=crash windows=crash
#include <iostream>
#include <vector>

int main() {
    std::vector<int> seats;
    seats.reserve(8);
    seats = {1, 1, 0, 1};
    const int* row = seats.data();
    std::cout << row[5] << "\n";
}
```

There is no seat 5. You get an absurd number and no report, because the vector owns room for eight ints, and all of it
is one piece from `new`. With `seats[5]`, the check of `_GLIBCXX_ASSERTIONS` would have stopped you. Raw pointers go
around it. There is one more switch, `-D_GLIBCXX_SANITIZE_VECTOR`. With it, the vector tells the sanitizer how much is
in use, and the report says `container-overflow`. Then all your files have to be compiled with it.

<!-- mac: the vector always tells the sanitizer, so this program is stopped with `container-overflow`. What checks an index there is `-D_LIBCPP_HARDENING_MODE=_LIBCPP_HARDENING_MODE_DEBUG`. -->
<!-- windows: the vector always tells the sanitizer, so this program is stopped with `container-overflow`. What checks an index there is `-D_LIBCPP_HARDENING_MODE=_LIBCPP_HARDENING_MODE_DEBUG`. -->

## Undefined behaviour

The second guard does not look at memory. It checks single operations, before they happen:

```cpp crash
#include <iostream>
#include <limits>

int main() {
    int visitors = std::numeric_limits<int>::max();
    visitors = visitors + 1;
    std::cout << visitors << "\n";
}
```

```
main.cpp:6:14: runtime error: signed integer overflow: 2147483647 + 1 cannot be represented in type 'int'
```

It also finds a division by zero, a shift by too many bits, a null or badly aligned pointer, and a function that ends
without the `return` it promised.

Two surprises. First, outside of this app **the program goes on** after such a report. It is printed once, and in a
long output it is easily overlooked. `-fno-sanitize-recover=all` makes it stop, and here that is switched on for you.
Second, `undefined` does not include everything. Turning `1e20` into an int is undefined, and you hear nothing until
you add `-fsanitize=float-cast-overflow`.

## Threads

The third kind of guard needs a program with threads, which do two things at the same time. Two gates count visitors
in the same variable, 100000 each:

```cpp
int visitors = 0;

void gate() {
    for (int i = 0; i < 100000; i++) {
        visitors++;
    }
}

int main() {
    std::jthread north(gate);
    std::jthread south(gate);
    ...
```

Two runs gave 142947 and 148443. The address sanitizer says nothing, because the variable is there and may be used.
Built with `-fsanitize=thread`:

```
WARNING: ThreadSanitizer: data race
  Read of size 4 at 0x55555555c194 by thread T2:
    #0 gate() race.cpp:8
  Previous write of size 4 at 0x55555555c194 by thread T1:
    #0 gate() race.cpp:8
  Location is global 'visitors' of size 4
```

On Ubuntu 24.04 such a program often ends at once with `FATAL: ThreadSanitizer: unexpected memory mapping`. That is
not your mistake. The system places programs at random addresses, and GCC 13 cannot deal with some of them. Start it
with `setarch -R ./app`, which switches that off for one run.

The report always names two places and two threads, since it takes two to make a race. The flag cannot be combined
with `address`, and GCC refuses the attempt. So a project has two builds for testing, one with `address,undefined` and
one with `thread`. There is a whole lesson about threads in the stage on concurrency.

## What it costs

Sorting 30000 numbers by insertion in a plain array, on one laptop, with `-O1`:

| Built with | Time | Memory |
| --- | --- | --- |
| nothing | 0.08 s | 2 MB |
| `address` | 0.18 s | 6 MB |
| `undefined` | 0.36 s | 4 MB |
| `address,undefined` | 0.52 s | 8 MB |
| `thread` | 0.76 s | 19 MB |

Your numbers will differ, and this program shows the bad case. The rule to keep: a few times slower, with several
times the memory. That is nothing for a test and too much for a customer. So you use them in every build that you test
with, and not in the one you ship. And never measure speed with a sanitizer on.

## What none of them finds

- **Memory that was never written.** The address sanitizer is silent. Clang has MemorySanitizer for it, and the
  program Valgrind finds it too, slowly and without a special build.
- **What did not run.** They see only what happens in this run. A mistake in the branch for an empty file needs an
  empty file.
- **Wrong answers.** Adding the wrong two numbers is allowed. That is what tests are for.

So a run without a report means: with this input, on this path, none of these mistakes. Good tests make the sanitizers
good.

## Remember

- `-g -fsanitize=address,undefined` and `-D_GLIBCXX_ASSERTIONS` in every build you test. `thread` needs a build of its
  own.
- In C++, a use after free is usually a view, a reference or an iterator that outlived its owner.
- `address` asks whether the place may be used. Wild jumps and the spare room of a vector escape it.
- `undefined` prints and goes on, unless you add `-fno-sanitize-recover=all`.
- They need the right input to find anything, and never find a wrong result.
