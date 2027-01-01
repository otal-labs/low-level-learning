# Finding bugs

A program that does something wrong has a **bug**. You will spend more time looking for bugs than writing code, and so
does everybody else. What separates people is not how many bugs they make. It is whether they change things at random
until it works, or look. Looking is a skill with a few fixed steps.

## Let the compiler go first

The cheapest bugs are found before the program runs. This one has two mistakes. How many errors do you expect?

```c fails
#include <stdio.h>

int main(void) {
    int slices = 16
    int guests = 8;
    printf("%d\n", slices / guests);
    printf("%d\n", slice);
    return 0;
}
```

```
main.c:5:5: error: expected ',' or ';' before 'int'
main.c:6:29: error: 'guests' undeclared (first use in this function)
main.c:7:20: error: 'slice' undeclared (first use in this function); did you mean 'slices'?
```

Three errors for two mistakes. The semicolon is missing in line 4, so the compiler lost line 5, and `guests` with it.
The second error is only an echo of the first. So fix the first, compile again, and see what is left. Never work through
a long list from an old attempt.

Warnings come next. A program with a warning runs, but the warning often names the very bug you are about to hunt. These
three are nearly always right:

| The compiler says | It usually means |
| --- | --- |
| `suggest parentheses around assignment used as truth value` | you wrote `=` instead of `==` |
| `'total' is used uninitialized` | the first value is missing |
| `format '%d' expects argument of type 'int'` | the gap does not fit the value |

## A wrong answer

Now the harder kind. No error, no warning, and a wrong result. Buses leave 5, 20, 28 and 60 minutes after the hour. What
is the longest wait between two of them? By hand: the waits are 15, 8 and 32, so the answer is 32.

```c run
#include <stdio.h>

int main(void) {
    int times[4] = {5, 20, 28, 60};
    int longest = 0;
    for (int i = 1; i < 4; i++) {
        int wait = times[i] - times[i - 1];
        if (wait > longest) {
            longest = times[i];
        }
    }
    printf("Longest wait: %d\n", longest);
    return 0;
}
```

```output
Longest wait: 60
```

Perhaps you see it already. Pretend you do not, because in a longer program you will not.

**Step one: a small case that you know the answer to.** We have it: four times, and 32. Without a right answer in your
hand you cannot say what is wrong.

**Step two: say what you expect, then look.** Put a line into the loop that prints the variables:

```c
fprintf(stderr, "i %d wait %d longest %d\n", i, wait, longest);
```

`fprintf` is `printf` with a target. `stderr` is a second output, meant for messages about the program itself. You see
it in the terminal like the normal one, but it is not mixed into the result. The checks of an exercise do not look at
it, so such a line does not make them fail.

Before you run it, write down what you expect at the end of each round: longest should be 15, then 15, then 32. The
program says:

```
i 1 wait 15 longest 20
i 2 wait 8 longest 20
i 3 wait 32 longest 60
```

The waits are right. `longest` is wrong in the very first line. It should be 15, and it is 20. Where does a 20 come
from? It is `times[1]`. There is only one line that puts something into `longest`, and it stores the time instead of the
wait. The mistake is found, and nothing had to be guessed.

**Step three: fix it, and run the same case again.** Then take the extra line out.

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

```c crash
#include <assert.h>
#include <stdio.h>

double average(int total, int count) {
    assert(count > 0);
    return (double)total / count;
}

int main(void) {
    printf("%.1f\n", average(9, 2));
    printf("%.1f\n", average(0, 0));
    return 0;
}
```

```
main.c:5: average: Assertion `count > 0' failed.
```

If the condition is true, nothing happens. If it is false, the program stops right there and names the file, the line
and the condition. That is much better than a strange number that shows up three functions later. Use `assert` for what
can only be false if the program itself is wrong. Input from a person can be wrong at any time, so check that with `if`.

## Reading a sanitizer report

A sanitizer report looks frightening. You need about four lines of it. Here a function adds up one value too many:

```c crash
#include <stdio.h>

int sum(const int values[], int count) {
    int total = 0;
    for (int i = 0; i <= count; i++) {
        total += values[i];
    }
    return total;
}

int main(void) {
    int slices[3] = {4, 0, 9};
    printf("Total: %d\n", sum(slices, 3));
    return 0;
}
```

```
1 ERROR: AddressSanitizer: stack-buffer-overflow on address 0x7c098210002c
2 READ of size 4 at 0x7c098210002c thread T0
3   #0 0x58b6c6136371 in sum main.c:6
    #1 0x58b6c613651b in main main.c:13
    #2 0x7c098462a1c9 in __libc_start_call_main ...
4   [32, 44) 'slices' (line 12) <== Memory access at offset 44 overflows ...
```

1. **What** happened. `buffer-overflow` means going past the end of something. `stack` is where the variables of
   functions live.
2. **How**: a READ of 4 bytes, so one int was read. A WRITE is worse, because it destroys something.
3. **Where**: the lines with `#` are the functions that were running. The top one is where it happened, and each one
   below called the one above. Look for the first line with a file of yours. Here it is line 6, called from line 13.
4. **Which variable**, and how big it is: from byte 32 up to 44, so 12 bytes, three ints. The program touched offset 44,
   the first byte behind it.

Now you know that line 6 used an index of 3, and only one line decides about the index: the loop above it.

## When you are stuck

Explain the program aloud, line by line, to somebody or to a chair. Say what each line does and not what it should do.
It works surprisingly often. And change one thing at a time. If you change three and it works, you have learned nothing,
and two of the three may be new bugs.

## Remember

- Read the first error, fix it, compile again. Take warnings seriously.
- Find a small case with an answer you know. Say what you expect before you look.
- Print to `stderr`, and halve the program or the input until one line is left.
- `assert(condition)` stops the program where something impossible has happened.
- In a sanitizer report: what, read or write, the first line that is yours, the variable.
