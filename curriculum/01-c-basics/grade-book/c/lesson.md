# Project: a grade book

You know all the parts now: variables, conditions, loops, functions, arrays, text and structs. Each lesson so far gave
you a program with one hole in it. This time there is no frame. The hard question is a new one: where do you begin?

We will build a program for a running club together, step by step. Then you build a grade book in the same way.

## Begin with the output

Write down exactly what you want to see, for a small input. Do it on paper, before any code. The club types a name and
three lap times in seconds. It wants a table with each runner's fastest lap, and the club's fastest lap at the end:

```
Lena 71.5 70.2 73.0          Lena          70.2
Bo 80.1 79.9 84.4            Bo            79.9
                             Fastest: Lena
```

This picture answers many questions already. What do we have to keep for a runner? The name, and the laps. Do we have to
keep all runners, or could we print and forget? The table alone could do without, but the last line needs the best of
all.

## Then the data

Data first, functions second. If the struct is right, the functions nearly write themselves:

```c
#define LAPS 3

struct runner {
    char name[20];
    double laps[LAPS];
};
```

An array in a struct is allowed, and it is copied along with it.

## Then the list of jobs

Say in plain words what has to happen, and give each job a name:

- read one runner, and say whether it worked
- the fastest lap of one runner
- print the table

Now write a program that does **almost nothing, but runs**. The functions exist and give silly answers. Such a stand-in
is called a **stub**.

```c run
#include <stdio.h>

#define LAPS 3

struct runner {
    char name[20];
    double laps[LAPS];
};

double fastest_lap(struct runner r) {
    return r.laps[0]; // stub: takes the first
}

int main(void) {
    struct runner lena = {.name = "Lena", .laps = {71.5, 70.2, 73.0}};
    printf("%s %.1f\n", lena.name, fastest_lap(lena));
    return 0;
}
```

```output
Lena 71.5
```

This is wrong, and that is all right. There is no reading yet, only one runner written into the code. But it compiles,
it runs, and from now on you always have a program that runs. Fill in one stub, run, look, go on. If something breaks,
it is what you wrote in the last five minutes.

## Reading one record

Reading is the messiest job, so it gets its own function. A function can return a struct, but here it also has to say
whether there was anything to read. One way is to put the answer into the struct. Another is to let it read into the
array and return a `bool`. The array is the caller's own, as you know, so what the function writes there stays:

```c
bool read_runner(struct runner runners[], int index) {
    if (scanf("%19s", runners[index].name) != 1) {
        return false;
    }
    for (int i = 0; i < LAPS; i++) {
        if (scanf("%lf", &runners[index].laps[i]) != 1) {
            return false;
        }
    }
    return true;
}
```

`runners[index].laps[i]` looks long. Read it from the left: the array, one runner, its laps, one lap.

## A table that lines up

Names have different lengths, so plain gaps make a ragged table. A number in the gap gives it a width:

```c run
#include <stdio.h>

int main(void) {
    printf("[%s] [%.1f]\n", "Bo", 79.9);
    printf("[%8s] [%6.1f]\n", "Bo", 79.9);
    printf("[%-8s] [%6.1f]\n", "Bo", 79.9);
    printf("[%-8s] [%6.1f]\n", "Marguerite", 101.2);
    return 0;
}
```

```output
[Bo] [79.9]
[      Bo] [  79.9]
[Bo      ] [  79.9]
[Marguerite] [ 101.2]
```

`%8s` fills up with spaces on the left until there are 8 characters. A `-` moves the text to the left and fills up on
the right. In `%6.1f` the 6 is the whole width, point included. If something is longer than its width, nothing is cut
off, and the line sticks out. Words go to the left and numbers to the right, so that the digits stand under each other.

The brackets are a trick for finding out where the spaces are. Take them out when it looks right.

## Put together

After the last runner, press Ctrl+D on an empty line. It ends the input, as in the lesson on loops:

```c run
#include <stdbool.h>
#include <stdio.h>

#define LAPS 3
#define MAX_RUNNERS 40

struct runner {
    char name[20];
    double laps[LAPS];
};

bool read_runner(struct runner runners[], int index) {
    if (scanf("%19s", runners[index].name) != 1) {
        return false;
    }
    for (int i = 0; i < LAPS; i++) {
        if (scanf("%lf", &runners[index].laps[i]) != 1) {
            return false;
        }
    }
    return true;
}

double fastest_lap(struct runner r) {
    double fastest = r.laps[0];
    for (int i = 1; i < LAPS; i++) {
        if (r.laps[i] < fastest) {
            fastest = r.laps[i];
        }
    }
    return fastest;
}

int main(void) {
    struct runner runners[MAX_RUNNERS];
    int count = 0;
    while (count < MAX_RUNNERS && read_runner(runners, count)) {
        count++;
    }
    if (count == 0) {
        printf("Nobody ran\n");
        return 0;
    }

    int best = 0;
    for (int i = 0; i < count; i++) {
        printf("%-12s%6.1f\n", runners[i].name, fastest_lap(runners[i]));
        if (fastest_lap(runners[i]) < fastest_lap(runners[best])) {
            best = i;
        }
    }
    printf("Fastest: %s\n", runners[best].name);
    return 0;
}
```

```input
Lena 71.5 70.2 73.0
Bo 80.1 79.9 84.4
```

```output
Lena          70.2
Bo            79.9
Fastest: Lena
```

`main` reads like the list of jobs. That is what you are aiming for.

## Try to break it

A program that works for your example is half done. Now be the person who wants it to fail. What if there is no runner
at all? What if there is one? What if two are equally fast? What if the club grows?

Suppose somebody forgets the check for a full array. This program has room for two. Try to give it three:

```c crash
#include <stdio.h>

struct runner {
    char name[20];
    double best;
};

int main(void) {
    struct runner runners[2];
    int count = 0;
    while (scanf("%19s %lf", runners[count].name,
                 &runners[count].best) == 2) {
        count++;
    }
    printf("%d runners\n", count);
    return 0;
}
```

```input
Lena 70.2
Bo 79.9
Ida 75.5
```

```
main.c:12:26: runtime error: index 2 out of bounds for type 'runner [2]'
```

You could not even type the third. After two runners, the next attempt to read already asks for box 2, and there is none.
The club would have used this program for years, until a second member joined. So check `count < MAX` before you read,
never after.

The empty list has its own trap. The average of nothing is a division by zero. With `double` values the program does not
stop. It prints `nan`, short for "not a number", or `-nan`. When you see that in your output, look for a count that is
0.

## Now yours

The task is in the exercise of this lesson. Go the same way: copy the example output onto paper, write the struct, list
the jobs, make stubs that run, then fill them in one at a time. Check after every one. Reading first, because without
data you cannot test anything else.

You will get stuck somewhere. Use the last lesson: a small case, what you expect, what you see.

## Remember

- Begin with the output, then the data, then a list of jobs with names.
- Have a program that runs from the first minutes on, and fill in one stub at a time.
- `%-12s` for words, `%6.1f` for numbers: the first number is the width.
- Check whether the array is full before reading into it.
- Try nothing, one, two equal ones, and as many as fit.
