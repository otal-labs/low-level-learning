# Simple sorts

Binary search needs sorted values. So do a phone book, a ranking, and nearly every list that people read. Somebody has
to put the values in order. Computers have no trick for it. They compare two values and move them, just like you with a
hand of cards. What differs is the plan.

Take seven books and sort them on your desk before you read on. Watch what your hands do. Most people do one of the two
things below.

## Selection sort: always take the smallest

Look through all, find the smallest, put it first. Then find the smallest of the rest, and put it second. And so on.

```c run
#include <stdio.h>

void print(const int values[], int count) {
    for (int i = 0; i < count; i++) {
        printf("%d ", values[i]);
    }
    printf("\n");
}

void selection_sort(int values[], int count) {
    for (int place = 0; place < count - 1; place++) {
        int smallest = place;
        for (int i = place + 1; i < count; i++) {
            if (values[i] < values[smallest]) {
                smallest = i;
            }
        }
        int saved = values[place];
        values[place] = values[smallest];
        values[smallest] = saved;
        print(values, count);
    }
}

int main(void) {
    int pages[5] = {310, 95, 420, 120, 88};
    selection_sort(pages, 5);
    return 0;
}
```

```output
88 95 420 120 310 
88 95 420 120 310 
88 95 120 420 310 
88 95 120 310 420 
```

After round 1 the first place is right, after round 2 the first two, and so on. This is a good way to think about any
loop: what is true after each round? Here it is "the first places are finished, and nothing in the rest is smaller".
When four of five are in place, the fifth has nowhere else to go, so the loop stops at `count - 1`.

The three lines with `saved` are the swap from the parking lot. If `smallest` is already `place`, they swap a value with
itself, which does no harm.

## Insertion sort: put each one where it belongs

The other way is how people hold cards. The left part of the hand is always in order. Take the next card, move the
larger ones one step to the right, and drop it into the gap.

```memory
{"areas": [
  {"array": ["95", "310", "420", "", "88"], "note": "Take 120 out. The first three are in order already."},
  {"below": true, "array": ["95", "310", "", "420", "88"], "note": "420 is larger: move it."},
  {"below": true, "array": ["95", "", "310", "420", "88"], "note": "310 is larger: move it."},
  {"below": true, "array": ["95", "120", "310", "420", "88"], "note": "95 is not, so 120 goes here. Now four are in order."}
]}
```

```c run
#include <stdio.h>

void insertion_sort(int values[], int count) {
    for (int i = 1; i < count; i++) {
        int card = values[i];
        int gap = i;
        while (gap > 0 && values[gap - 1] > card) {
            values[gap] = values[gap - 1];
            gap--;
        }
        values[gap] = card;
    }
}

int main(void) {
    int pages[5] = {310, 95, 420, 120, 88};
    insertion_sort(pages, 5);
    for (int i = 0; i < 5; i++) {
        printf("%d ", pages[i]);
    }
    printf("\n");
    return 0;
}
```

```output
88 95 120 310 420 
```

`card` keeps the value, because the first move writes over its box. The loop stops for one of two reasons: we are at the
far left, or the neighbour is not larger.

The order of the two conditions matters. What happens with the smallest card, if somebody forgets `gap > 0`?

```c crash
#include <stdio.h>

int main(void) {
    int pages[3] = {310, 95, 88};
    for (int i = 1; i < 3; i++) {
        int card = pages[i];
        int gap = i;
        while (pages[gap - 1] > card) {
            pages[gap] = pages[gap - 1];
            gap--;
        }
        pages[gap] = card;
    }
    printf("%d\n", pages[0]);
    return 0;
}
```

```
main.c:8:21: runtime error: index -1 out of bounds for type 'int [3]'
```

To the left of 95 there is only a larger value, so nothing stops the loop, and it walks out of the array. With `gap > 0` in front,
`&&` stops before the array is touched. It is the same guard as with a division by zero.

## What do they cost?

Count comparisons, for three kinds of input: already sorted, mixed, and backwards (0, 1 and 2 in the output). Guess first: which of the two ways
notices that there is nothing to do?

```c run
#include <stdio.h>

#define N 1000

int selection_steps(int v[], int count) {
    int steps = 0;
    for (int place = 0; place < count - 1; place++) {
        int smallest = place;
        for (int i = place + 1; i < count; i++) {
            steps++;
            if (v[i] < v[smallest]) {
                smallest = i;
            }
        }
        int saved = v[place];
        v[place] = v[smallest];
        v[smallest] = saved;
    }
    return steps;
}

int insertion_steps(int v[], int count) {
    int steps = 0;
    for (int i = 1; i < count; i++) {
        int card = v[i];
        int gap = i;
        while (gap > 0) {
            steps++;
            if (v[gap - 1] <= card) {
                break;
            }
            v[gap] = v[gap - 1];
            gap--;
        }
        v[gap] = card;
    }
    return steps;
}

void fill(int v[], int kind) {
    for (int i = 0; i < N; i++) {
        if (kind == 0) {
            v[i] = i;
        } else if (kind == 1) {
            v[i] = i * 379 % N;
        } else {
            v[i] = N - i;
        }
    }
}

int main(void) {
    int v[N];
    for (int kind = 0; kind < 3; kind++) {
        fill(v, kind);
        int a = selection_steps(v, N);
        fill(v, kind);
        int b = insertion_steps(v, N);
        printf("%d: selection %6d, insertion %6d\n", kind, a, b);
    }
    return 0;
}
```

```output
0: selection 499500, insertion    999
1: selection 499500, insertion 249600
2: selection 499500, insertion 499500
```

Selection sort always needs the same number: 999 + 998 + ... + 1, which is n(n - 1) / 2. It has to look at the whole
rest to be sure of the smallest, even if everything is in order. For n = 1000 that is half a million, and for ten times
the data a hundred times as many. So it is O(n²). The factor one half does not matter for the growth.

Insertion sort is O(n²) as well when the values are mixed, about half of that, because a card moves on average half the
way. But on sorted data it is done after n - 1 looks. If only a few values are out of place, it is hard to beat. This is
why real sorting programs use it for short or nearly sorted pieces.

## Equal is not the same

You sort students by grade. Two have the same grade, and they came in alphabetical order. Are they still in alphabetical
order afterwards? If a sort promises that, it is called **stable**.

Insertion sort is stable. A card moves past larger ones only, and it stops behind an equal one. Look at the comparison:
`values[gap - 1] > card`. Write `>=` and equal cards jump over each other. The numbers still come out right, and the
promise is broken.

Selection sort is not stable. Its swap throws the value from the front somewhere into the middle, maybe past an equal
one.

For plain numbers you can never tell the difference. For structs, where you sort by one member and look at the others,
you can.

## Which one?

For up to a few dozen values, insertion sort: short, stable, quick when nearly sorted. For thousands of values, neither.
There are sorts that need O(n log n), and you will write two of them soon. First you need the idea they are built on.

## Remember

- Selection sort: find the smallest of the rest, swap it to the front. Always about n²/2 comparisons.
- Insertion sort: slide each value left until its neighbour is not larger. Nearly free on sorted data.
- Both are O(n²). Ten times the data means a hundred times the work.
- A stable sort keeps equal values in the order they came. It hangs on `>` against `>=`.
- In the loop, check `gap > 0` before you look at `values[gap - 1]`.
