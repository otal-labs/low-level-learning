# Finding bugs

A program that does something wrong has a **bug**. You will spend more time looking for bugs than writing code, and so
does everybody else. What separates people is not how many bugs they make. It is whether they change things at random
until it works, or look. Looking is a skill with a few fixed steps.

## Let the compiler go first

The cheapest bugs are found before the program runs. This one has a single mistake. How many errors do you expect?

```cpp fails
#include <iostream>

int main() {
    int slices = 16
    int guests = 8;
    std::cout << slices / guests << "\n";
}
```

```
main.cpp:5:5: error: expected ',' or ';' before 'int'
main.cpp:6:27: error: 'guests' was not declared in this scope
```

The semicolon is missing in line 4, so the compiler lost line 5, and `guests` with it. The second error is only an echo
of the first. So fix the first, compile again, and see what is left. Never work through a long list from an old attempt.

C++ messages can run over many lines, because the library is involved. Look for the first line that contains `error:`,
then for a line number in **your** file. The rest is for the people who wrote the library.

Warnings come next. A program with a warning runs, but the warning often names the very bug you are about to hunt. These
three are nearly always right:

| The compiler says | It usually means |
| --- | --- |
| `suggest parentheses around assignment used as truth value` | you wrote `=` instead of `==` |
| `'total' is used uninitialized` | the first value is missing |
| `comparison of integer expressions of different signedness` | an `int` is compared with a size |

## A wrong answer

Now the harder kind. No error, no warning, and a wrong result. This program should print the longest word of a line. For
`a small red bicycle` that is `bicycle`.

```cpp run
#include <iostream>
#include <string>

int main() {
    const std::string line = "a small red bicycle";
    std::string longest;
    std::string word;
    for (char c : line) {
        if (c != ' ') {
            word += c;
            continue;
        }
        if (word.size() > longest.size()) {
            longest = word;
        }
        word.clear();
    }
    std::cout << longest << "\n";
}
```

```output
small
```

Perhaps you see it already. Pretend you do not, because in a longer program you will not.

**Step one: a small case that you know the answer to.** We have it. Without a right answer in your hand you cannot say
what is wrong.

**Step two: say what you expect, then look.** Which question could the program answer for us? For example: which words
does it compare? We expect four. Put a line in front of the comparison:

```cpp
std::cerr << "compare [" << word << "] with [" << longest << "]\n";
```

`std::cerr` is a second output, meant for messages about the program itself. You see it in the terminal like the normal
one, but it is not mixed into the result. The checks of an exercise do not look at it, so such a line does not make them
fail. The brackets make spaces and empty text visible. (`word.clear()` empties a string.) The program says:

```
compare [a] with []
compare [small] with [a]
compare [red] with [small]
```

Three lines, and we expected four. The comparisons themselves are right, but `bicycle` is never compared. So we do not
ask any more "why is the answer wrong" but "why is the last word not looked at". The comparison only runs when a space
comes, and there is no space after the last word. The mistake is found, and nothing had to be guessed.

**Step three: fix it, and run the same case again.** Compare once more after the loop. Then take the extra line out.

## Halving

In a program with ten steps you do not check all ten. Look in the middle:

```
read ──▶ clean up ──▶ sort ──▶ add up ──▶ print
  ok                    ?                  wrong
```

Print the values after sorting. If they are right, the bug is behind this point. If not, it is before it. Either way,
half of the program is out of the question. Do it again with the other half. Ten looks are enough for a thousand steps.

The input can be halved too. If a file with 200 lines gives a wrong total, try the first 100.

## Say what must be true

Often a function relies on something, and the bug is in whoever calls it. **assert** writes this down in a way that is
checked:

```cpp crash
#include <cassert>
#include <iostream>
#include <vector>

double average(const std::vector<int>& values) {
    assert(!values.empty());
    int total = 0;
    for (int value : values) {
        total += value;
    }
    return static_cast<double>(total) / values.size();
}

int main() {
    std::cout << average({4, 5}) << "\n";
    std::cout << average({}) << "\n";
}
```

```
main.cpp:6: double average(const std::vector<int>&): Assertion `!values.empty()' failed.
```

If the condition is true, nothing happens. If it is false, the program stops right there and names the file, the line
and the condition. That is much better than a strange number that shows up three functions later. Use `assert` for what
can only be false if the program itself is wrong. Input from a person can be wrong at any time, so check that with `if`.

The library has such checks too. You have seen `Assertion '__n < this->size()' failed` for an index that is too large.
Its line number belongs to a file of the library. The message still tells you what went wrong, and then the question is
where you use an index. A print or two will answer it.

## Reading a sanitizer report

The report of a sanitizer tells you where the program was, and how it got there:

```cpp crash
#include <iostream>

int per_guest(int slices, int guests) {
    return slices / guests;
}

int main() {
    std::cout << per_guest(16, 8) << "\n";
    std::cout << per_guest(16, 0) << "\n";
}
```

```
main.cpp:4:19: runtime error: division by zero
    #0 0x6079cc7172e0 in per_guest(int, int) main.cpp:4
    #1 0x6079cc7174f0 in main main.cpp:9
    #2 0x7b3449e2a1c9 in __libc_start_call_main ...
```

The lines with `#` are called a **stack trace**. The top one is where it happened, and each one below called the one
above. The long numbers are places in memory, and you can ignore them. Line 4 is where the division fails. But is the
bug in line 4? The function was called twice, and the first call went well. The trace says that the bad call came from
line 9, and there stands the zero. Follow the trace down until you find the line that made the bad value.

Another report begins with `ERROR: AddressSanitizer:`. It means that the program touched memory that is not its own.
Read it in the same way: the first words say what, `READ` or `WRITE` says how, and the first `#` line with a file of
yours says where.

## When you are stuck

Explain the program aloud, line by line, to somebody or to a chair. Say what each line does and not what it should do.
It works surprisingly often. And change one thing at a time. If you change three and it works, you have learned nothing,
and two of the three may be new bugs.

## Remember

- Read the first error, fix it, compile again. Take warnings seriously.
- Find a small case with an answer you know. Say what you expect before you look.
- Print to `std::cerr`, and halve the program or the input until one line is left.
- `assert(condition)` stops the program where something impossible has happened.
- In a stack trace the top line is where it failed. The cause may be further down.
