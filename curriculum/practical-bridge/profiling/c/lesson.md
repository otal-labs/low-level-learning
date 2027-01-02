# Profiling

A program is too slow. You read it and see a function that looks clumsy, so you spend a day on it. It gets no faster.
That happens to everybody, because people are bad at guessing where a program spends its time. The rule that saves the
day: **measure first.** This lesson is about how.

## Make your guess

This program makes up random words, writes them in small letters and counts how often each one occurs. Read it, and
write down which function you would improve.

```c run
#include <ctype.h>
#include <stdio.h>
#include <string.h>

#define DRAWS 2000
#define DIFFERENT 500

struct word {
    char text[16];
    int count;
};

struct table {
    struct word words[DIFFERENT];
    int count;
};

// Returns the place of the word, or where a new one belongs.
static int find_word(const struct table *t, const char *text) {
    for (int i = 0; i < t->count; i++) {
        if (strcmp(t->words[i].text, text) == 0) {
            return i;
        }
    }
    return t->count;
}

static void clean(char *text) {
    for (size_t i = 0; i < strlen(text); i++) {
        text[i] = (char)tolower((unsigned char)text[i]);
    }
}

static void add_word(struct table *t, char *text) {
    clean(text);
    int i = find_word(t, text);
    if (i == t->count) {
        strcpy(t->words[i].text, text);
        t->count++;
    }
    t->words[i].count++;
}

static void make_word(unsigned *seed, char *text) {
    *seed = *seed * 1103515245u + 12345u;
    snprintf(text, 16, "Word%u", (*seed >> 16) % DIFFERENT);
}

int main(void) {
    static struct table t;
    unsigned seed = 1;
    for (int i = 0; i < DRAWS; i++) {
        char text[16];
        make_word(&seed, text);
        add_word(&t, text);
    }
    int best = 0;
    for (int i = 0; i < t.count; i++) {
        if (t.words[i].count > t.words[best].count) {
            best = i;
        }
    }
    printf("%d words, %s %d times\n", t.count, t.words[best].text,
        t.words[best].count);
    return 0;
}
```

```output
495 words, word133 12 times
```

There are at least three suspects. `clean` calls `strlen` again for every letter. `snprintf` has to understand a
format each time. And `find_word` walks through a list.

## The clock

For the rest you need a terminal. Save the program as `words.c`, and make it work harder: `DRAWS` 100000 and
`DIFFERENT` 20000. A run has to take at least a second, or you measure noise.

```
$ gcc -O2 -g words.c -o words
$ time ./words
19856 words, word4754 16 times

real	0m1.601s
user	0m1.598s
sys	0m0.002s
```

`real` is the time on the wall. `user` is the time the processor spent in your program, and `sys` what the system did
for it. If `real` is much larger than both together, the program was waiting, for a disk or a network, and faster code
will not help.

Run it a few times. Three runs gave 1.60, 1.70 and 1.69 seconds. Other programs disturb the measurement, and they can
only make it longer. So take the smallest number, and do not get excited about a change that is smaller than the
difference between two runs.

Two things make a measurement worthless. A sanitizer: this program needs nine seconds with it. And a missing `-O2`,
because nobody ships a program without it. It tells the compiler to make the program fast. Without it, every line does
exactly what it says, which is good for debugging and nothing else.

How much does it bring? In a program that calculates in its own loops, often several times the speed. Here the best
run was 1.44 seconds without and 1.47 with. Nothing. Keep that in mind. It is a hint about where the time goes.

## Where?

`time` says how long, and not where. A **profiler** does. `perf` stops the program some thousand times per second and
writes down which function it is in. Where it stands most often, most time is spent.

```
$ perf record -g ./words
$ perf report --no-children
```

You need not have `perf` to go on. This is what it said, and the library's names may differ on another computer:

```
54.81%  find_word
33.00%  __strcmp_evex
12.19%  strcmp@plt
 0.00%  …
```

`strcmp` is called only by `find_word`. So all of it together is **find_word**, practically 100 percent. `clean` with
its silly `strlen` does not even appear. If you had improved it, you would have gained nothing that a clock can show.

And here is why `-O2` did not help: the time is spent in comparing words, 100000 times up to 20000 of them, about a
billion comparisons. The compiler can make a step quicker. It cannot see that most of the steps are unnecessary.

(To do this yourself: `perf` belongs to the kernel you run. On Ubuntu, `sudo apt install linux-tools-$(uname -r)` brings
the right one, on Debian `sudo apt install linux-perf`, and on Arch `sudo pacman -S perf`. If it says `Access to performance monitoring and observability operations is limited`, put `sudo` in
front of both lines. Build the program with two more flags: `-fno-inline` keeps small functions apart, and
`-fno-omit-frame-pointer` lets `perf` follow who called whom.)

<!-- mac: there is no `perf`. `sample words 5` in a second terminal looks at the running program for five seconds and prints the same kind of list. -->
<!-- windows: there is no `perf`. Read the list here, and measure with a clock in the program, as above. -->

## Self and total

Each stop has a whole call stack, not only the function at the top. So a function has two numbers. **Self**: how often
it was at the top itself. **Total**: how often it was anywhere in the stack, that is, with everything it called.
`main` always has a total near 100 percent and hardly any self.

A **flame graph** draws both. Every box is a function, and its width is its total. What it called stands on top of it:

```
┌───────────────────────────────┐
│            strcmp             │
├───────────────────────────────┴───────────────────────────────────┐
│                             find_word                             │
├───────────────────────────────────────────────────────────────────┤
│                             add_word                              │
├───────────────────────────────────────────────────────────────────┤
│                               main                                │
└───────────────────────────────────────────────────────────────────┘
```

From left to right is **not** time. The boxes are only sorted by name. How to read it: look for a wide box with
nothing on top, or a wide part of a box without a cover. There the processor is really working. Here it is `strcmp`
and the uncovered part of `find_word`. A tall tower that is narrow is harmless, however frightening it looks.

## Change one thing, and measure again

A hash table finds a word in about one step instead of 10000. With that, and nothing else changed:

```
before   1.47 s
after    0.01 s
```

More than a hundred times faster, from one change in one function, which the profile had pointed at. The new profile
looks quite different:

```
34.06%  __printf_buffer
10.15%  clean
 7.56%  _itoa_word
```

Now `snprintf` is first and `clean` second. The old suspects were real after all, but they were a hundredth of the
time. Would you go on? At ten milliseconds, probably not. **Stop when it is fast enough.** Each improvement makes the
code a little harder to read, and that is a price too.

There is a simple law behind this. If a part takes 5 percent of the time, making it infinitely fast gains 5 percent.
So always look at the widest box first.

## When a measurement lies

Sometimes you want to time one piece from inside. `clock_gettime` tells the time in nanoseconds:

```c
struct timespec start, end;              // from <time.h>
clock_gettime(CLOCK_MONOTONIC, &start);
long sum = 0;
for (int i = 0; i < 500000000; i++) {
    sum += i % 7;
}
clock_gettime(CLOCK_MONOTONIC, &end);
```

With `-O0`, this took 0.399 seconds. With `-O2`, 0.000001. Half a billion steps in a microsecond? No. Nobody used
`sum`, so the compiler removed the loop. If a result looks too good, make sure that the work was done: print the
result, or use it in some other way.

Also use data like the real ones. With 500 different words, this list was fast enough, and nobody would have
complained. It became slow with the size.

## Remember

- Measure first, with `-O2` and without sanitizers, on data of real size. Take the smallest of several runs.
- `time` says how long. `perf record -g` and `perf report` say where.
- Self is the function's own work, total includes what it calls. In a flame graph look for wide boxes with nothing on
  top.
- Change the biggest thing, measure the same case again, and stop when it is fast enough.
- A better algorithm beats a better compiler flag.
