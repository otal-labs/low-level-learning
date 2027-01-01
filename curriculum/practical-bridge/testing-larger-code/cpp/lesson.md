# Testing larger code

A small program you can try out by hand. In a large one, you change a function on Monday, and on Friday somebody finds
that the monthly report is wrong. Between the two are three other functions and a file. Nobody can try out everything
after every change. A test program can, in two seconds, and that is what makes it possible to change old code without
fear.

**What you need first:** templates and lambdas, from the stage Modern C++, and exceptions. Not there yet? Do the C version
of this lesson now. It has the same ideas, and a similar exercise.

`assert` has taken you this far. It has two weaknesses in a larger test: it stops at the first failure, and it does
not say what the value was.

## A framework in thirty lines

Here is a function and its tests. One test fails. Look for the mistake in the function, and then see how much the
output tells you.

```cpp run
#include <iostream>
#include <source_location>
#include <string>
#include <vector>

// Rounds cents to the nearest 5, for paying in cash. 12 becomes 10, 13
// becomes 15.
int round_cash(int cents) {
    return (cents + 2) / 5 * 5;
}

struct Test {
    std::string name;
    void (*run)();
};

int failures = 0;

template <typename Got, typename Want>
void check_equal(const Got& got, const Want& want,
        std::source_location where = std::source_location::current()) {
    if (!(got == want)) {
        failures++;
        std::cout << "    line " << where.line() << ": got " << got
                  << ", expected " << want << "\n";
    }
}

const std::vector<Test> tests = {
    {"rounds to the nearest 5", [] {
        check_equal(round_cash(12), 10);
        check_equal(round_cash(13), 15);
        check_equal(round_cash(15), 15);
    }},
    {"leaves nothing as it is", [] {
        check_equal(round_cash(0), 0);
    }},
    {"rounds money back in the same way", [] {
        check_equal(round_cash(-12), -10);
        check_equal(round_cash(-13), -15);
    }},
};

int main() {
    for (const Test& test : tests) {
        std::cout << test.name << "\n";
        try {
            test.run();
        } catch (const std::exception& error) {
            failures++;
            std::cout << "    threw: " << error.what() << "\n";
        }
    }
    std::cout << failures << " failed\n";
}
```

```output
rounds to the nearest 5
leaves nothing as it is
rounds money back in the same way
    line 40: got -10, expected -15
1 failed
```

Three things carry it.

- `check_equal` is a template, so it compares and prints anything that has `==` and `<<`.
- `std::source_location::current()` as a **default argument** is the place of the caller. So the message shows the
  line of the check, without a macro.
- The tests are a table: a name and a function. `[] { ... }` is a **lambda**, a function without a name, written where
  it is needed. An exception ends only its own test.

A failure does not stop the others. You see the whole picture: positive amounts work, `-12` works, `-13` does not.
That is already half of the search. Adding 2 moves a negative number towards zero, so it is rounded in the wrong
direction. With only `-12` in the test, you would have believed that negative amounts are fine. A real test program
ends with `return failures > 0;`, so that the build notices. (Here it returns 0 to show you its output in peace.)

In a project you will find GoogleTest, Catch2 or doctest. They have more kinds of checks, and inside they are what you
see above.

## A good test

- **Its name says what must hold.** When it fails in a year, the name is all that you read.
- **It asks for behaviour, not for the way there.** Test what `round_cash` returns and not whether it calls some
  helper. Then you can rewrite the inside, and the tests stay. For the same reason, test a class through its public
  functions.
- **It has edges.** Zero, one, negative, the first and the last, empty, full. The ordinary case works in most programs
  that are wrong.
- **It is independent.** Every test sets up what it needs, and may run alone or in another order.

When somebody reports a bug, write the test first and watch it fail. Then repair the code. So you know that the test
sees the bug, and it will not come back unnoticed.

## Small and large

| | Unit test | Integration test |
| --- | --- | --- |
| runs | one function or one class | several parts together, up to the whole program |
| finds | wrong calculations, edges | parts that misunderstand each other, wrong files, wrong order |
| when it fails | you know nearly the line | you know that something is wrong |
| speed | thousands in a second | a few in a second |

You need both. Take many small ones, and a few large ones for the most important paths. The checks in this app are
integration tests: input in, output compared. You have seen their weakness yourself. They say *that* it is wrong, and
not where.

In a project, the code to be tested is a library. `main.cpp` has only `main`. Then the program and the test program
can both link to it. In CMake:

```cmake
enable_testing()
add_executable(cash_test cash_test.cpp)
target_link_libraries(cash_test PRIVATE cash)
add_test(NAME cash COMMAND cash_test)
```

`ctest --test-dir build` then runs all of them, and calls a test failed if it does not return 0.

## Fakes

How do you test a parking meter that charges by the hour? Not by waiting an hour. The class must not ask the real
clock itself. Let it be **given** a clock:

```cpp run
#include <chrono>
#include <functional>
#include <iostream>
#include <utility>

using std::chrono::seconds;

class Meter {
public:
    using Clock = std::function<seconds()>;

    explicit Meter(Clock now) : now_(std::move(now)), started_(now_()) {}

    // 150 cents for each hour that has begun.
    int price() const {
        auto parked = now_() - started_;
        return static_cast<int>((parked.count() + 3599) / 3600) * 150;
    }

private:
    Clock now_;
    seconds started_;
};

int main() {
    seconds fake_time(1000);
    Meter meter([&fake_time] { return fake_time; });
    fake_time += seconds(3600);
    std::cout << "after 60:00 minutes: " << meter.price() << "\n";
    fake_time += seconds(1);
    std::cout << "after 60:01 minutes: " << meter.price() << "\n";
}
```

```output
after 60:00 minutes: 150
after 60:01 minutes: 300
```

(`std::move` hands the clock over instead of copying it.) `std::function<seconds()>` holds anything that can be called
without arguments and returns seconds. The real program hands in the clock of the system. The test hands in a
**fake**, a simple replacement that it controls. `[&fake_time]` lets the lambda see the variable outside. Now the
second at which the price jumps can be tested, in no time and with the same result on every day. A place where you can
put in something else is called a **seam**. The usual ones are the clock, random numbers, the network, the disk, and
everything that costs money.

Do not fake your own simple classes. A test in which everything is fake tests only the fakes.

## Optional: let the machine think of the inputs

The exercise does not need this section.

You test the cases that you think of. Bugs live in the others. **Fuzzing** means: throw random inputs at the code,
very many, and look for a rule that is broken. You do not need the right answer for each input. You need something
that must **always** hold.

`split` cuts a line at its commas, and `join` puts it together again. The rule is plain: both together give back the
original.

```cpp crash
#include <cstdlib>
#include <iostream>
#include <random>
#include <sstream>
#include <string>
#include <vector>

std::vector<std::string> split(const std::string& line) {
    std::vector<std::string> parts;
    std::istringstream in(line);
    std::string part;
    while (std::getline(in, part, ',')) {
        parts.push_back(part);
    }
    return parts;
}

std::string join(const std::vector<std::string>& parts) {
    std::string line;
    for (std::size_t i = 0; i < parts.size(); i++) {
        line += (i > 0 ? "," : "") + parts[i];
    }
    return line;
}

int main() {
    std::mt19937 random(1);
    for (int round = 0; round < 100000; round++) {
        std::string line;
        const int length = static_cast<int>(random() % 8);
        for (int i = 0; i < length; i++) {
            line += "ab,"[random() % 3];
        }
        std::string back = join(split(line));
        if (back != line) {
            std::cerr << "round " << round << ": \"" << line
                      << "\" came back as \"" << back << "\"\n";
            std::abort();
        }
    }
    std::cout << "nothing found\n";
}
```

```
round 6: ",b,," came back as ",b,"
```

The last comma is lost. `std::getline` does not report an empty part at the very end, so `a,` and `a` look the same,
and a table loses its last empty column. Would you have tested that? The fuzzer did not think of it either. It only
tried often enough. Three things make this work:

- **A fixed start for the random numbers**, `std::mt19937 random(1)`. A failure that you cannot repeat is worth
  little.
- **Inputs near the problem.** With all letters and few commas, it would have taken much longer. Short lines also make
  a failure easy to read.
- **Sanitizers on.** Then a crash or an overflow counts as a broken rule as well, without a word from you.

Real fuzzers are cleverer. libFuzzer, which comes with Clang, and AFL++ watch which lines of your code an input
reaches, and change the inputs that found something new. They run for hours on programs that read files or data from
the network, and find bugs in software that has been in use for twenty years. When a fuzzer finds something, put that
input into your ordinary tests.

## Remember

- A check that goes on after a failure and shows both values and the line: that is a framework.
- Test what a function or a class promises, with its edges. For each bug, first a test that fails.
- Many unit tests, a few integration tests. Keep `main.cpp` empty of logic, so that tests can link to the rest.
- Hand in the clock and the outside world. A test then puts in a fake.
- Optional, fuzzing: random inputs, a rule that always holds, a fixed seed, and the sanitizers on.
