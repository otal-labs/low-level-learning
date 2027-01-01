# Merge sort

Insertion sort needs about 250 million comparisons for 32,000 mixed values. Twice as many values would need a billion.
There is a way that needs less than half a million for the same 32,000, and it uses nothing but the recursion you have
just learned.

It begins with an observation. Sorting is hard. **Joining two sorted rows into one is not.** Imagine two queues, each
ordered by height, that have to become one. You only ever look at the two people at the front. The smaller one goes
next.

## Joining

```c run
#include <stdio.h>

int main(void) {
    int a[3] = {12, 40, 41};
    int b[4] = {5, 13, 30, 99};
    int joined[7];

    int i = 0;
    int j = 0;
    for (int k = 0; k < 7; k++) {
        if (j == 4 || (i < 3 && a[i] <= b[j])) {
            joined[k] = a[i];
            i++;
        } else {
            joined[k] = b[j];
            j++;
        }
        printf("%d ", joined[k]);
    }
    printf("\n");
    return 0;
}
```

```output
5 12 13 30 40 41 99 
```

`i` is the front of the queue `a`, and `j` the front of `b`. Each round takes one value and moves that front along.

Read the condition slowly, because everything is in it. We take from `a` if `b` is empty, **or** if `a` still has
somebody and that one is not larger. When `a` is empty, `i < 3` is false, and we take from `b`. Without these two
checks, the loop would compare with a box behind the end of an array.

Seven values, seven rounds. Joining costs O(n).

## From joining to sorting

Now the trick. If only the two halves were sorted, we could join them and be done. How do we sort a half? With the same
function. It is a smaller problem of the same kind. And the base case is a row of one value: it is always in order.

```
            38  7  25  11
           /             \
       38  7             25  11            split
      /    \            /     \
    38      7         25       11          one value is sorted
      \    /            \     /
       7  38             11  25            join
           \             /
            7  11  25  38                  join
```

Splitting problems into parts, solving the parts, and joining the results is called **divide and conquer**.

```c run
#include <stdio.h>

#define MAX 100

// Joins the sorted parts from..middle and middle..to. "to" is behind the
// last one.
void merge(int values[], int from, int middle, int to) {
    int joined[MAX];
    int i = from;
    int j = middle;
    for (int k = 0; k < to - from; k++) {
        if (j == to || (i < middle && values[i] <= values[j])) {
            joined[k] = values[i];
            i++;
        } else {
            joined[k] = values[j];
            j++;
        }
    }
    for (int k = 0; k < to - from; k++) {
        values[from + k] = joined[k];
    }
}

void merge_sort(int values[], int from, int to) {
    if (to - from < 2) {
        return;
    }
    int middle = from + (to - from) / 2;
    merge_sort(values, from, middle);
    merge_sort(values, middle, to);
    merge(values, from, middle, to);
}

int main(void) {
    int weights[6] = {38, 7, 25, 11, 90, 3};
    merge_sort(weights, 0, 6);
    for (int i = 0; i < 6; i++) {
        printf("%d ", weights[i]);
    }
    printf("\n");
    return 0;
}
```

```output
3 7 11 25 38 90 
```

`merge_sort` never compares two values. It trusts that the two calls do their job. All the work
is in `merge`.

A part is described by two indexes: `from` is its first value, and `to` stands **behind** its last. So `to - from` is
how many there are, and the end of the left half is exactly the beginning of the right one. No `+ 1` or `- 1` anywhere.

`merge` needs a second array, because writing into the first would overwrite values that nobody has read yet. That is
the price: merge sort needs as much memory again as the data.

## The base case, again

`to - from < 2` stops at one value and also at none. What if somebody thinks "stop when the part is empty" and writes
this?

```c crash
#include <stdio.h>

void split(int from, int to) {
    if (from == to) {
        return;
    }
    int middle = from + (to - from) / 2;
    split(from, middle);
    split(middle, to);
}

int main(void) {
    split(0, 4);
    printf("done\n");
    return 0;
}
```

It ends in a `stack-overflow`. Take a part with a single value, from 0 to 1. The middle is 0 + 1 / 2, and that is 0. So
the right half is again 0 to 1. The problem did not get smaller, and the rule of the last lesson is broken. When you
write a recursion that splits, always check the smallest cases by hand: none, one, two.

## Why it is so quick

Look at the picture once more, and count by level. On each level, every value is joined once, so a level costs about n
steps. How many levels are there? As many as you can halve n, and that is log n. Together: **n log n**.

```c run
#include <stdio.h>

int main(void) {
    printf("%9s %15s %12s\n", "values", "n * n / 4", "n log n");
    for (long long n = 1000; n <= 1000000; n = n * 10) {
        long long levels = 0;
        for (long long rest = n; rest > 1; rest = (rest + 1) / 2) {
            levels++;
        }
        printf("%9lld %15lld %12lld\n", n, n * n / 4, n * levels);
    }
    return 0;
}
```

```output
   values       n * n / 4      n log n
     1000          250000        10000
    10000        25000000       140000
   100000      2500000000      1700000
  1000000    250000000000     20000000
```

The middle column is about what insertion sort needs for mixed values. With a thousand values the difference is a factor
of 25. With a million it is 12,500: a second against three and a half hours.

It does not matter whether the values are sorted already or stand backwards. Merge sort always splits and joins in the
same way. And it is stable: at `values[i] <= values[j]` an equal value is taken from the left half, where it came from
first. With `<` it would not be.

## Where it is used

Merge sort only ever looks at the front of two rows. So the rows do not have to be in memory. Files that are far too
large are sorted like this: sort pieces that fit, write each to disk, then join the pieces while reading them from the
front.

For small pieces, insertion sort is quicker, because it does not have to copy or call. Serious programs combine both:
split down to a few dozen values, use insertion sort there, then join.

## Remember

- Joining two sorted rows takes O(n): always take the smaller of the two fronts.
- Merge sort: split in the middle, sort both halves by recursion, join.
- It takes O(n log n), for every input, and needs a second array.
- Check that one of the two sides is not used up before you compare.
- Describe a part by `from` and a `to` that stands behind it, and stop at fewer than two values.
