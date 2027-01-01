# Counting steps

Your program finds a customer among 100 at once. Next year there are 100,000. Will it still be quick? You could measure
the time, but the answer would depend on the computer, and on what else it is doing. There is a better question: **how
many steps** does it take, and what happens to that number when the data grows? You can answer it on paper.

## Looking at every box

The numbers of all paid tickets are in an array. Is ticket 700 among them? The plain way is to look at one after the
other. This is **linear search**.

```c run
#include <stdio.h>

int find(const int values[], int count, int wanted) {
    for (int i = 0; i < count; i++) {
        if (values[i] == wanted) {
            return i;
        }
    }
    return -1;
}

int main(void) {
    int tickets[6] = {103, 250, 377, 512, 700, 941};
    printf("%d %d\n", find(tickets, 6, 700), find(tickets, 6, 600));
    return 0;
}
```

```output
4 -1
```

The function returns the index, and -1 if there is nothing to find. No box has the index -1, so the two cannot be
confused.

Count one step for each box we look at. With luck the first box is the right one: 1 step. If the ticket is missing, all
have to be looked at. For n tickets that is n steps. We usually ask for this **worst case**, because a promise that
holds only on lucky days is not worth much.

## Using the order

The tickets above are sorted, and we did not use that. Think of a thick dictionary. You do not begin at page 1. You open
it in the middle, see that your word comes later, and forget the whole first half. Then you do the same with the rest.
This is **binary search**.

```memory
{"title": "looking for 700", "areas": [
  {"array": ["103", "250", "377", "512", "700", "941"], "note": "The middle is 377, which is too small. Forget it and all before it."},
  {"below": true, "array": ["", "", "", "512", "700", "941"], "note": "The middle of the rest is 700. Found."}
]}
```

In code, two variables hold the part that is still possible, from `low` to `high`:

```c run
#include <stdio.h>

int find_sorted(const int values[], int count, int wanted) {
    int low = 0;
    int high = count - 1;
    while (low <= high) {
        int middle = low + (high - low) / 2;
        printf("look at %d\n", values[middle]);
        if (values[middle] == wanted) {
            return middle;
        }
        if (values[middle] < wanted) {
            low = middle + 1;
        } else {
            high = middle - 1;
        }
    }
    return -1;
}

int main(void) {
    int tickets[6] = {103, 250, 377, 512, 700, 941};
    printf("%d\n", find_sorted(tickets, 6, 700));
    printf("%d\n", find_sorted(tickets, 6, 100));
    return 0;
}
```

```output
look at 377
look at 700
4
look at 377
look at 103
-1
```

Follow the search for 100. 377 is too large, so `high` becomes 1. The middle of 0 and 1 is 0, and 103 is too large as
well, so `high` becomes -1. Now `low` is greater than `high`. Nothing is left where the ticket could be, and the loop
ends.

`middle + 1` and `middle - 1` matter. We have looked at the middle, so it can go. If you keep it, the loop may stand
still with one box left and never end. And `low + (high - low) / 2` is the careful way to write the middle: `low + high`
could overflow in a very large array.

## How much better is it?

Each step throws away half. So the question is how often you can halve n until nothing is left. Before you run this,
guess the last number of the last line.

```c run
#include <stdio.h>

int linear_steps(int count) {
    return count; // worst case: look at all of them
}

int binary_steps(int count) {
    int steps = 0;
    while (count > 0) {
        steps++;
        count = count / 2;
    }
    return steps;
}

int main(void) {
    printf("%10s %10s %7s\n", "values", "linear", "binary");
    for (int n = 10; n <= 1000000000; n = n * 100) {
        printf("%10d %10d %7d\n", n, linear_steps(n), binary_steps(n));
        if (n > 1000000000 / 100) {
            break;
        }
    }
    return 0;
}
```

```output
    values     linear  binary
        10         10       4
      1000       1000      10
    100000     100000      17
  10000000   10000000      24
1000000000 1000000000      30
```

A billion values, and 30 looks are enough. Every time the data becomes twice as large, binary search needs **one** step
more. The number that tells how often you can halve n is called the **logarithm** of n, written log n.

(The `break` is there because `n * 100` would overflow after the last line.)

## Big O

We say that linear search is **O(n)** and binary search **O(log n)**. Read it "order n". It describes how the work
grows, and leaves out the details: whether a step costs two additions or five, whether there are three steps more at the
beginning. For large n these details are never what decides.

You can often read it from the code:

| Code | Grows like | n = 1000 | n = 1,000,000 |
| --- | --- | --- | --- |
| no loop, for example `values[5]` | O(1), always the same | 1 | 1 |
| halve what is left | O(log n) | 10 | 20 |
| one loop over all | O(n) | 1000 | 1,000,000 |
| a loop over all inside a loop over all | O(n²) | 1,000,000 | 1,000,000,000,000 |

The last line is the one to be afraid of. A computer does something like a billion simple steps in a second. An O(n²)
program is instant with a thousand values and needs a quarter of an hour with a million. It will pass every test you do
on your desk.

Loops one after the other do not multiply. Two loops over all values are 2n steps, and that is still O(n).

## The order is a promise

Binary search relies on sorted values. Nobody checks that:

```c run
#include <stdio.h>

int find_sorted(const int values[], int count, int wanted) {
    int low = 0;
    int high = count - 1;
    while (low <= high) {
        int middle = low + (high - low) / 2;
        if (values[middle] == wanted) {
            return middle;
        }
        if (values[middle] < wanted) {
            low = middle + 1;
        } else {
            high = middle - 1;
        }
    }
    return -1;
}

int main(void) {
    int mixed[5] = {40, 10, 30, 20, 50};
    printf("%d\n", find_sorted(mixed, 5, 40));
    return 0;
}
```

```output
-1
```

The 40 is there, in the first box. The search saw 30, concluded that 40 must be to the right, and was wrong. No warning,
no crash.

The other classic mistake is the border. What if you start with `high = count`?

```c crash
#include <stdio.h>

int count_below(const int values[], int count, int limit) {
    int low = 0;
    int high = count; // should be count - 1 in this version
    while (low <= high) {
        int middle = low + (high - low) / 2;
        if (values[middle] < limit) {
            low = middle + 1;
        } else {
            high = middle - 1;
        }
    }
    return low;
}

int main(void) {
    int tickets[4] = {103, 250, 377, 512};
    printf("%d\n", count_below(tickets, 4, 300));
    printf("%d\n", count_below(tickets, 4, 900));
    return 0;
}
```

The first call is fine. The second walks to the right until `middle` is 4, one box too far, and the sanitizer reports a
`stack-buffer-overflow` with `READ of size 4`. A bug that shows only for values beyond the end is easy to miss, so test
there.

Look at what this version returns. There is no "found". It ends with `low` at the first value that is not below the
limit, so `low` is also **how many** values are below it. That is often more useful than yes or no.

## Is it worth it?

Binary search needs sorted data, and sorting costs steps too, as you will see next. For one search in an unsorted array,
just walk through. For many searches in the same data, sort once. And for ten values nobody will ever notice.

## Remember

- Count steps, not seconds, and ask how the number grows with n. Take the worst case.
- Linear search: O(n), works on anything. Binary search: O(log n), only on sorted data.
- A loop in a loop over the same data is O(n²). It is quick in tests and slow in real life.
- In binary search, leave the middle out of what remains, or it may never end.
- Test with a value that is smaller than all, larger than all, and with no values.
