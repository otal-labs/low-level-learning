# Your first program

A computer follows instructions, and only the ones it is given. A program is a list of them, written down in a file.
C is a language for writing that list. It is small, it is old, and almost everything you use today stands on something
written in it.

Here is a whole program. Press **Run**.

```c run
#include <stdio.h>

int main(void) {
    printf("Hello, world\n");
    return 0;
}
```

```output
Hello, world
```

It prints one line of text. Every part of the file has a job, so go through it slowly.

## What each part does

`int main(void) { ... }` is a **function**: a group of instructions with a name. This one is called `main`, and the name
matters. When a C program starts, it starts at `main`. The instructions between `{` and `}` run from top to bottom, one
after the other. What `int` and `(void)` mean comes in the lesson on functions. Until then, copy them.

`printf("Hello, world\n");` is an instruction. `printf` is another function, one that somebody else wrote. Writing its
name with parentheses after it **calls** it, which means "go and do that now". What stands inside the parentheses is
what you hand to it. Here it is a piece of text, and text always stands between double quotes.

The semicolon ends the instruction, the way a full stop ends a sentence.

`#include <stdio.h>` tells the compiler about functions for input and output, `printf` among them. Without this line
your program would use a name nobody has introduced.

`return 0;` ends `main` and hands a number back to whoever started the program. Zero means that all went well.

## The strange `\n`

You did not see a `\n` on the screen. Inside quotes, a backslash and the letter after it stand together for one
special character. `\n` is the end of a line. It is what the Enter key makes.

Before you run the next program, predict how many lines it prints.

```c run
#include <stdio.h>

int main(void) {
    printf("one ");
    printf("two\n");
    printf("three\nfour\n");
    return 0;
}
```

```output
one two
three
four
```

Run it now, and count the lines before you read on.

There are three calls and three lines, but they do not match up. The first call has no `\n`, so the second goes on
in the same line. The third has two, so it makes two lines. `printf` prints what you give it and adds nothing.

The row of numbers under the title of each lesson is the title once more, the way a computer keeps text: one number for
each letter. You can read past it for now. The lesson “Text” comes back to it.

## From text to a program

The processor in your computer cannot read C. It reads numbers that stand for very small steps: load this, add that,
jump there. A **compiler** translates your file into those numbers and writes them into a second file, the
**executable**.

```
main.c   ──  compiler  ──▶   app   ──  you start it  ──▶   Hello, world
your text                    numbers for the processor
```

So there are two moments. First the program is **compiled**. Then it **runs**. The Run button does both, quickly enough
that it looks like one step. In a terminal you would type them yourself:

```
gcc main.c -o app
./app
```

Keeping the two apart helps you find mistakes, because they show up at different moments.

## Your first error

The program below has one mistake. Run it anyway.

```c fails
#include <stdio.h>

int main(void) {
    printf("Hello, world\n")
    return 0;
}
```

Nothing is printed, because the program never ran. The compiler could not translate it, and says so:

```
main.c:4:29: error: expected ';' before 'return'
```

Read it from the left. The file is `main.c`. The place is line 4, character 29. The message says what was missing: a
`;`. Notice where it points. The semicolon belongs at the end of line 4, but the compiler only noticed when it met
`return` in the line after it. When a message makes no sense for the line it names, look at the line before.

You will see many errors. They are not a sign that you are bad at this. A person who has written C for twenty years
reads them every day, and does what you do: read the first one, fix it, and compile again. Always begin with the first,
since the others are often caused by it.

## Notes to yourself

Text after `//` is a **comment**. The compiler skips it up to the end of the line. It is there for people.

```c run
#include <stdio.h>

int main(void) {
    // The greeting comes first, so the user knows the program started.
    printf("Ready\n");
    return 0;
}
```

```output
Ready
```

## Remember

- A program starts at `main` and runs from top to bottom.
- `printf` prints exactly what you give it. `\n` ends a line.
- Instructions end with `;`.
- First the compiler translates, then the program runs. A compile error means that it never ran.
- Read the first error first: file, line, message.
