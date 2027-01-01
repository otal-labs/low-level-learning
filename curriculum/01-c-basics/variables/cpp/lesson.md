# Variables

Your first program always printed the same thing. Most programs work with values that change while they run: how full
the battery is, how many messages are unread, what the total has come to. To work with a value you need somewhere to
keep it, and a name to find it again. That is a **variable**: a box in memory with a name on it.

A phone starts the day at 80 percent. Predict both lines before you press **Run**.

```cpp run
#include <iostream>

int main() {
    int battery = 80;
    std::cout << "Battery: " << battery << "%\n";

    battery = battery - 25;
    std::cout << "Battery: " << battery << "%\n";
}
```

```output
Battery: 80%
Battery: 55%
```

The same printing line stands there twice and prints two different things, because the box holds something else the
second time.

## Making a box and changing it

`int battery = 80;` does two jobs. `int battery` makes a box called `battery` that can hold an **int**, short for
integer: a whole number. `= 80` puts the first value in, which is called **initialising** it.

`battery = battery - 25;` has no `int` in front, because the box is already there. Read `=` as "becomes" and not as
"equals". First the right side is worked out with the value in the box now: 80 minus 25. Then the result goes into the
box on the left, and the 80 is gone.

When you print, quotes make the difference. `"battery"` is a word made of seven letters. `battery` without quotes is the
box, and `std::cout` prints what is in it.

## Not every value is a whole number

Each variable has a **type**, and the type says what kind of value fits:

| Type | Holds | Example |
| --- | --- | --- |
| `int` | a whole number | `80`, `-5` |
| `double` | a number with a decimal point | `4.2` |
| `char` | one character, in single quotes | `'B'` |
| `bool` | yes or no | `true`, `false` |

```cpp run
#include <iostream>

int main() {
    double hours = 4.25;
    char model = 'X';
    bool charging = true;
    std::cout << "Model " << model << ", " << hours << " hours left\n";
    std::cout << "Charging: " << charging << "\n";
}
```

```output
Model X, 4.25 hours left
Charging: 1
```

You did not have to tell `std::cout` what kind of value was coming. It looks at the type and does the right thing. A
`bool` may surprise you: it prints as `1` for true and `0` for false.

## Saying how a number should look

Money needs two digits after the point, and `std::cout << 3.5` prints `3.5`. The function `std::format` builds a text
from a pattern. Each `{}` is a gap, and the values for the gaps follow in the same order:

```cpp run
#include <format>
#include <iostream>

int main() {
    double price = 3.5;
    int days = 2;
    std::cout << std::format("{} days cost {}\n", days, price);
    std::cout << std::format("{} days cost {:.2f}\n", days, price);
}
```

```output
2 days cost 3.5
2 days cost 3.50
```

What stands after the colon says how: `.2f` means two digits after the point, rounded. Only the printed text changes.
The value in the box stays the same. Both ways of printing are fine. Use `<<` for something short, and `std::format`
when the look matters.

## Braces catch a value that does not fit

What happens if you put 2.9 into an `int`? With `=`, the part after the point is cut off, and nobody tells you. You get
2, not 3. C++ has a second way to write the first value, with braces, and that one refuses:

```cpp fails
#include <iostream>

int main() {
    int hours{2.9};
    std::cout << hours << "\n";
}
```

```
main.cpp:4:15: error: narrowing conversion of '2.8999999999999999e+0' from 'double' to 'int'
```

**Narrowing** means squeezing a value into a type that cannot hold all of it. The strange number is 2.9 the way a
`double` really keeps it: very close, not exact. `int hours{2};` is fine. You will see `=` and braces in real code. When
they disagree, the braces are right.

## The box you never filled

What does this print?

```cpp
int battery;
std::cout << battery << "\n";
```

Many people expect 0. But declaring an `int` only reserves its bytes in memory. It does not clean them, so whatever an
earlier piece of the program left there is still in them. One run may print 0, the next 32766. (In this app it is always
-16843010. The app puts that number there on purpose, so that you cannot miss the mistake.) The compiler warns you:

```
warning: 'battery' is used uninitialized
```

A **warning** is not an error: the program is built and runs. Treat it as a mistake the compiler has found for you
anyway. If you give every variable a value on the line that makes it, this mistake cannot happen. `int battery{};` with
empty braces is a short way to write zero.

## What the box looks like

Memory is a very long row of **bytes**, small cells of the same size. The type decides how many of them a box takes. On
your computer it is this:

```memory
{"areas": [
  {"cells": [
    {"label": "int battery", "bytes": 4},
    {"label": "double hours", "bytes": 8},
    {"label": "char model", "bytes": 1}]}
]}
```

Nothing in those bytes says "I am a number" or "I am a letter". Only the type you declared does, which is why the
compiler wants to know it first. It then keeps track of it for you, in every line that uses the name.

## A value that must not change

Some values should stay as they are for the whole program. Put `const` in front, and the compiler guards the box:

```cpp fails
#include <iostream>

int main() {
    const int full = 100;
    std::cout << full << "\n";
    full = 90;
}
```

```
main.cpp:6:10: error: assignment of read-only variable 'full'
```

"Assignment" is the word for putting a value in with `=`. In C++ it is normal to write `const` for everything that does
not have to change. A reader then knows at once which boxes to watch.

## Remember

- `int battery = 80;` makes a box and fills it. `battery = 55;` changes it later.
- `=` means "becomes". The right side is worked out first.
- `std::cout` knows how to print each type. `std::format("{:.2f}", price)` decides how a number looks.
- Braces, as in `int n{5};`, refuse a value that does not fit.
- Give every variable a first value, and make it `const` if it never changes.
