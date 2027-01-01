# Your first program

A computer follows instructions, and only the ones it is given. A program is a list of them, written down in a file.
C++ is a language for writing that list. It was made for large programs that have to be fast: browsers, games, and
the software inside cars and aeroplanes.

Here is a whole program. Press **Run**.

```cpp run
#include <iostream>

int main() {
    std::cout << "Hello, world\n";
}
```

```output
Hello, world
```

It prints one line of text. Every part of the file has a job, so go through it slowly.

## What each part does

`int main() { ... }` is a **function**: a group of instructions with a name. This one is called `main`, and the name
matters. When a C++ program starts, it starts at `main`. The instructions between `{` and `}` run from top to bottom,
one after the other. What `int` and the empty parentheses mean comes in the lesson on functions. Until then, copy them.

`std::cout` is the program's output, the place where text goes to be seen. Its name is short for "character output".
`<<` sends what stands on its right to what stands on its left. You can read the line as "to the output, send this
text". Text always stands between double quotes.

The semicolon ends the instruction, the way a full stop ends a sentence.

`std::` says where the name comes from. `std` is the standard library, the large collection of tools that comes with
every C++ compiler. The prefix keeps its names apart from yours, so you can have a `cout` of your own and nobody mixes
them up.

`#include <iostream>` tells the compiler about the part of that library which does input and output. Without this line
your program would use a name nobody has introduced.

## Sending more than one thing

You can send several things in one instruction. Before you run this one, predict how many lines it prints.

```cpp run
#include <iostream>

int main() {
    std::cout << "one " << "two\n";
    std::cout << "three\n" << 4 << "\n";
}
```

```output
one two
three
4
```

Things are printed in the order you send them. Nothing is added between them: the space after `one` is there because
it is inside the quotes. The `4` has no quotes, because it is a number and not text. `std::cout` can print both.

You did not see a `\n` on the screen. Inside quotes, a backslash and the letter after it stand together for one special
character. `\n` is the end of a line. It is what the Enter key makes.

The row of numbers under the title of each lesson is the title once more, the way a computer keeps text: one number for
each letter. You can read past it for now. The lesson “Text” comes back to it.

## From text to a program

The processor in your computer cannot read C++. It reads numbers that stand for very small steps: load this, add that,
jump there. A **compiler** translates your file into those numbers and writes them into a second file, the
**executable**.

```
main.cpp   ──  compiler  ──▶   app   ──  you start it  ──▶   Hello, world
your text                      numbers for the processor
```

So there are two moments. First the program is **compiled**. Then it **runs**. The Run button does both. In a terminal
you would type them yourself:

```
g++ -std=c++20 main.cpp -o app
./app
```

`-std=c++20` picks the version of the language. C++ gets a new one every three years, and this course uses the one
from 2020.

## Your first error

The program below has one mistake. Run it anyway.

```cpp fails
#include <iostream>

int main() {
    cout << "Hello, world\n";
}
```

Nothing is printed, because the program never ran. The compiler could not translate it, and says so:

```
main.cpp:4:5: error: 'cout' was not declared in this scope; did you mean 'std::cout'?
```

Read it from the left. The file is `main.cpp`. The place is line 4, character 5. The message says that nobody has
introduced the name `cout`, and even guesses what you meant. The guess is right this time. It is not always, so check it
before you follow it.

Sometimes the line that is named looks right. Then look at the line before it. A missing `;` is only noticed at whatever
comes next, and that can be the following line.

You will see many errors. They are not a sign that you are bad at this. A person who has written C++ for twenty years
reads them every day, and does what you do: read the first one, fix it, and compile again. C++ messages can be long. The
first line that says `error` is nearly always the one you need, and the others are often caused by it.

## Notes to yourself

Text after `//` is a **comment**. The compiler skips it up to the end of the line. It is there for people.

```cpp run
#include <iostream>

int main() {
    // The greeting comes first, so the user knows the program started.
    std::cout << "Ready\n";
}
```

```output
Ready
```

## Remember

- A program starts at `main` and runs from top to bottom.
- `std::cout << "text\n";` prints. Things come out in the order you send them, with nothing between them.
- Instructions end with `;`.
- First the compiler translates, then the program runs. A compile error means that it never ran.
- Read the first error first: file, line, message.
