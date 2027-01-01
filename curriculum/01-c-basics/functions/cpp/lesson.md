# Functions

Your programs grow. Soon the same calculation stands in three places, and when it turns out to be wrong you correct two
of them. And a `main` of 200 lines is hard to read, because nothing tells you what a part is for. A **function** solves
both: it gives a piece of work a name, and you use the name wherever you need the work done.

```cpp run
#include <iostream>

double to_fahrenheit(double celsius) {
    return celsius * 9 / 5 + 32;
}

int main() {
    std::cout << "Paris: " << to_fahrenheit(20) << " F\n";
    std::cout << "Oslo: " << to_fahrenheit(-5) << " F\n";
}
```

```output
Paris: 68 F
Oslo: 23 F
```

## Reading the first line

```
double   to_fahrenheit   (double celsius)
  │            │                 │
  │            │                 what it needs: a double, called celsius
  │            its name
  the type of the answer
```

`celsius` is a **parameter**: a variable that belongs to the function and gets its first value from the caller. A
function can have several, separated by commas, and the values are handed over in the same order. `return` ends the
function and hands the answer back. The call `to_fahrenheit(20)` then stands for 68, and you can use it wherever a 68
fits.

The program still starts at `main`, although the function is written above it. A function does nothing until it is
called.

## Follow a call

Predict the order of the four lines.

```cpp run
#include <iostream>

void play(int track) {
    std::cout << "Playing track " << track << "\n";
}

int main() {
    std::cout << "power on\n";
    play(7);
    play(2);
    std::cout << "power off\n";
}
```

```output
power on
Playing track 7
Playing track 2
power off
```

At a call, `main` stops and waits. The function runs to its end, and then `main` goes on right behind the call.

`play` prints something and has no answer to hand back. **void** says that. Do not mix up printing and returning. A
function that prints its result shows it to a person. A function that returns it gives it to the program, which can add
it, compare it or print it. Returning is nearly always more useful.

## The function gets a copy

What does this print?

```cpp run
#include <iostream>

void louder(int volume) {
    volume += 10;
    std::cout << "inside:  " << volume << "\n";
}

int main() {
    int volume = 40;
    louder(volume);
    std::cout << "outside: " << volume << "\n";
}
```

```output
inside:  50
outside: 40
```

Both variables are called `volume`, but they are two boxes. At the call the value 40 was copied from one into the other:

```memory
{"steps": [
  {"title": "at the call", "areas": [
    {"name": "`main`", "cells": [{"label": "volume", "value": "40"}]},
    {"name": "`louder`", "below": true, "cells": [{"label": "volume", "value": "40"}], "note": "a copy"}]},
  {"title": "after `volume += 10;`", "areas": [
    {"name": "`main`", "cells": [{"label": "volume", "value": "40"}]},
    {"name": "`louder`", "below": true, "cells": [{"label": "volume", "value": "50"}], "note": "gone when `louder` ends"}]}
]}
```

This is called **passing by value**. The function cannot spoil your variables, and that is good news: you can use a
function without reading what it does to its parameters. If you want the change, return the new value and store it:
`volume = louder_by_ten(volume);`.

A variable declared in a function is known only there. That part of the program is its **scope**. Two functions can both
have an `i` or a `total` and never disturb each other.

## Declare before you use

The compiler reads your file from top to bottom. Here `main` comes first:

```cpp fails
#include <iostream>

int main() {
    std::cout << half(5) << "\n";
}

double half(double x) {
    return x / 2;
}
```

```
main.cpp:4:18: error: 'half' was not declared in this scope
```

When it met `half` in line 4, it had never heard of it. It does not look ahead. You can move `half` above `main`. Or you
can announce it at the top and write it below:

```cpp run
#include <iostream>

double half(double x);

int main() {
    std::cout << half(5) << "\n";
}

double half(double x) {
    return x / 2;
}
```

```output
2.5
```

The line with the semicolon is a **declaration**. It says what the function is called, what it takes and what it gives.
The part with the braces is the **definition**. `#include` brings in files that are full of declarations made by others.

The declaration also says that `half` wants a `double`. That is why the `int` 5 arrives as 5.0, and the answer is 2.5
and not 2.

## Returning early

`return` ends the function wherever it stands. That makes answers with several cases short:

```cpp run
#include <iostream>

bool may_enter(int age, bool with_parent) {
    if (age >= 16) {
        return true;
    }
    return age >= 12 && with_parent;
}

int main() {
    std::cout << may_enter(17, false) << may_enter(13, true)
              << may_enter(13, false) << "\n";
}
```

```output
110
```

For somebody of 17 the first `return` ends it, and the last line is never reached. That line returns the answer of a
condition directly. There is no need for `if (...) { return true; } else { return false; }`.

Every way through has to end in a `return` with a value. If one does not, the compiler says
`control reaches end of non-void function`: there is a way to the closing brace, and no answer on it.

## Two things C++ adds

A parameter can have a value for the case that the caller says nothing. And two functions may share a name if they take
different things. The compiler picks by what you hand over. This is called **overloading**.

```cpp run
#include <iostream>

double cost(double kilos, double per_kilo = 1.2) {
    return kilos * per_kilo;
}

void print(int count) {
    std::cout << count << " pieces\n";
}

void print(double euros) {
    std::cout << euros << " euros\n";
}

int main() {
    print(3);
    print(cost(10));
    print(cost(10, 2.5));
}
```

```output
3 pieces
12 euros
25 euros
```

## What makes a good function

It does one thing, and its name says which: `to_fahrenheit`, `may_enter`, `print_receipt`. If the only honest name is
`read_and_check_and_print`, it is three functions. It takes what it needs as parameters and returns the result. Then you
can test it alone, with values you choose. Try the edges first.

## Remember

- `double half(double x)`: type of the answer, name, what it needs.
- `return` ends the function and hands back the answer. `void` means there is none.
- Parameters are copies. Changing them changes nothing for the caller.
- A function has to be declared above the place where it is called.
- One function, one job, and a name that says it.
