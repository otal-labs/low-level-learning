# Testing a design

You change one line in a program that worked. Does it still work? You could start it, type something in, and look. You
will do that once, perhaps twice, and with the input you always use. A **test** is a program that asks these questions
for you, all of them, in a second, every time. And writing one tells you something else: whether your code is built in a
way that can be tested at all.

## A test is a small program

```c run
#include <assert.h>
#include <stdio.h>

// The fine in cents for a book that is some days late. The first three days
// are free, then each day costs 20, and it is never more than 500.
int late_fine(int days) {
    if (days <= 3) {
        return 0;
    }
    int fine = (days - 3) * 20;
    return fine > 500 ? 500 : fine;
}

int main(void) {
    assert(late_fine(0) == 0);
    assert(late_fine(3) == 0);
    assert(late_fine(4) == 20);
    assert(late_fine(28) == 500);
    assert(late_fine(29) == 500);
    assert(late_fine(-2) == 0);
    printf("all good\n");
    return 0;
}
```

```output
all good
```

You know `assert`: it does nothing if the condition is true, and stops the program if it is not. That is already a test
framework. In a real project, `late_fine` is in `fine.c`, and this `main` is in `fine_test.c`. The test program is built
from both, and the real program from `fine.c` and the real `main.c`.

What does it look like when one fails? Suppose somebody thought that only two days are free:

```c crash
#include <assert.h>
#include <stdio.h>

int late_fine(int days) {
    if (days < 3) {
        return 0;
    }
    int fine = (days - 2) * 20;
    return fine > 500 ? 500 : fine;
}

int main(void) {
    assert(late_fine(0) == 0);
    assert(late_fine(3) == 0);
    printf("all good\n");
    return 0;
}
```

```
app: main.c:14: main: Assertion `late_fine(3) == 0' failed.
```

File, line, function, and the condition that was false. You do not have to search.

## Which cases?

You cannot test all numbers, and most of them tell you nothing. If 10 days work, so do 11. Mistakes live at the
**edges**, where the behaviour changes. Draw them:

```
 days    ...  0   1   2   3 │ 4   5  ...  27 │ 28  29  ...
 fine         0   0   0   0 │ 20  40      480 │ 500 500
                            ▲                 ▲
                      test 3 and 4       test 27, 28 and 29
```

For every edge, take the value on each side. Add the ordinary case, and then the strange ones: zero, one, negative, the
largest. For text: empty, one character, too long, only spaces. For a list: empty, one element, the first, the last,
twice the same.

A good question for each test is: **which mistake would this one find?** `late_fine(10)` finds a wrong price.
`late_fine(3)` finds a day that was counted wrongly. If you cannot name a mistake, you do not need the test. If you can
think of a mistake that no test would find, one is missing.

You can turn this around. Break the code on purpose, a 501 for the 500, a 21 for the 20, and run the tests. If they
still pass, you have found a hole, or a change that makes no difference. `days < 3` in place of `days <= 3` is one of
these: for day 3, the formula gives 0 as well. The exercise breaks code on purpose to try your tests.

## Tests that go on

An `assert` stops at the first failure. With thirty cases you would like to see all that fail, because the pattern often
shows the reason. Ten lines do it:

```c run
#include <stdio.h>

static int failures = 0;

#define CHECK(condition) \
    do { \
        if (!(condition)) { \
            printf("%s:%d: not true: ", __FILE__, __LINE__); \
            printf("%s\n", #condition); \
            failures++; \
        } \
    } while (0)

int late_fine(int days) {
    return days <= 3 ? 0 : (days - 3) * 25;
}

int main(void) {
    CHECK(late_fine(3) == 0);
    CHECK(late_fine(4) == 20);
    CHECK(late_fine(29) == 500);
    printf("%d failed\n", failures);
    return 0;
}
```

```output
main.c:20: not true: late_fine(4) == 20
main.c:21: not true: late_fine(29) == 500
2 failed
```

`#condition` turns the condition into text, and `__LINE__` is the line of the call. This must be a macro, because a
function would only get the finished answer, 0 or 1. A real test program would end with `return failures > 0;`. Then a
script or a build tool sees that something is wrong.

When there are many cases of the same kind, put them into a table and loop over it:

```c
struct { int days; int fine; } cases[]
    = {{0, 0}, {3, 0}, {4, 20}, {28, 500}, {29, 500}};
```

## A seam

Some code cannot be tested like this. Look at it with the eyes of somebody who has to:

```c
void remind(void) {
    FILE *f = fopen("/var/library/loans.txt", "r");
    // for each line: read it, compare it with time(NULL), work out the
    // fine, print a letter
}
```

It needs a file in a certain place, the right day, and somebody who reads the letters. The trouble is not that a test is
hard to write. The trouble is the design. Four decisions are stuck together.

You need a place where the code can be taken apart, a **seam**. You made such seams in the last two lessons: one
function per decision, and dependencies that are handed in. Cut it like this:

```
 read the file ──▶ list of loans ──▶ work out ──▶ list of fines ──▶ print
 (file, thin)                        (pure)                         (thin)
```

The part in the middle gets values and returns values. It has no file and no clock. We call that a **pure** function,
and it is where all the interesting mistakes are. Test it with dozens of cases. The two ends are thin and have hardly a
decision in them. For these, one test that runs the whole program with a small file is enough.

So when a test is painful to write, do not look for a cleverer test. Ask what the pain tells you about the code. A long
preparation means that there are too many dependencies. Tests that break with every change inside mean that you test
*how* and not *what*. Test what the header promises, through the functions that the header offers.

## A handful of habits

- Each test sets up what it needs and depends on no other. The order must not matter.
- No real time, no chance, no network. The same input has to give the same answer tomorrow.
- When you find a bug, first write the test that shows it. Watch it fail. Then repair the code. That test has proved
  that it can find something, and the bug cannot come back unnoticed.
- Let the sanitizers run with the tests. A test finds a wrong answer. The sanitizer finds the overflow that gave the
  right answer by luck.
- Never write a test by running the code and copying what it printed, unless you have checked that it is right.

## Remember

- A test calls your code and checks the answer. `assert` is enough to begin with.
- Test on both sides of every edge, the ordinary case, and the strange ones.
- For each test: which mistake would it find?
- If something is hard to test, find a seam. Separate the working out from files, clocks and printing.
- First a test that fails, then the repair.
