# Profiling

A program is too slow. You read it and see a function that looks clumsy, so you spend a day on it. It gets no faster.
That happens to everybody, because people are bad at guessing where a program spends its time. The rule that saves the
day: **measure first.** This lesson is about how.

## Make your guess

This program makes up random words, writes them in small letters and counts how often each one occurs. Read it, and
write down which function you would improve.

```cpp run
#include <cctype>
#include <iostream>
#include <string>
#include <vector>

constexpr int draws = 2000;
constexpr int different = 500;

struct Word {
    std::string text;
    int count;
};

// Returns the place of the word, or -1.
int find_word(const std::vector<Word>& words, const std::string& text) {
    for (std::size_t i = 0; i < words.size(); i++) {
        if (words[i].text == text) {
            return static_cast<int>(i);
        }
    }
    return -1;
}

std::string clean(std::string text) {
    for (char& c : text) {
        c = static_cast<char>(std::tolower(static_cast<unsigned char>(c)));
    }
    return text;
}

void add_word(std::vector<Word>& words, const std::string& raw) {
    std::string text = clean(raw);
    int i = find_word(words, text);
    if (i == -1) {
        words.push_back({text, 1});
    } else {
        words[i].count++;
    }
}

std::string make_word(unsigned& seed) {
    seed = seed * 1103515245u + 12345u;
    return "Word" + std::to_string((seed >> 16) % different);
}

int main() {
    std::vector<Word> words;
    unsigned seed = 1;
    for (int i = 0; i < draws; i++) {
        add_word(words, make_word(seed));
    }
    const Word* best = &words[0];
    for (const Word& word : words) {
        if (word.count > best->count) {
            best = &word;
        }
    }
    std::cout << words.size() << " words, " << best->text << " "
              << best->count << " times\n";
}
```

```output
495 words, word133 12 times
```

There are at least three suspects. `make_word` builds a new string each time, out of two others. `clean` gets a copy
of its text and returns another. And `find_word` walks through a list.

## The clock

For the rest you need a terminal. Save the program as `words.cpp`, and make it work harder: `draws` 100000 and
`different` 20000. A run has to take at least a second, or you measure noise.

```
$ g++ -std=c++20 -O2 -g words.cpp -o words
$ time ./words
19856 words, word4754 16 times

real	0m1.082s
user	0m1.076s
sys	0m0.005s
```

`real` is the time on the wall. `user` is the time the processor spent in your program, and `sys` what the system did
for it. If `real` is much larger than both together, the program was waiting, for a disk or a network, and faster code
will not help.

Run it a few times. Three runs gave 1.08, 1.21 and 1.11 seconds. Other programs disturb the measurement, and they can
only make it longer. So take the smallest number, and do not get excited about a change that is smaller than the
difference between two runs.

Never measure with a sanitizer. This program takes more than 15 seconds with it. And never without optimisation.
Without `-O2`, the same program needs 9 seconds. That is far more than in C, because C++ code is full of small
functions: `words[i]`, `==`, `begin()`. With `-O2` the compiler puts their bodies directly into the loop, and they
cost nothing. Without it, every one of them is a real call.

In CMake, `-DCMAKE_BUILD_TYPE=Release` or `RelWithDebInfo` does it. "C++ is slow" often means "somebody forgot the
build type".

## Where?

`time` says how long, and not where. A **profiler** does. `perf` stops the program some thousand times per second and
writes down which function it is in. Where it stands most often, most time is spent.

```
$ perf record -g ./words
$ perf report --no-children
```

You need not have `perf` to go on. This is what it said, with the long types shortened. The library's names may differ
on another computer:

```
66.24%  find_word(std::vector<Word> const&, std::string const&)
30.22%  __memcmp_evex_movbe
 2.89%  memcmp@plt
 0.32%  add_word(std::vector<Word>&, std::string const&)
```

`memcmp` is how two strings are compared, and only `find_word` does that here. So all of it together is **find_word**,
99 percent. All the strings that are built and copied do not even appear. If you had spent the day on them, you would
have gained nothing that a clock can show.

(To do this yourself: `perf` belongs to the kernel you run. On Ubuntu, `sudo apt install linux-tools-$(uname -r)` brings
the right one, on Debian `sudo apt install linux-perf`, and on Arch `sudo pacman -S perf`. If it says `Access to performance monitoring and observability operations is limited`, put `sudo` in
front of both lines. Build the program with two more flags: `-fno-inline-functions` keeps functions of this size apart, and
`-fno-omit-frame-pointer` lets `perf` follow who called whom.)

<!-- mac: there is no `perf`. `sample words 5` in a second terminal looks at the running program for five seconds and prints the same kind of list. -->
<!-- windows: there is no `perf`. Read the list here, and measure with a clock in the program, as above. -->

## Self and total

Each stop has a whole call stack, not only the function at the top. So a function has two numbers. **Self**: how often
it was at the top itself. **Total**: how often it was anywhere in the stack, that is, with everything it called.
`main` always has a total near 100 percent and hardly any self.

A **flame graph** draws both. Every box is a function, and its width is its total. What it called stands on top of it:

```
┌──────────────────────┐
│        memcmp        │
├──────────────────────┴────────────────────────────────────────────┐
│                             find_word                             │
├───────────────────────────────────────────────────────────────────┤
│                             add_word                              │
├───────────────────────────────────────────────────────────────────┤
│                               main                                │
└───────────────────────────────────────────────────────────────────┘
```

From left to right is **not** time. The boxes are only sorted by name. How to read it: look for a wide box with
nothing on top, or a wide part of a box without a cover. There the processor is really working. Here it is `memcmp`
and the uncovered part of `find_word`. A tall tower that is narrow is harmless, however frightening it looks. In C++
the towers are tall, because the library has many layers.

## Change one thing, and measure again

The function compares a word with up to 20000 others. A `std::unordered_map` finds it in about one step. With it,
`add_word` is one line, and `find_word` is gone:

```cpp
void add_word(std::unordered_map<std::string, int>& counts,
        const std::string& raw) {
    counts[clean(raw)]++;
}
```

```
before   1.08 s
after    0.01 s
```

A hundred times faster, from one change that the profile had pointed at. The new profile looks quite different:

```
20.19%  make_word(unsigned int&)
17.00%  std::__detail::_Map_base<…>::operator[](…)
15.48%  tolower
12.82%  clean(std::string)
```

Now the old suspects are at the top. They were real after all, but they were a hundredth of the time. Would you go on?
At ten milliseconds, probably not. **Stop when it is fast enough.** Each improvement makes the code a little harder to
read, and that is a price too.

There is a simple law behind this. If a part takes 5 percent of the time, making it infinitely fast gains 5 percent.
So always look at the widest box first.

## When a measurement lies

Sometimes you want to time one piece from inside. `std::chrono` has a clock for that:

```cpp
auto start = std::chrono::steady_clock::now();
long sum = 0;
for (int i = 0; i < 500'000'000; i++) {
    sum += i % 7;
}
std::chrono::duration<double> passed = std::chrono::steady_clock::now()
    - start;
std::cout << passed.count() << " s\n";
```

With `-O0`, this took 0.343 seconds. With `-O2`, 0.00000012. Half a billion steps in no time? No. Nobody used `sum`,
so the compiler removed the loop. If a result looks too good, make sure that the work was done: print the result, or
use it in some other way.

Also use data like the real ones. With 500 different words, this vector was fast enough, and nobody would have
complained. It became slow with the size.

## Remember

- Measure first, with `-O2` and without sanitizers, on data of real size. Take the smallest of several runs.
- `time` says how long. `perf record -g` and `perf report` say where.
- Self is the function's own work, total includes what it calls. In a flame graph look for wide boxes with nothing on
  top.
- Change the biggest thing, measure the same case again, and stop when it is fast enough.
- Use the result of what you time, or there may be nothing to time.
