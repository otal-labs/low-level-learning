# Reading input

So far every value was written into the program. To print something else you had to change the code and compile again. A
program becomes useful when the person who runs it can give it values, and that person will also type things you did not
expect. You need both halves: reading, and noticing when reading failed.

Run this one, type a number and press Enter.

```c run
#include <stdio.h>

int main(void) {
    int floor = 0;
    printf("Which floor? ");
    scanf("%d", &floor);
    printf("Going to floor %d\n", floor);
    return 0;
}
```

```input
7
```

```output
Which floor? Going to floor 7
```

The number after the question is yours: the screen shows what you type, too. The program itself printed only the question
and the last line. In the exercises that difference counts, because the checks look only at what your program prints.

## What `scanf` does

`scanf` is the partner of `printf`. You give it a pattern, and it reads from the keyboard. `%d` means here: expect a
whole number. When your program reaches this line it stops and waits. It goes on when you press Enter.

The text in the first `printf` is a **prompt**. It tells the person what to type. It has no `\n`, so the typing appears
on the same line. Without a prompt the program just stands still, and people believe it is broken.

## Why the `&`

`printf` got `floor`, and `scanf` got `&floor`. The difference matters.

When you write `floor`, C looks into the box and hands over the value. That is all `printf` needs. But `scanf` has
to *fill* the box. The value in it, 0, is no use. It has to know **where** the box is, and `&floor` says exactly
that: the place of `floor` in memory.

```
floor    the value in the box     "it holds 0"
&floor   where the box is         "it stands here, put the number in"
```

Think of a delivery. Telling the driver what is in your letterbox does not help. They need the address.

What if you forget it? Run this and type a number.

```c crash
#include <stdio.h>

int main(void) {
    int floor = 0;
    scanf("%d", floor);
    printf("Going to floor %d\n", floor);
    return 0;
}
```

```input
7
```

The program is stopped, and the report is long. You need two things from it. The marked line in the code says **where**:
at the `scanf`. And if you scroll the report up to its first line, the compiler says **why**. It had warned you before
the program even started:

```
main.c:5:13: warning: format '%d' expects argument of type 'int *', but argument 2 has type 'int'
```

`int *` means "the place of an int". Read the line as "you forgot the `&`".

The rest is what came of it. `scanf` took the value 0 for a place in memory and tried to write there. That place is not
the program's, so **AddressSanitizer** stopped it, a guard that this app builds into every program. Its last line asks
about a **pointer**. That is a variable that holds a place in memory, and a later stage is all about them.

## Reading more than one thing

A pattern can have several gaps. How do you think the numbers must be typed: with a space, or on lines of their own?

```c run
#include <stdio.h>

int main(void) {
    int row = 0;
    int seat = 0;
    printf("Row and seat: ");
    scanf("%d %d", &row, &seat);
    printf("Row %d, seat %d\n", row, seat);
    return 0;
}
```

```input
12
4
```

```output
Row and seat: Row 12, seat 4
```

Both work. Before a number `scanf` skips spaces, tabs and ends of lines, as many as there are.

The type of the gap has to fit the box. For a `double` it is `%lf`, with an l. This is a trap, because `printf` prints a
`double` with `%f`. The l stands for "long": `scanf` has to know how many bytes to fill, and there is a
shorter type with a decimal point as well.

## What if they type nonsense?

You ask for a number, and somebody types `ground`. `scanf` finds no digits, so it stops and leaves your variable alone.
Your program goes on with whatever was in the box and never knows. Unless you ask.

`scanf` hands a number back: how many gaps it managed to fill. Until now we ignored it. You can keep it in a variable
like any other value:

```c run
#include <stdio.h>

int main(void) {
    int row = 0;
    int seat = 0;
    int filled = scanf("%d %d", &row, &seat);
    printf("%d filled, row %d, seat %d\n", filled, row, seat);
    return 0;
}
```

```input
12 window
```

```output
1 filled, row 12, seat 0
```

One gap was filled. The second met the letter w and gave up. The word `window` was not read. It is still waiting, and
the next `scanf` would meet the same w.

Now the program can act on it. You need one new thing for that: `if`. The instructions in its braces run only when the
condition in the parentheses is true. `!=` means "is not equal to". The lesson after next is all about conditions, and
this one shape is enough until then:

```c run
#include <stdio.h>

int main(void) {
    double metres = 0;
    printf("Length in metres: ");
    if (scanf("%lf", &metres) != 1) {
        printf("That is not a number.\n");
        return 1;
    }
    printf("You entered %.2f m\n", metres);
    return 0;
}
```

```input
2.4
```

```output
Length in metres: You entered 2.40 m
```

One gap, so we want a 1 back. If it is anything else, the program says so and leaves. `return` ends `main` at once, and
nothing below it runs. The 1 tells whoever started the program that something went wrong, the way 0 says that all went
well. Run it again and type `two`.

## Half a number

Type `3.9` into the first program of this lesson and it goes to floor 3. `%d` reads digits, meets the point, and is
content with what it has. The `.9` stays behind for the next read. `scanf` reported success, and from its side that is
true. It never looks at a line as a whole, only at the next characters.

The same habit surprises people who read a single character after a number. The Enter you pressed is a character too,
and `%c` takes it. Put a space in front, as in `scanf(" %c", &answer)`. It means: first skip spaces and line ends.

## Remember

- `scanf("%d", &x)` reads into `x`. The `&` says where the box is.
- `%d` for `int`, `%lf` for `double`, `" %c"` with a space in front for `char`.
- `scanf` hands back how many values it read. Compare that with how many you wanted.
- What could not be read is still waiting for the next read.
- `return 1;` in `main` ends the program and reports a failure.
