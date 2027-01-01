# Dynamic programming

You climb a wall with grips. From each grip you can reach the next one or the one after it. In how many ways can you get
to grip 4? 1-2-3-4 is one, 2-4 is another, 1-3-4 is a third. By hand you soon lose track. Recursion makes it short, and
then something goes badly wrong.

Think about the **last** move. You came either from the grip just below or from the one below that. So:

```
ways(n) = ways(n - 1) + ways(n - 2)
```

You are at grip 0 in one way, by standing there. And there is only one way to grip 1.

```cpp run
#include <format>
#include <iostream>

long long calls = 0;

long long ways(int grip) {
    ++calls;
    if (grip <= 1) {
        return 1;
    }
    return ways(grip - 1) + ways(grip - 2);
}

int main() {
    for (int grip = 5; grip <= 25; grip += 5) {
        calls = 0;
        const long long result = ways(grip);
        std::cout << std::format("{:>2}: {:>7} ways, {:>7} calls\n", grip,
            result, calls);
    }
}
```

```output
 5:       8 ways,      15 calls
10:      89 ways,     177 calls
15:     987 ways,    1973 calls
20:   10946 ways,   21891 calls
25:  121393 ways,  242785 calls
```

(`calls` is declared outside all functions, so every call counts in the same box. That is handy for an experiment, and a
bad habit in a real program, because nobody can see who changes it.)

The answers are right. But look at the calls. Every 5 grips more make it about eleven times as much work. A wall with 80
grips would keep the computer busy for years.

## The same question, again and again

Draw the first calls, and you see why:

```
                 ways(5)
             ┌──────┴──────┐
         ways(4)         ways(3)
        ┌───┴───┐       ┌───┴───┐
     ways(3) ways(2)  ways(2) ways(1)
      ...
```

`ways(3)` is calculated twice, `ways(2)` three times, and each of these calls does all its work anew. There are only six
different questions here, from 0 to 5. So answer each of them once and **remember the answer**. That is the whole idea
of dynamic programming. The name is impressive, and the idea is a notebook.

## Remembering

Before the function calculates, it looks into the notebook. Afterwards it writes the answer down. This is
called **memoization**.

```cpp run
#include <iostream>
#include <vector>

long long ways(int grip, std::vector<long long>& known) {
    if (grip <= 1) {
        return 1;
    }
    if (known[grip] == 0) {
        known[grip] = ways(grip - 1, known) + ways(grip - 2, known);
    }
    return known[grip];
}

int main() {
    std::vector<long long> known(81, 0);
    std::cout << ways(80, known) << "\n";
}
```

```output
37889062373143906
```

From years to an instant, with two more lines. A 0 in `known` means "not calculated yet". That works because every real
answer here is at least 1. If 0 can be an answer, choose another mark, such as -1. The `&` is important: all calls have
to write into the same notebook. With a copy the program would still be right, and as slow as before.

Each grip is worked out once, so the work is O(n). If the questions are not small numbers but, for example, words, take
a `std::unordered_map` as the notebook.

## From the small to the large

Look at the order in which the notebook gets filled: 2 first, then 3, then 4. If you know that, you do not need the
recursion. Fill in the table from the front, with a loop. Here you can also reach three grips up, but some are loose and
may not be used:

```cpp run
#include <iostream>
#include <vector>

int main() {
    const std::vector<bool> loose = {false, false, false, true, false,
        false, true, false, false};
    std::vector<int> ways(loose.size(), 0);
    ways[0] = 1;
    for (std::size_t grip = 1; grip < ways.size(); ++grip) {
        if (loose[grip]) {
            continue;
        }
        for (std::size_t reach = 1; reach <= 3 && reach <= grip; ++reach) {
            ways[grip] += ways[grip - reach];
        }
    }
    for (int count : ways) {
        std::cout << count << " ";
    }
    std::cout << "\n";
}
```

```output
1 1 2 0 3 5 0 8 13 
```

Each box needs only boxes to its left, and these are finished. For grip 7 you add ways[6], ways[5] and ways[4]: 0 + 5 +
3 = 8. The loose grips stay at 0, so nobody comes from there, and no special case is needed. No recursion, no deep
stack, and you can read the table with your eyes, which makes mistakes easy to find.

Do not forget `reach <= grip`. What does the program do without it?

```cpp crash
#include <iostream>
#include <vector>

int main() {
    std::vector<int> ways(9, 0);
    ways[0] = 1;
    for (std::size_t grip = 1; grip < ways.size(); ++grip) {
        for (std::size_t reach = 1; reach <= 3; ++reach) {
            ways[grip] += ways[grip - reach];
        }
    }
    std::cout << ways[8] << "\n";
}
```

```
Assertion '__n < this->size()' failed.
```

From grip 1 you cannot have come from two grips below. 1 - 2 is not -1 for a `std::size_t` but a gigantic number, and
the vector refuses.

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
- Memoization: look into the table first, calculate only if nothing is there. Pass the table by reference.
- Or fill the table from small to large with a loop.
- For "the best", try every possible last step and take the best of the smaller answers.
- Taking what looks best now is quick, and can be wrong.
