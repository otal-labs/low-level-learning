# Recursion

You stand in a long queue and want to know how many people are in front of you. You could walk along and count. Or you
ask the person in front: "how many are in front of you?" They do not know either, so they ask the next one. The first
person in the queue says "nobody". The answer comes back, and each one adds 1.

Everybody did the same small job, and asked the same question about a **smaller** queue. A function that calls itself to
solve a smaller version of the problem is **recursive**.

## The smallest example

What is the sum of the digits of 4072? The last digit is 4072 % 10, which is 2. The rest is 4072 / 10, which is 407. So
the answer is 2 plus the sum of the digits of 407. That is the same question about a shorter number.

```c run
#include <stdio.h>

int digit_sum(int n) {
    if (n < 10) {
        return n;
    }
    return n % 10 + digit_sum(n / 10);
}

int main(void) {
    printf("%d\n", digit_sum(4072));
    return 0;
}
```

```output
13
```

Every recursive function has these two parts:

- the **base case**: small enough to answer at once. A number with one digit is its own sum.
- the **recursive step**: do a little, and hand a smaller problem to another call.

And there is a rule: each step has to come closer to the base case. Dividing by 10 makes a number shorter, so sooner or
later one digit is left.

## Believe it

The usual question is: how can a function use itself before it is finished? Do not try to follow all the calls in your
head. Ask three things instead. Is the base case right? Is the problem I hand over smaller? If the smaller call gives
the right answer, do I make the right answer from it? If you can say yes three times, it works for every number.

## What the computer does

Still, it is worth looking inside once. Predict the order of these lines.

```c run
#include <stdio.h>

int digit_sum(int n, int depth) {
    printf("%*s%d?\n", depth * 2, "", n);
    int answer = n;
    if (n >= 10) {
        answer = n % 10 + digit_sum(n / 10, depth + 1);
    }
    printf("%*s%d! %d\n", depth * 2, "", n, answer);
    return answer;
}

int main(void) {
    digit_sum(407, 0);
    return 0;
}
```

```output
407?
  40?
    4?
    4! 4
  40! 4
407! 11
```

(`%*s` takes the width from a value. Here it prints an empty text in a growing width, which moves the line to the
right.)

The first call is not finished when the second begins. It waits, in the middle of its addition. You know that every call
has its own parameters and variables. So there are three boxes called `n` at the same time, one for each call. They lie
on top of each other, in a part of memory called the **call stack**:

```memory
{"title": "while the third call runs, newest on top", "areas": [
  {"name": "call 3", "cells": [{"label": "n", "value": "4"}], "note": "answers 4"},
  {"name": "call 2", "below": true, "cells": [{"label": "n", "value": "40"}], "note": "waits, then 0 + 4"},
  {"name": "call 1", "below": true, "cells": [{"label": "n", "value": "407"}], "note": "waits, then 7 + 4"}
], "text": "Then they are taken off again, from the top."}
```

Each layer is a **frame**. A call puts one on top, and `return` takes it away. You have seen this stack before: the
lines with `#0`, `#1`, `#2` in a sanitizer report are exactly these frames.

## Work before and after

What you write before the call happens on the way down. What you write after it happens on the way back:

```c run
#include <stdio.h>

void pattern(int width) {
    if (width == 0) {
        return;
    }
    for (int i = 0; i < width; i++) {
        printf("#");
    }
    printf("\n");
    pattern(width - 1);
    printf("%d\n", width);
}

int main(void) {
    pattern(3);
    return 0;
}
```

```output
###
##
#
1
2
3
```

The numbers come out backwards, because the last call finishes first. Move the bars below the call as well, and the
triangle stands on its other end. Try it.

## Too deep

The stack has a limited size, usually 8 megabytes. This function adds up all numbers from 1 to n. It works for 100. What
happens with -1?

```c crash
#include <stdio.h>

int sum_to(int n) {
    if (n == 0) {
        return 0;
    }
    return n + sum_to(n - 1);
}

int main(void) {
    printf("%d\n", sum_to(-1));
    return 0;
}
```

```
ERROR: AddressSanitizer: stack-overflow on address 0x7ffe9cd9dff8
    #0 0x64e2f574024b in sum_to main.c:7
    #1 0x64e2f574024f in sum_to main.c:7
    #2 0x64e2f574024f in sum_to main.c:7
```

From -1 it goes to -2, -3, and never meets 0. Each call puts another frame on the stack until there is no room. This is
a **stack overflow**. The endless list of the same line gives it away. `n <= 0` as the base case is safer than `n == 0`:
catch everything at or beyond the end, not one exact value.

A correct function can run out of stack too, when the problem is a million levels deep. In simple cases like this one, a
loop does the same job without the stack. Then use the loop. Recursion is worth it when the problem itself branches or
nests, and you will meet such problems in nearly every lesson of this stage.

## A smaller problem can be much smaller

What is 3 to the power of 20? Multiplying by 3 again and again takes 20 steps. But 3²⁰ is 3¹⁰ times itself. So calculate
half, and use it twice:

```c run
#include <stdio.h>

int calls = 0;

long long power(long long base, int exponent) {
    calls++;
    if (exponent == 0) {
        return 1;
    }
    long long half = power(base, exponent / 2);
    if (exponent % 2 == 0) {
        return half * half;
    }
    return half * half * base;
}

int main(void) {
    long long result = power(3, 20);
    printf("%lld after %d calls\n", result, calls);
    return 0;
}
```

```output
3486784401 after 6 calls
```

The exponent goes 20, 10, 5, 2, 1, 0. You know this from binary search: whoever halves needs O(log n) steps. (`calls` is
declared outside all functions, so every call sees the same box. Such **global** variables are handy for counting in an
experiment. In real programs they make it hard to see who changes what.)

## Remember

- A recursive function calls itself with a smaller problem.
- The base case answers without a call, and every step has to come closer to it.
- Each call has its own variables, in its own frame on the call stack.
- Lines after the call run on the way back, last call first.
- No base case, or one you jump over, ends in a stack overflow.
