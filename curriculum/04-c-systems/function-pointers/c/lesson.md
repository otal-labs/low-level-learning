# Function pointers

`qsort` can sort anything: numbers, names, tickets. The people who wrote it had never seen your struct. So how does it
know which of two tickets comes first? You tell it, by handing it a function. This lesson looks at how a function can be
handed over at all, and at what else you can build with that.

## A function has an address too

The instructions of your program are in memory, like everything else. The address of a function is the place where its
instructions begin. A variable that holds such an address is a **function pointer**, and you can call through it.

```c run
#include <stdio.h>

int with_tax(int cents) {
    return cents + cents / 5;
}

int with_discount(int cents) {
    return cents - cents / 10;
}

int main(void) {
    int (*rule)(int) = with_tax;
    printf("%d\n", rule(1000));
    rule = with_discount;
    printf("%d\n", rule(1000));
    return 0;
}
```

```output
1200
900
```

The declaration is the hard part. Read `int (*rule)(int)` from the inside: `rule` is a pointer (`*rule`) to something
that you call with an `int` (`(int)`), and that returns an `int`. The parentheses around `*rule` are needed. Without
them, `int *rule(int)` declares a function that returns an `int *`.

A function's name without parentheses is its address, in the same way as an array's name is the address of its first
element. `with_tax` is the address. `with_tax(1000)` is a call.

The type has to fit. Without the cast in the next program, GCC 13 warns about an `incompatible pointer type`, and newer
versions refuse the program. With the cast the program is built, and the mistake is still in it:

```c crash
#include <assert.h>

double half(double x) {
    return x / 2;
}

int main(void) {
    int (*rule)(int) = (int (*)(int))half;
    int result = rule(10);
    assert(result == 5);
    return 0;
}
```

```
main.c:8:24: warning: cast between incompatible function types from 'double (*)(double)' to 'int (*)(int)' [-Wcast-function-type]
app: main.c:10: main: Assertion `result == 5' failed.
```

A cast only makes the compiler believe you. It does not change `half`. The call puts an `int` where whole numbers are handed
over, while `half` looks for its `double` in another place. What comes back is rubbish.

## Callbacks

A function that you hand over, so that somebody else calls it later, is a **callback**. It separates two questions:
*how* do I go through all elements, and *what* do I do with each? Write the first once, and answer the second as often
as you like.

```c run
#include <stdio.h>

int count_if(const int *values, int count, int (*wanted)(int)) {
    int found = 0;
    for (int i = 0; i < count; i++) {
        if (wanted(values[i])) {
            found++;
        }
    }
    return found;
}

int is_frost(int degrees) {
    return degrees < 0;
}

int is_hot(int degrees) {
    return degrees >= 30;
}

int main(void) {
    int week[7] = {-3, 1, 4, -1, 12, 31, 8};
    printf("%d frosty, %d hot\n", count_if(week, 7, is_frost),
        count_if(week, 7, is_hot));
    return 0;
}
```

```output
2 frosty, 1 hot
```

## qsort, once more

Now the declaration of `qsort` can be read:

```c
void qsort(void *base, size_t count, size_t size,
    int (*compare)(const void *, const void *));
```

It does not know the type of your elements. So it needs the address of the first, how many there are, and how large each
is. That is enough to find element `i` and to move it as raw bytes. To compare two of them it calls you, with the
addresses of both. They come as `const void *`, because it has no better type. You know the type, so you convert them.

```c run
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

struct parcel {
    const char *town;
    int grams;
};

// Heaviest first. Equal weights in the order of the towns.
int by_weight(const void *a, const void *b) {
    const struct parcel *left = a;
    const struct parcel *right = b;
    if (left->grams != right->grams) {
        return left->grams > right->grams ? -1 : 1;
    }
    return strcmp(left->town, right->town);
}

int main(void) {
    struct parcel van[] = {{"Leeds", 700}, {"Bath", 1200}, {"Derby", 700}};
    size_t count = sizeof van / sizeof van[0];
    qsort(van, count, sizeof van[0], by_weight);
    for (size_t i = 0; i < count; i++) {
        printf("%s %d\n", van[i].town, van[i].grams);
    }
    return 0;
}
```

```output
Bath 1200
Derby 700
Leeds 700
```

The answer is negative when the first belongs in front, positive when it belongs behind, and zero when it does not
matter. You will often see `return *left - *right;` for numbers. After the last lesson you can say what is wrong with
it: the subtraction can overflow, and then a large number seems smaller than a small one. Compare instead.

## Giving the callback something to work with

What if the limit is not fixed, and you want to count the days above a number that the user typed? `is_hot` gets only
the temperature. A global variable would work, badly. The usual answer in C is one more parameter: a `void *` which the
caller hands in and which is passed on to the callback untouched.

```c run
#include <stdio.h>

int count_if(const int *values, int count, int (*wanted)(int, void *),
        void *context) {
    int found = 0;
    for (int i = 0; i < count; i++) {
        if (wanted(values[i], context)) {
            found++;
        }
    }
    return found;
}

int is_above(int value, void *context) {
    const int *limit = context;
    return value > *limit;
}

int main(void) {
    int week[7] = {-3, 1, 4, -1, 12, 31, 8};
    int limit = 3;
    printf("%d days above %d\n", count_if(week, 7, is_above, &limit),
        limit);
    return 0;
}
```

```output
4 days above 3
```

`count_if` does not know what `context` is, and does not care. When you use a C library that calls you back, look for
this parameter. It is nearly always there, under names like `context`, `user_data` or `arg`. The compiler cannot check
that you convert it to the right type. That part is up to you.

## A table of functions

A long chain of `if` and `else if` that chooses a function can become data. Put names and functions side by side in an
array:

```c run
#include <stdio.h>
#include <string.h>

typedef double (*convert_fn)(double);

double to_miles(double km) {
    return km * 0.621371;
}

double to_fahrenheit(double celsius) {
    return celsius * 9 / 5 + 32;
}

struct conversion {
    const char *name;
    convert_fn convert;
};

static const struct conversion conversions[] = {
    {"miles", to_miles},
    {"fahrenheit", to_fahrenheit},
};

const struct conversion *find(const char *name) {
    for (size_t i = 0; i < sizeof conversions / sizeof conversions[0];
            i++) {
        if (strcmp(conversions[i].name, name) == 0) {
            return &conversions[i];
        }
    }
    return NULL;
}

int main(void) {
    const struct conversion *c = find("fahrenheit");
    if (c != NULL) {
        printf("%.1f\n", c->convert(20));
    }
    return 0;
}
```

```output
68.0
```

`typedef` gives a type a second name. `convert_fn` now means "pointer to a function that takes and returns a `double`",
so the hard declaration stands in one place only.

A new conversion is one function and one line in the table. `find` and `main` stay as they are, and a help text can go
through the same table, so it can never be out of date. You will find such tables in shells, in games and all through
the Linux kernel, where a struct full of function pointers describes what a file or a device can do.

A function pointer can be `NULL`, like any other pointer. Calling it ends the program. If an entry may be empty, test it
first.

## Remember

- `int (*f)(int)` is a pointer to a function. Use `typedef` when you need the type more than once.
- A callback separates how to go through things from what to do with them.
- `qsort` hands you two addresses. Convert them, compare, and do not subtract.
- `void *context` carries your own data to your callback.
- A table of names and functions replaces a chain of `if`s.
