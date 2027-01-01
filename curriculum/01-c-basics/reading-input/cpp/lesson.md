# Reading input

So far every value was written into the program. To print something else you had to change the code and compile again. A
program becomes useful when the person who runs it can give it values, and that person will also type things you did not
expect. You need both halves: reading, and noticing when reading failed.

Run this one, type a number and press Enter.

```cpp run
#include <iostream>

int main() {
    int guests = 0;
    std::cout << "Table for how many? ";
    std::cin >> guests;
    std::cout << "A table for " << guests << ", this way\n";
}
```

```input
4
```

```output
Table for how many? A table for 4, this way
```

The number after the question is yours: the screen shows what you type, too. The program itself printed only the question
and the last line. In the exercises that difference counts, because the checks look only at what your program prints.

## What `std::cin` does

`std::cin` is the program's input, as `std::cout` is its output. `>>` takes a value out of it and puts it into the
variable on the right. When your program reaches this line it stops and waits. It goes on when you press Enter.

The arrows show which way the value travels:

```
std::cout << guests      from the variable to the screen
std::cin  >> guests      from the keyboard into the variable
```

`guests` is an `int`, so `>>` looks for a whole number. For a `double` it would accept a decimal point, and for a `char`
it would take one character. You write the same thing each time, and the type decides.

The text before it is a **prompt**. It tells the person what to type. It has no `\n`, so the typing appears on the same
line. Without a prompt the program just stands still, and people believe it is broken.

## The wrong arrow

Sooner or later you will write `<<` where you meant `>>`. Look at what happens:

```cpp fails
#include <iostream>

int main() {
    int guests = 0;
    std::cin << guests;
    std::cout << guests << "\n";
}
```

The compiler prints a very long complaint. Here is the first line of it:

```
main.cpp:5:14: error: no match for 'operator<<' (operand types are 'std::istream' {aka 'std::basic_istream<char>'} and 'int')
```

Take it apart. `<<` is an **operator**, a sign that does something with the values beside it. "No match" means that
nobody has said what `<<` should do with these two. The two are listed: an `istream`, which is the type of `std::cin`,
and an `int`. In other words: you cannot send an int into the keyboard. All the text below it lists the versions of `<<`
that the compiler tried. You can skip that.

## Reading more than one thing

You can take several values in one go. How do you think they must be typed: with a space, or on lines of their own?

```cpp run
#include <iostream>

int main() {
    int hour = 0;
    int guests = 0;
    std::cout << "Hour and guests: ";
    std::cin >> hour >> guests;
    std::cout << guests << " guests at " << hour << " o'clock\n";
}
```

```input
19
6
```

```output
Hour and guests: 6 guests at 19 o'clock
```

Both work. Before each value `>>` skips spaces, tabs and ends of lines, as many as there are. They are filled from left
to right.

## What if they type nonsense?

You ask for a number, and somebody types `lots`. Predict what this prints:

```cpp run
#include <iostream>

int main() {
    int hour = 12;
    int guests = 2;
    std::cin >> hour >> guests;
    std::cout << "hour " << hour << ", guests " << guests << "\n";
}
```

```input
19 lots
```

```output
hour 19, guests 0
```

The first value was read. The second met the letter l, so nothing could be read and `guests` became 0. The program went
on as if all were well. But `std::cin` remembers. From now on it is in a **failed state**, and every later `>>` does
nothing at all, because after a failure nothing can be trusted.

You can ask it. You need one new thing for that: `if`. The instructions in its braces run only when the condition in the
parentheses is true. `!` in front means "not". The lesson after next is all about conditions, and this one shape is
enough until then:

```cpp run
#include <iostream>

int main() {
    double metres = 0;
    std::cout << "Length in metres: ";
    if (!(std::cin >> metres)) {
        std::cout << "That is not a number.\n";
        return 1;
    }
    std::cout << "You entered " << metres << " m\n";
}
```

```input
2.4
```

```output
Length in metres: You entered 2.4 m
```

`std::cin >> metres` does the reading, and then stands for `std::cin` itself, which counts as true while all is well. So
the line says: "if this reading did not work". It is worth learning as one piece, because you will see it everywhere.

`return 1;` ends `main` at once, and nothing below it runs. The 1 tells whoever started the program that something went
wrong. If you leave `return` out, as in the programs before, `main` reports 0, which means that all went well. Run it
again and type `two`.

## Half a number

Type `3.9` into the first program of this lesson and you get a table for 3. Reading an `int` means taking digits. `>>`
meets the point and is content with what it has. No failure is reported, and the `.9` stays behind for the next read.

So `>>` never looks at a line as a whole, only at the next characters. Remember this when a program seems to skip a
question: it probably found an answer that was still waiting from the question before.

## Remember

- `std::cin >> x` reads into `x`. The type of `x` decides what is expected.
- `>>` skips spaces and line ends before a value.
- `if (!(std::cin >> x))` catches input that could not be read.
- After a failed read, every later read fails too.
- `return 1;` in `main` ends the program and reports a failure.
