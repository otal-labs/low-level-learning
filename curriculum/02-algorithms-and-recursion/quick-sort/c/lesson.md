# Quick sort and the library

Merge sort splits without looking and does the work when it joins. You can also turn that around: do the work while
splitting, so that nothing is left to join. Put all small values on the left and all large ones on the right. Then sort
both sides. The result is in order, and it needed no second array.

What is small and what is large? Take one of the values as the measure. It is called the **pivot**.

## Partitioning

Here the last value is the pivot. The function moves everything smaller to the left, puts the pivot behind it, and
returns where the pivot ended up:

```c run
#include <stdio.h>

void swap(int values[], int a, int b) {
    int saved = values[a];
    values[a] = values[b];
    values[b] = saved;
}

int partition(int values[], int from, int to) {
    int pivot = values[to - 1];
    int border = from;
    for (int i = from; i < to - 1; i++) {
        if (values[i] < pivot) {
            swap(values, i, border);
            border++;
        }
    }
    swap(values, border, to - 1);
    return border;
}

int main(void) {
    int prices[7] = {60, 15, 80, 20, 95, 30, 50};
    int place = partition(prices, 0, 7);
    for (int i = 0; i < 7; i++) {
        printf("%d ", prices[i]);
    }
    printf("\npivot is at %d\n", place);
    return 0;
}
```

```output
15 20 30 50 95 80 60 
pivot is at 3
```

During the loop the array has three zones. This is the picture to keep in mind:

```memory
{"areas": [
  {"row": true, "cells": [
    {"label": "from", "value": "smaller than pivot"},
    {"label": "border", "value": "not smaller"},
    {"label": "i", "value": "not looked at yet"},
    {"label": "to - 1", "value": "pivot"}]}
]}
```

When `values[i]` is small, it changes places with the first of the "not smaller" ones, and the border moves one to the
right. At the end the pivot changes places with the value at the border.

Now 50 is at index 3, with 3 smaller values before it and 3 larger ones after it. So this is where it stays forever. The
sides are not sorted yet, but nothing has to cross the pivot any more.

## The rest is recursion

```c run
#include <stdio.h>

void swap(int values[], int a, int b) {
    int saved = values[a];
    values[a] = values[b];
    values[b] = saved;
}

int partition(int values[], int from, int to) {
    int pivot = values[to - 1];
    int border = from;
    for (int i = from; i < to - 1; i++) {
        if (values[i] < pivot) {
            swap(values, i, border);
            border++;
        }
    }
    swap(values, border, to - 1);
    return border;
}

void quick_sort(int values[], int from, int to) {
    if (to - from < 2) {
        return;
    }
    int place = partition(values, from, to);
    quick_sort(values, from, place);
    quick_sort(values, place + 1, to);
}

int main(void) {
    int prices[7] = {60, 15, 80, 20, 95, 30, 50};
    quick_sort(prices, 0, 7);
    for (int i = 0; i < 7; i++) {
        printf("%d ", prices[i]);
    }
    printf("\n");
    return 0;
}
```

```output
15 20 30 50 60 80 95 
```

The pivot belongs to neither side. That is why the right part begins at `place + 1`, and why every call works on fewer
values, even if one side is empty.

## Good and bad pivots

If the pivot lands near the middle, both sides are about half. Then there are log n levels with n steps each: n log n,
like merge sort, and with less moving around. What if you hand it values that are already sorted? The last one is the
largest. Everything is smaller, the right side is empty, and the left side is only one value shorter. Count:

```c run
#include <stdio.h>

#define N 1000

int steps = 0;

void swap(int v[], int a, int b) {
    int saved = v[a];
    v[a] = v[b];
    v[b] = saved;
}

void quick_sort(int v[], int from, int to, int use_middle) {
    if (to - from < 2) {
        return;
    }
    if (use_middle) {
        swap(v, from + (to - from) / 2, to - 1);
    }
    int border = from;
    for (int i = from; i < to - 1; i++) {
        steps++;
        if (v[i] < v[to - 1]) {
            swap(v, i, border);
            border++;
        }
    }
    swap(v, border, to - 1);
    quick_sort(v, from, border, use_middle);
    quick_sort(v, border + 1, to, use_middle);
}

int main(void) {
    for (int use_middle = 0; use_middle < 2; use_middle++) {
        int v[N];
        for (int i = 0; i < N; i++) {
            v[i] = i;
        }
        steps = 0;
        quick_sort(v, 0, N, use_middle);
        printf("sorted data, %s pivot: %d steps\n",
            use_middle ? "middle" : "last", steps);
    }
    return 0;
}
```

```output
sorted data, last pivot: 499500 steps
sorted data, middle pivot: 7987 steps
```

With the last value as the pivot, sorted data is the worst case, and quick sort is as slow as selection sort. That is a
nasty trap, because sorted data is common. Taking the middle value cures this case. Some input is still bad for every
fixed choice, so good versions take the middle one of three values, or a random one. The worst case stays O(n²), but you
will hardly ever meet it.

Quick sort is not stable. Its swaps throw equal values past each other.

## `qsort`

C has a sort in `<stdlib.h>`. It can sort anything: ints, structs, text. So it cannot know what "smaller" means for your
values. You give it a function that compares two of them. That function has a strange first line, because it must work
for any type:

```c run
#include <stdio.h>
#include <stdlib.h>

struct flat {
    int rooms;
    int rent;
};

int by_rent(const void *left, const void *right) {
    const struct flat *a = left;
    const struct flat *b = right;
    if (a->rent < b->rent) {
        return -1;
    }
    if (a->rent > b->rent) {
        return 1;
    }
    return 0;
}

int main(void) {
    struct flat flats[4] = {{3, 1200}, {1, 640}, {4, 1450}, {2, 900}};
    qsort(flats, 4, sizeof flats[0], by_rent);
    for (int i = 0; i < 4; i++) {
        printf("%d rooms: %d\n", flats[i].rooms, flats[i].rent);
    }
    return 0;
}
```

```output
1 rooms: 640
2 rooms: 900
3 rooms: 1200
4 rooms: 1450
```

`qsort` gets the array, how many values, how many bytes each one has, and the name of the comparing function, without
parentheses. We do not call it here. We hand it over, and `qsort` will call it whenever it wants to compare two boxes.

The function does not get copies. It gets the **places** of the two boxes, like `scanf` with its `&`. `const void *`
means "the place of something, I do not know what". The first two lines say what it is: the place of a `struct flat`.
When you have a place instead of a struct, you write `->` and not a dot. The stage about memory explains all this. Until
then use these lines as a pattern, and only change the type and the comparison.

The answer works as in `strcmp`: negative if the left one comes first, positive if the right one does, 0 if it does not
matter. To sort by a second member when the first is equal, compare that one instead of returning 0.

## The short form that breaks

You will see this everywhere, because it is so short. What is wrong with it?

```c crash
#include <stdio.h>
#include <stdlib.h>

int by_height(const void *left, const void *right) {
    const int *a = left;
    const int *b = right;
    return *a - *b;
}

int main(void) {
    int heights[3] = {2000000000, 15, -2000000000};
    qsort(heights, 3, sizeof heights[0], by_height);
    printf("%d\n", heights[0]);
    return 0;
}
```

```
main.c:7:15: runtime error: signed integer overflow: 2000000000 - -2000000000 cannot be represented in type 'int'
```

(`*a` is the value at the place `a`.) If a is smaller, a - b is negative, so the idea is right. But for a large and a
very negative number the difference does not fit into an `int`. Without the sanitizer it turns into some negative
number, and the largest value is sorted to the front. Compare with `<` and `>`, and nothing can overflow.

`qsort` does not promise to be stable, and not even to be a quick sort. If the order of equal values matters to you, put
it into the comparison.

## Remember

- Partition: smaller values to the left of the pivot, the rest to the right, and the pivot is in its final place.
- Quick sort sorts in place, in O(n log n) with good pivots and O(n²) with bad ones.
- The last value is a bad pivot for sorted data. Take the middle.
- `qsort(array, count, sizeof array[0], compare)` sorts anything, by your function.
- In the comparison return -1, 1 or 0 by using `<` and `>`. Do not subtract.
