# Dynamic programming

You lay a garden path with slabs that are 1, 2 or 3 steps long. In how many ways can you fill a path of 4 steps? 1+1+2
is one, 2+1+1 is another, 3+1 is a third. By hand you soon lose track. Recursion makes it short, and then something goes
badly wrong.

Think about the **last** slab. It is 1, 2 or 3 long. What is in front of it is a path that is 1, 2 or 3 steps shorter,
filled in any way you like. So:

```
ways(n) = ways(n - 1) + ways(n - 2) + ways(n - 3)
```

A path of length 0 can be filled in one way, by doing nothing. A negative length, in no way.

```c run
#include <stdio.h>

long long calls = 0;

long long ways(int length) {
    calls++;
    if (length < 0) {
        return 0;
    }
    if (length == 0) {
        return 1;
    }
    return ways(length - 1) + ways(length - 2) + ways(length - 3);
}

int main(void) {
    for (int length = 4; length <= 24; length += 5) {
        calls = 0;
        long long result = ways(length);
        printf("%2d: %8lld ways, %8lld calls\n", length, result, calls);
    }
    return 0;
}
```

```output
 4:        7 ways,       25 calls
 9:      149 ways,      532 calls
14:     3136 ways,    11209 calls
19:    66012 ways,   235957 calls
24:  1389537 ways,  4966849 calls
```

The answers are right. But look at the calls. Every 5 steps more make it about twenty times as much work. A path of 60
steps would keep the computer busy for years.

## The same question, again and again

Draw the first calls, and you see why:

```
                     ways(5)
            ┌───────────┼───────────┐
         ways(4)     ways(3)     ways(2)
        ┌───┼───┐    ┌──┼──┐
      w(3) w(2) w(1) w(2) w(1) w(0)     ...
```

`ways(3)` is calculated twice, `ways(2)` even more often, and each of these calls does all its work anew. There are only
six different questions here, from 0 to 5. So answer each of them once and **remember the answer**. That is the whole
idea of dynamic programming. The name is impressive, and the idea is a notebook.

## Remembering

Before the function calculates, it looks into the notebook. Afterwards it writes the answer down. This is
called **memoization**.

```c run
#include <stdio.h>

#define MAX 100

long long calls = 0;

long long ways(int length, long long known[]) {
    calls++;
    if (length < 0) {
        return 0;
    }
    if (length == 0) {
        return 1;
    }
    if (known[length] == 0) {
        known[length] = ways(length - 1, known) + ways(length - 2, known)
            + ways(length - 3, known);
    }
    return known[length];
}

int main(void) {
    long long known[MAX] = {0};
    long long result = ways(60, known);
    printf("%lld ways, %lld calls\n", result, calls);
    return 0;
}
```

```output
4680045560037375 ways, 181 calls
```

A 0 in `known` means "not calculated yet". That works because every real answer here is at least 1. If 0 can be an
answer, choose another mark, such as -1.

From years to 181 calls, with two more lines. Each length is worked out once and asks three times. So the work is O(n).

## From the small to the large

Look at the order in which the notebook gets filled: length 1 first, then 2, then 3. If you know that, you do not need
the recursion. Fill in the table from the front, with a loop:

```c run
#include <stdio.h>

int main(void) {
    long long ways[11] = {0};
    ways[0] = 1;
    for (int length = 1; length <= 10; length++) {
        for (int slab = 1; slab <= 3; slab++) {
            if (slab <= length) {
                ways[length] += ways[length - slab];
            }
        }
    }
    for (int length = 0; length <= 10; length++) {
        printf("%lld ", ways[length]);
    }
    printf("\n");
    return 0;
}
```

```output
1 1 2 4 7 13 24 44 81 149 274 
```

Each box needs only boxes to its left, and these are finished. For 4 you add 4 + 2 + 1 = 7. No recursion, no deep stack,
and you can read the table with your eyes, which makes mistakes easy to find.

The condition `slab <= length` does what "negative length" did before. Leave it out, and the first round already looks
in front of the table:

```c crash
#include <stdio.h>

int main(void) {
    long long ways[11] = {0};
    ways[0] = 1;
    for (int length = 1; length <= 10; length++) {
        for (int slab = 1; slab <= 3; slab++) {
            ways[length] += ways[length - slab];
        }
    }
    printf("%lld\n", ways[10]);
    return 0;
}
```

```
main.c:8:33: runtime error: index -1 out of bounds for type 'long long int [11]'
```

For length 1 and slab 2 it asks for box -1.

## The best, not the number

The same thinking finds the best of many possibilities. A shop has only coins of 1, 7 and 10. How do you pay 14 with as
few coins as possible?

The obvious plan is to take the largest coin that fits, again and again: 10, then 1, 1, 1, 1. That makes five coins. But
7 + 7 makes two. Always taking what looks best at the moment is called **greedy**. With the coins in your pocket it
works, because somebody chose them well. In general it does not.

Think about the last coin instead. It is 1, 7 or 10. In front of it, 13, 7 or 4 were paid, each in the best possible
way:

```
best(14) = 1 + the smallest of best(13), best(7), best(4)
         = 1 + the smallest of 4, 1, 4
         = 2
```

You do not have to know which coin is right. Try all of them as the last one, and look up the rest in the table. That is
the pattern: say what the **last step** can be, and what smaller problem remains.

What about an amount that cannot be paid at all, for example 5 with coins of 2 and 4? It needs its own mark in the
table, one that can never win when you look for the smallest. A number that is larger than any real answer does it. Do
not take the largest `int` there is, though. You will add 1 to it.

## How to go about it

Four questions, in this order. Write the answers down before you write code.

1. What does one box of the table mean, in one sentence? "The fewest coins for exactly this amount."
2. What can the last step be, and which box does it lead back to?
3. Which boxes do you know from the beginning?
4. In which order do you fill them, so that everything you need is finished?

If the first sentence is right, the rest nearly follows. If you are stuck, it is nearly always the first sentence.

## Remember

- When a recursion asks the same question many times, write each answer down.
- Memoization: look into the table first, calculate only if nothing is there.
- Or fill the table from small to large with a loop.
- For "the best", try every possible last step and take the best of the smaller answers.
- Taking what looks best now is quick, and can be wrong.
