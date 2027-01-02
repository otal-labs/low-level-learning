# Cache-friendly code

You have learned to count steps, and to prefer the algorithm with fewer of them. Here are two loops with exactly the
same number of steps. They add up the same numbers. One of them takes more than twenty times as long as the other.

```cpp run
#include <chrono>
#include <iostream>
#include <vector>

constexpr int side = 2048;

double seconds_since(std::chrono::steady_clock::time_point start) {
    const auto now = std::chrono::steady_clock::now();
    return std::chrono::duration<double>(now - start).count();
}

int main() {
    // One vector for all rows. The cell (row, column) is at row * side +
    // column.
    std::vector<int> field(side * side);
    for (int row = 0; row < side; row++) {
        for (int column = 0; column < side; column++) {
            field[row * side + column] = row + column;
        }
    }

    auto start = std::chrono::steady_clock::now();
    long long by_rows = 0;
    for (int row = 0; row < side; row++) {
        for (int column = 0; column < side; column++) {
            by_rows += field[row * side + column];
        }
    }
    double rows = seconds_since(start);

    start = std::chrono::steady_clock::now();
    long long by_columns = 0;
    for (int column = 0; column < side; column++) {
        for (int row = 0; row < side; row++) {
            by_columns += field[row * side + column];
        }
    }
    double columns = seconds_since(start);

    std::cout << "the same sum: " << (by_rows == by_columns ? "yes" : "no")
              << "\n";
    std::cout << "rows    " << rows << " s\n";
    std::cout << "columns " << columns << " s\n";
}
```

The sanitizers of this app slow both loops down and hide much of the difference. So save it as `rows.cpp`, set `side`
to 8192, and measure the right way, with `g++ -std=c++20 -O2 rows.cpp -o rows`. On one laptop:

```
rows    0.019 s
columns 0.440 s
```

The only difference is the order in which memory is visited.

## Memory is far away

A processor can add two numbers in a fraction of a nanosecond. To get a number out of the main memory takes about a
hundred nanoseconds, time for hundreds of additions. So the processor keeps copies of what it used recently in small,
fast memories of its own, the **caches**. Roughly, on a computer of today:

| Where | Size | One read |
| --- | --- | --- |
| level 1 cache | 48 kB | 1 ns |
| level 2 cache | 1 MB | 4 ns |
| level 3 cache | 8 MB and more | 15 ns |
| main memory | gigabytes | 100 ns |

You do not control them. No instruction of C++ says "put this into the cache". But you decide what your program
touches, and in which order, and that decides everything.

(On Linux, `getconf -a | grep CACHE` shows the sizes of yours.)

## Lines of 64 bytes

The most important fact is this: memory never arrives as single bytes. It comes in pieces of 64 bytes, called **cache
lines**. If you read one int, you get the whole line that it is in, with fifteen others.

```memory
{"title": "`field`, row 0, in cache lines", "areas": [
  {"name": "one line", "row": true, "cells": [{"value": "0"}, {"value": "1"}, {"value": "2"}, {"label": "...", "value": "..."}, {"label": "15", "value": "15"}]},
  {"name": "the next", "row": true, "cells": [{"label": "16", "value": "16"}, {"label": "17", "value": "17"}, {"label": "...", "value": "..."}, {"label": "31", "value": "31"}]}
]}
```

By rows, the first int of a line has to be fetched, and the next fifteen are already there. The processor even notices
that you are walking straight on, and fetches the following lines before you ask. By columns, each step jumps one
whole row ahead, 32768 bytes. Every read needs another line, and uses 4 of its 64 bytes. When the loop comes back for
the second column, those lines have long been replaced by others. The price is paid again.

So the first rule: **walk through memory in the order in which it lies there.** For a field in one vector, that means:
rows outside, columns inside.

## Put together what is used together

A post office has four million parcels, and wants to know the total weight.

```cpp
struct Parcel {
    char address[52];
    int weight;
    long id;
};
std::vector<Parcel> parcels(4'000'000);
```

One parcel has 64 bytes, a whole line. The loop needs 4 bytes of each, so 15 of 16 bytes travel for nothing. Now turn
it round. Instead of an array of structs, make a struct of arrays:

```cpp
struct Parcels {
    std::vector<std::array<char, 52>> addresses;
    std::vector<int> weights;
    std::vector<long> ids;
};
```

Now the weights lie side by side, sixteen in each line. The same sum:

```
array of structs   0.0067 s
struct of arrays   0.0008 s
```

Games, databases and scientific programs are built around this. But it is no law. If you always need a parcel with
**all** of its parts, the first form is better, because then everything you need is in one line. The question is
always: which values does the hot loop use? Those belong together. And without a hot loop, take the form that reads
best.

## Following pointers

A linked list and an array hold the same four million numbers. Walk through both:

```
array                                         0.0008 s
list, nodes in the order of memory            0.0035 s
list, nodes scattered over memory             0.4254 s
```

The scattered list is what you get in a program that has been running for a while, or simply after `list.sort()`,
which changes the order of the nodes and moves none of them. Every node is somewhere else, so nearly every step waits
for main memory. And the processor cannot fetch ahead, because the address of the next node is written in the one it
is waiting for.

Counting steps says that inserting in the middle of a list is cheap and in the middle of an array is expensive. On
paper that is right. In practice the array often wins until it is quite large, since moving a few kilobytes is quicker
than a handful of trips to memory. Take `std::vector` unless a measurement tells you otherwise.

## Neighbours that disturb each other

The last one concerns threads. Two threads count, each in its own variable. They share nothing, or so it seems:

```cpp
struct Near  { long a = 0; long b = 0; };
struct Apart { alignas(64) long a = 0; alignas(64) long b = 0; };
```

Each thread adds one, a hundred million times. (The variables are `volatile`, or the compiler would make one addition
of it.)

```
near    0.193 s
apart   0.043 s
```

In the first struct, `a` and `b` lie in the same cache line. Only one core may write to a line at a time. So the line
is passed back and forth between them, although neither wants the other's variable. This is called **false sharing**.
`alignas(64)` puts each variable on a line of its own. The struct grows from 16 to 128 bytes, which is why you do this
only for the few variables that threads really write all the time.

## How to find out

Slow because of memory and slow because of too many steps look the same in a profile: the time is in that function. A
hint: a simple loop over a lot of data that takes much longer than its number of steps explains.
`perf stat -e cache-misses,instructions ./app` counts both, where the processor allows it. Then change the order or
the layout and measure again. As always, first make sure that the loop matters at all.

## Remember

- Memory comes in lines of 64 bytes. A read is cheap if its line is already there.
- Walk through memory in order. For a two-dimensional field: rows outside, columns inside.
- Put values together that the hot loop uses together. That may mean one array for each member.
- Arrays beat linked structures for walking, often by far more than counting steps suggests.
- Threads that write to neighbouring variables slow each other down. Give each its own line.
