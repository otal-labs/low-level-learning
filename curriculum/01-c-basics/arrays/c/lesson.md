# Arrays

You counted the visitors of a small museum for seven days. In the loops lesson you added numbers up while they came in
and forgot each one right away. But "which day was the busiest, and how many days were near it?" needs a second look at
the numbers, so they have to be kept. Seven variables called `day1` to `day7` would hold them, and no loop could walk
through them. An **array** is a row of boxes with one name and numbers.

```c run
#include <stdio.h>

int main(void) {
    int visitors[7] = {31, 12, 9, 40, 22, 75, 68};

    printf("First day: %d\n", visitors[0]);
    printf("Last day:  %d\n", visitors[6]);
    visitors[2] = 10;
    printf("Third day: %d\n", visitors[2]);
    return 0;
}
```

```output
First day: 31
Last day:  68
Third day: 10
```

`int visitors[7]` makes seven ints. The values in braces fill them from the left. In `visitors[2]` the number is
the **index**, and the whole thing behaves like any int variable: you can print it, change it, or calculate with
it.

## Why it starts at 0

The seven boxes stand in memory side by side, with nothing between them:

```memory
{"areas": [
  {"name": "`visitors`", "array": ["31", "12", "9", "40", "22", "75", "68"]}
]}
```

An index says how many boxes to walk from the start. For the first box you walk none, so it is 0. Seven boxes have the
indexes 0 to 6, and there is no box 7. That is why C programmers count with `i = 0; i < 7`.

## Walking through

Arrays and loops belong together. Here the size has a name, so it stands in one place only:

```c run
#include <stdio.h>

#define DAYS 7

int main(void) {
    int visitors[DAYS] = {31, 12, 9, 40, 22, 75, 68};

    int busiest = 0;
    for (int i = 1; i < DAYS; i++) {
        if (visitors[i] > visitors[busiest]) {
            busiest = i;
        }
    }
    printf("Day %d with %d visitors\n", busiest + 1, visitors[busiest]);
    return 0;
}
```

```output
Day 6 with 75 visitors
```

`#define DAYS 7` tells the compiler to write 7 wherever it sees `DAYS`. There is no `=` and no semicolon. The capitals
are a habit that warns the reader.

Look at what `busiest` holds: an index, not a number of visitors. From the index you can always get the value, but not
the other way round. And it is printed with `+ 1`, because people count days from 1. Do that only when printing.

## One step too far

Change `<` to `<=` and the loop asks for a box that is not there.

```c crash
#include <stdio.h>

int main(void) {
    int visitors[7] = {31, 12, 9, 40, 22, 75, 68};
    int total = 0;
    for (int i = 0; i <= 7; i++) {
        total += visitors[i];
    }
    printf("%d\n", total);
    return 0;
}
```

```
main.c:7:26: runtime error: index 7 out of bounds for type 'int [7]'
```

The message is clear: index 7, and the array has 7 boxes. But it comes from the sanitizer that this app builds in. C
itself does not check. Without the sanitizer, the program reads the four bytes behind the array, whatever they are, and
adds them to your total. Writing there is worse, because it changes a variable that has nothing to do with the array.
Such mistakes have opened the door to many break-ins into computers. Staying inside is your job.

## Partly full

The size of an array is fixed when it is made. Often you do not know how many values will come. The usual answer is an
array that is big enough, and a second variable that counts how many boxes are in use. (Ctrl+D ends the
input, as before.)

```c run
#include <stdio.h>

#define MAX 100

int main(void) {
    int visitors[MAX];
    int count = 0;
    while (count < MAX && scanf("%d", &visitors[count]) == 1) {
        count++;
    }

    printf("%d days, backwards:", count);
    for (int i = count - 1; i >= 0; i--) {
        printf(" %d", visitors[i]);
    }
    printf("\n");
    return 0;
}
```

```input
31 12 9
```

```output
3 days, backwards: 9 12 31
```

`count` does two jobs. It says how many values there are, and it is also the index of the next free box. The condition
checks `count < MAX` first. If the array is full, `&&` does not look at the right side, and nothing is read into a box
that does not exist.

The boxes from `count` on hold rubbish, like every variable without a first value. Never look at them. If you want
zeros, write `int visitors[MAX] = {0};`. The boxes you do not mention are set to 0.

## Giving an array to a function

```c run
#include <stdio.h>

int sum(const int values[], int count) {
    int total = 0;
    for (int i = 0; i < count; i++) {
        total += values[i];
    }
    return total;
}

void clear(int values[], int count) {
    for (int i = 0; i < count; i++) {
        values[i] = 0;
    }
}

int main(void) {
    int visitors[3] = {31, 12, 9};
    printf("%d\n", sum(visitors, 3));
    clear(visitors, 3);
    printf("%d\n", sum(visitors, 3));
    return 0;
}
```

```output
52
0
```

`clear` changed the array of `main`. In the last lesson you learned that a function gets copies. Arrays are the
exception: only the place where the array begins is handed over, and the function works on the original boxes. Copying a
million values at every call would be too slow.

Two things follow. The function does not know how long the array is, so you have to pass the count as well. And you
should say whether you mean to change it: `const int values[]` is a promise that `sum` only reads, and the compiler
holds you to it.

For the same reason you cannot copy an array with `=`. Try `b = a;` with two arrays and you get
`error: assignment to expression with array type`. Copy the values one by one in a loop.

## Remember

- `int a[7]` makes seven boxes with the indexes 0 to 6.
- The loop is `for (int i = 0; i < count; i++)`, with `<`.
- C does not check the index. The sanitizer does, in this app.
- For an unknown number of values: a large array and a `count` of the boxes in use.
- A function works on the original array. Pass the count too, and write `const` if it only reads.
