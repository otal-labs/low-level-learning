# Recursion

You want to know how many files are in a folder. Some of the things in it are folders themselves, with more folders
inside. How deep it goes, nobody knows. But here is a plan: count the files you see, and for each folder, find out how
many files are in **that** folder. It is the same question again, about something smaller.

A function that calls itself to solve a smaller version of the problem is **recursive**.

## The smallest example

A simpler one first. How do you write 13 in binary, with only the digits 0 and 1? The last digit says whether the number
is odd: 13 % 2 is 1. The digits in front of it are those of 13 / 2, which is 6. That is the same question about a
smaller number.

```cpp run
#include <iostream>
#include <string>

std::string binary(int n) {
    if (n < 2) {
        return std::to_string(n);
    }
    return binary(n / 2) + std::to_string(n % 2);
}

int main() {
    std::cout << binary(13) << "\n";
}
```

```output
1101
```

Every recursive function has these two parts:

- the **base case**: small enough to answer at once. 0 and 1 look the same in binary.
- the **recursive step**: do a little, and hand a smaller problem to another call.

And there is a rule: each step has to come closer to the base case. Halving makes a number smaller, so sooner or later
it is below 2.

## Believe it

The usual question is: how can a function use itself before it is finished? Do not try to follow all the calls in your
head. Ask three things instead. Is the base case right? Is the problem I hand over smaller? If the smaller call gives
the right answer, do I make the right answer from it? If you can say yes three times, it works for every number.

## What the computer does

Still, it is worth looking inside once. The **factorial** of 3 is 3 · 2 · 1, and that is 3 times the factorial of 2.
Predict the order of the lines.

```cpp run
#include <iostream>
#include <string>

long long factorial(int n, int depth) {
    const std::string space(depth * 2, ' ');
    std::cout << space << n << "?\n";
    long long answer = 1;
    if (n > 1) {
        answer = n * factorial(n - 1, depth + 1);
    }
    std::cout << space << n << "! " << answer << "\n";
    return answer;
}

int main() {
    factorial(3, 0);
}
```

```output
3?
  2?
    1?
    1! 1
  2! 2
3! 6
```

(`std::string space(6, ' ')` makes a text of six spaces.)

The first call is not finished when the second begins. It waits, in the middle of its multiplication. You know that
every call has its own parameters and variables. So there are three boxes called `n` at the same time, one for each
call. They lie on top of each other, in a part of memory called the **call stack**:

```memory
{"title": "while the third call runs, newest on top", "areas": [
  {"name": "call 3", "cells": [{"label": "n", "value": "1"}], "note": "answers 1"},
  {"name": "call 2", "below": true, "cells": [{"label": "n", "value": "2"}], "note": "waits, then 2 * 1"},
  {"name": "call 1", "below": true, "cells": [{"label": "n", "value": "3"}], "note": "waits, then 3 * 2"}
], "text": "Then they are taken off again, from the top."}
```

Each layer is a **frame**. A call puts one on top, and `return` takes it away. You have seen this stack before: the
lines with `#0`, `#1`, `#2` in a sanitizer report are exactly these frames.

## Too deep

The stack has a limited size, usually 8 megabytes. This factorial works for 5. What happens with -1?

```cpp crash
#include <iostream>

double factorial(int n) {
    if (n == 0) {
        return 1;
    }
    return n * factorial(n - 1);
}

int main() {
    std::cout << factorial(5) << "\n";
    std::cout << factorial(-1) << "\n";
}
```

```
ERROR: AddressSanitizer: stack-overflow on address 0x7ffcfc9c6ff8
    #0 0x5bab2c7962cb in factorial(int) main.cpp:7
    #1 0x5bab2c7962cf in factorial(int) main.cpp:7
    #2 0x5bab2c7962cf in factorial(int) main.cpp:7
```

From -1 it goes to -2, -3, and never meets 0. Each call puts another frame on the stack until there is no room. This is
a **stack overflow**. The endless list of the same line gives it away. `n <= 0` as the base case is safer than `n == 0`:
catch everything at or beyond the end, not one exact value.

A correct function can run out of stack too, when the problem is a million levels deep. In simple cases like the
factorial, a loop does the same job without the stack. Then use the loop. Recursion is worth it when the problem
branches. Like folders do.

## Folders in folders

A struct can contain a vector of its own kind. That is all a folder is:

```cpp run
#include <iostream>
#include <string>
#include <vector>

struct Folder {
    std::string name;
    int files = 0;
    std::vector<Folder> inside;
};

int count_files(const Folder& folder) {
    int total = folder.files;
    for (const Folder& child : folder.inside) {
        total += count_files(child);
    }
    return total;
}

int main() {
    const Folder family{"family", 1, {{"old", 30, {}}, {"new", 5, {}}}};
    const Folder photos{"photos", 2, {{"spain", 14, {}}, family}};
    std::cout << count_files(photos) << "\n";
}
```

```output
52
```

Where is the base case? There is no `if`. A folder with nothing inside makes the loop run zero times, so no further call
happens. The base case is hidden, and it is there.

Try to write this with loops only. You would need to remember which folders you still have to visit, and where you were
in each. The call stack does this bookkeeping for you. That is the real reason for recursion.

## A smaller problem can be much smaller

What is 3 to the power of 20? Multiplying by 3 again and again takes 20 steps. But 3²⁰ is 3¹⁰ times itself. So calculate
half, and use it twice:

```cpp run
#include <iostream>

long long power(long long base, int exponent) {
    std::cout << exponent << " ";
    if (exponent == 0) {
        return 1;
    }
    const long long half = power(base, exponent / 2);
    if (exponent % 2 == 0) {
        return half * half;
    }
    return half * half * base;
}

int main() {
    const long long result = power(3, 20);
    std::cout << "\n" << result << "\n";
}
```

```output
20 10 5 2 1 0 
3486784401
```

Six calls. You know this from binary search: whoever halves needs O(log n) steps. Note that the result is stored in
`half`. Writing `power(base, exponent / 2) * power(base, exponent / 2)` would be correct too, and would throw the whole
gain away, because everything is calculated twice, on every level.

## Remember

- A recursive function calls itself with a smaller problem.
- The base case answers without a call, and every step has to come closer to it.
- Each call has its own variables, in its own frame on the call stack.
- Use it where a problem branches or nests. A loop is better for a simple count.
- No base case, or one you jump over, ends in a stack overflow.
