# Testing larger code

A small program you can try out by hand. In a large one, you change a function on Monday, and on Friday somebody finds
that the monthly report is wrong. Between the two are three other functions and a file. Nobody can try out everything
after every change. A test program can, in two seconds, and that is what makes it possible to change old code without
fear.

`assert` has taken you this far. It has two weaknesses in a larger test: it stops at the first failure, and it does
not say what the value was.

## A framework in twenty lines

Here is a function and its tests. One test fails. Look for the mistake in the function, and then see how much the
output tells you.

```c run
#include <stdio.h>

// Rounds cents to the nearest 5, for paying in cash. 12 becomes 10, 13
// becomes 15.
static int round_cash(int cents) {
    return (cents + 2) / 5 * 5;
}

static int checks = 0;
static int failures = 0;

static void check_equal(int got, int want, const char *what, int line) {
    checks++;
    if (got != want) {
        failures++;
        printf("line %d: %s is %d, expected %d\n", line, what, got, want);
    }
}

#define CHECK_EQUAL(expression, want) \
    check_equal((expression), (want), #expression, __LINE__)

static void test_round_up_and_down(void) {
    CHECK_EQUAL(round_cash(12), 10);
    CHECK_EQUAL(round_cash(13), 15);
    CHECK_EQUAL(round_cash(15), 15);
}

static void test_nothing_to_round(void) {
    CHECK_EQUAL(round_cash(0), 0);
}

static void test_money_back(void) {
    CHECK_EQUAL(round_cash(-12), -10);
    CHECK_EQUAL(round_cash(-13), -15);
}

int main(void) {
    test_round_up_and_down();
    test_nothing_to_round();
    test_money_back();
    printf("%d checks, %d failed\n", checks, failures);
    return 0;
}
```

```output
line 35: round_cash(-13) is -10, expected -15
6 checks, 1 failed
```

The macro is what makes this comfortable. A `#define` can have parameters. They are put in as text, before the program
is compiled. `#expression` turns the expression into text, so the message can show the call. `__LINE__` is the number
of the line where the macro is used. A function alone could know neither.

A failure does not stop the others. You see the whole picture: positive amounts work, `-12` works, `-13` does not.
That is already half of the search. Adding 2 moves a negative number towards zero, so it is rounded in the wrong
direction. With only `-12` in the test, you would have believed that negative amounts are fine. A real test program
ends with `return failures > 0;`, so that the build notices. (Here it returns 0 to show you its output in peace.)

There are ready-made frameworks, like Unity or cmocka. They have more kinds of checks, and inside they are what you
see above.

## A good test

- **It has a name that says what must hold**, like `test_money_back`. When it fails in a year, the name is all that
  you read.
- **It asks for behaviour, not for the way there.** Test what `round_cash` returns and not whether it calls some
  helper. Then you can rewrite the inside, and the tests stay.
- **It has edges.** Zero, one, negative, the first and the last, empty, full. The ordinary case works in most programs
  that are wrong.
- **It is independent.** Every test sets up what it needs, and may run alone or in another order.

When somebody reports a bug, write the test first and watch it fail. Then repair the code. So you know that the test
sees the bug, and it will not come back unnoticed.

## Small and large

| | Unit test | Integration test |
| --- | --- | --- |
| runs | one function or one file | several parts together, up to the whole program |
| finds | wrong calculations, edges | parts that misunderstand each other, wrong files, wrong order |
| when it fails | you know nearly the line | you know that something is wrong |
| speed | thousands in a second | a few in a second |

You need both. Take many small ones, and a few large ones for the most important paths. The checks in this app are
integration tests: input in, output compared. You have seen their weakness yourself. They say *that* it is wrong, and
not where.

In a project, the code to be tested lies in its own `.c` files. `main.c` has only `main`. Then the program and the
test program can both link to the same object files. In CMake this is one library, two programs, and one line that
registers the test:

```cmake
enable_testing()
add_executable(cash_test cash_test.c)
target_link_libraries(cash_test PRIVATE cash)
add_test(NAME cash COMMAND cash_test)
```

`ctest --test-dir build` then runs all of them, and calls a test failed if it does not return 0.

## Fakes

How do you test a parking meter that charges by the hour? Not by waiting an hour. The function must not ask the real
clock itself. Let it be **given** a clock:

```c run
#include <stdio.h>
#include <time.h>

struct meter {
    long (*now)(void); // a pointer to a function that returns seconds
    long started;
};

static void start(struct meter *m) {
    m->started = m->now();
}

// 150 cents for each hour that has begun.
static int price(const struct meter *m) {
    long parked = m->now() - m->started;
    return (int)((parked + 3599) / 3600) * 150;
}

long real_now(void) {
    return (long)time(NULL);
}

static long fake_time = 1000;

static long fake_now(void) {
    return fake_time;
}

int main(void) {
    struct meter m = {.now = fake_now};
    start(&m);
    fake_time += 3600;
    printf("after 60:00 minutes: %d\n", price(&m));
    fake_time += 1;
    printf("after 60:01 minutes: %d\n", price(&m));
    return 0;
}
```

```output
after 60:00 minutes: 150
after 60:01 minutes: 300
```

The real program uses `{.now = real_now}`. The test puts in a **fake**, a simple replacement that it controls. Now the
second at which the price jumps can be tested, in no time and with the same result on every day. A place where you can
put in something else is called a **seam**. The usual ones are the clock, random numbers, the network, the disk, and
everything that costs money.

Do not fake your own simple functions. A test in which everything is fake tests only the fakes.

## Let the machine think of the inputs

You test the cases that you think of. Bugs live in the others. **Fuzzing** means: throw random inputs at the code,
very many, and look for a rule that is broken. You do not need the right answer for each input. You need something
that must **always** hold.

This pair writes text in a shorter form: `aaab` becomes `a3b1`. The rule is plain: packing and unpacking gives back
the original.

```c crash
#include <assert.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

static void pack(const char *text, char *out) {
    while (*text != '\0') {
        int run = 1;
        while (text[run] == text[0]) {
            run++;
        }
        out += sprintf(out, "%c%d", text[0], run);
        text += run;
    }
    *out = '\0';
}

static void unpack(const char *packed, char *out) {
    for (; packed[0] != '\0' && packed[1] != '\0'; packed += 2) {
        int run = packed[1] - '0';
        memset(out, packed[0], (size_t)run);
        out += run;
    }
    *out = '\0';
}

int main(void) {
    srand(1);
    for (int round = 0; round < 100000; round++) {
        char text[31];
        int length = rand() % 31;
        for (int i = 0; i < length; i++) {
            text[i] = "ab"[rand() % 2];
        }
        text[length] = '\0';

        char packed[100];
        char back[2000];
        pack(text, packed);
        unpack(packed, back);
        if (strcmp(text, back) != 0) {
            fprintf(stderr, "round %d: %s\npacked:   %s\nunpacked: %s\n",
                round, text, packed, back);
            abort();
        }
    }
    printf("nothing found\n");
    return 0;
}
```

```
round 8: aabaabbbababbbbbbbbbbabbaba
packed:   a2b1a2b3a1b1a1b10a1b2a1b1a1
unpacked: aabaabbbabab000000000000000000000000000000000000000000000000011111…
```

It took nine rounds, less than a blink.

A run of ten or more letters needs two digits, and `unpack` reads only one. Would you have tested that? The fuzzer did
not think of it either. It only tried often enough. Three things make this work:

- **A fixed start for the random numbers**, `srand(1)`. A failure that you cannot repeat is worth little.
- **Inputs near the problem.** With 26 letters instead of two, a run of ten would never have come up.
- **Sanitizers on.** Then a crash or an overflow counts as a broken rule as well, without a word from you.

Real fuzzers are cleverer. libFuzzer, which comes with Clang, and AFL++ watch which lines of your code an input
reaches, and change the inputs that found something new. They run for hours on programs that read files or data from
the network, and find bugs in software that has been in use for twenty years. When a fuzzer finds something, put that
input into your ordinary tests.

## Remember

- A check that goes on after a failure and shows expression, value and line: that is a framework.
- Test what a function promises, with its edges. For each bug, first a test that fails.
- Many unit tests, a few integration tests. Keep `main.c` empty of logic, so that tests can link to the rest.
- Hand in the clock and the outside world. A test then puts in a fake.
- Fuzzing: random inputs, a rule that always holds, a fixed seed, and the sanitizers on.
