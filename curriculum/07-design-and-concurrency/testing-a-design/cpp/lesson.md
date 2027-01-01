# Testing a design

You change one line in a program that worked. Does it still work? You could start it, type something in, and look. You
will do that once, perhaps twice, and with the input you always use. A **test** is a program that asks these questions
for you, all of them, in a second, every time. And writing one tells you something else: whether your code is built in a
way that can be tested at all.

## A test is a small program

```cpp run
#include <algorithm>
#include <cassert>
#include <iostream>

// The fine in cents for a book that is some days late. The first three days
// are free, then each day costs 20, and it is never more than 500.
int late_fine(int days) {
    return std::clamp((days - 3) * 20, 0, 500);
}

int main() {
    assert(late_fine(0) == 0);
    assert(late_fine(3) == 0);
    assert(late_fine(4) == 20);
    assert(late_fine(28) == 500);
    assert(late_fine(29) == 500);
    std::cout << "all good\n";
}
```

```output
all good
```

(`std::clamp` keeps a number between a smallest and a largest one.)

`assert` does nothing if the condition is true, and stops the program if it is not. That is already a test framework. In
a real project, `late_fine` is in `fine.cpp`, and this `main` is in `fine_test.cpp`. The test program is built from
both, and the real program from `fine.cpp` and the real `main.cpp`.

If the function is `constexpr`, you can go a step further and write `static_assert(late_fine(3) == 0);`. Then the
compiler runs the tests. For everything else, you need a program.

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
largest. For text: empty, one character, only spaces. For a container: empty, one element, the first, the last, twice
the same.

A good question for each test is: **which mistake would this one find?** `late_fine(10)` finds a wrong price.
`late_fine(3)` finds a day that was counted wrongly. If you cannot name a mistake, you do not need the test. If you can
think of a mistake that no test would find, one is missing.

You can turn this around. Break the code on purpose, a 2 for the 3, a 21 for the 20, and run the tests. If they still
pass, you have found a hole, or a change that makes no difference. The exercise breaks code on purpose to try your
tests.

## Say what was wrong

An `assert` stops at the first failure and does not show the values. A small function that compares and reports is more
help. Since C++20 it can find out by itself where it was called:

```cpp run
#include <iostream>
#include <source_location>
#include <string>

int failures = 0;

template <typename T>
void expect_equal(const T& got, const T& wanted,
        std::source_location where = std::source_location::current()) {
    if (got != wanted) {
        std::cout << where.file_name() << ":" << where.line() << ": got "
                  << got << ", wanted " << wanted << "\n";
        failures++;
    }
}

int late_fine(int days) {
    return days <= 3 ? 0 : (days - 3) * 25;
}

int main() {
    expect_equal(late_fine(3), 0);
    expect_equal(late_fine(4), 20);
    expect_equal(late_fine(29), 500);
    std::cout << failures << " failed\n";
}
```

```output
main.cpp:23: got 25, wanted 20
main.cpp:24: got 650, wanted 500
2 failed
```

The default value `std::source_location::current()` is filled in at the place of the call, so you see the line of the
test. Two failures side by side show more than one: 25 for 20, and 650 for 500. The price is wrong, and the limit is
missing. A real test program would end with `return failures > 0;`, so that a script or a build tool sees it.

Larger projects use a library for this, such as Catch2, doctest or GoogleTest. They add names for tests, nicer messages
and a way to run only some of them. The idea is the one you see here.

## A seam

Some code cannot be tested like this. Look at it with the eyes of somebody who has to:

```cpp
class Reminder {
public:
    void run() {
        std::ifstream file("/var/library/loans.txt");
        // for each line: read it, compare it with the clock, work out the
        // fine, print a letter
    }
};
```

It needs a file in a certain place, the right day, and somebody who reads the letters. The trouble is not that a test is
hard to write. The trouble is the design. Four decisions are stuck together.

You need a place where the code can be taken apart, a **seam**. You made such seams in the lessons before: one class per
decision, and dependencies that are handed in. Cut it like this:

```
 read the file ──▶ vector<Loan> ──▶ work out ──▶ vector<Fine> ──▶ print
 (thin)                             (pure)                        (thin)
```

The part in the middle gets values and returns values. It has no file and no clock. We call that a **pure** function,
and it is where all the interesting mistakes are. Test it with dozens of cases.

The ends get a seam too, and in C++ it costs one word. Take a `std::istream&` instead of opening a file, and a test can
hand in text:

```cpp run
#include <cassert>
#include <iostream>
#include <istream>
#include <sstream>
#include <string>
#include <vector>

struct Loan {
    std::string title;
    int days = 0;
};

std::vector<Loan> read_loans(std::istream& in) {
    std::vector<Loan> loans;
    Loan next;
    while (in >> next.title >> next.days) {
        loans.push_back(next);
    }
    return loans;
}

int main() {
    std::istringstream two("atlas 4\npoems 0\n");
    const std::vector<Loan> loans = read_loans(two);
    assert(loans.size() == 2);
    assert(loans[0].title == "atlas" && loans[0].days == 4);

    std::istringstream nothing("");
    assert(read_loans(nothing).empty());
    std::cout << "all good\n";
}
```

```output
all good
```

A `std::istringstream` is a stream that reads from a string. For `read_loans`, there is no difference to a file or to
`std::cin`.

## Listen to the pain

When a test is painful to write, do not look for a cleverer test. Ask what the pain tells you about the code.

- A long preparation: the class has too many dependencies, or its constructor does too much.
- You want to test a private function: there is a second class hiding in this one. Take it out, and it has a public side
  of its own.
- The tests break with every change inside, although nothing is wrong: they test *how* and not *what*. Test what the
  public functions promise.

Then a few habits. Each test sets up what it needs and depends on no other. No real time, no chance, no network. When
you find a bug, first write the test that shows it, watch it fail, and then repair the code. And let the sanitizers run
with the tests. A test finds a wrong answer. The sanitizer finds the overflow that gave the right answer by luck.

## Remember

- A test calls your code and checks the answer. `assert` is enough to begin with.
- Test on both sides of every edge, the ordinary case, and the strange ones.
- For each test: which mistake would it find?
- If something is hard to test, find a seam. Separate the working out from files, clocks and printing. Take a
  `std::istream&`.
- First a test that fails, then the repair.
