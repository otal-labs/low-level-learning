# Errors

Half of a serious C program deals with things that go wrong. The memory runs out, a file is missing, the user types a
letter where a number belongs. C has no exceptions and no other help. There is only what a function returns, and the
discipline to look at it. With a few habits that is enough, and without them the code becomes a thicket.

## Say which error it was

So far, your functions have returned 0 or `NULL` for "it did not work". That is enough when there is one reason. When
there are several, the caller wants to know which, because it may do something different for each. An `enum` gives the
reasons names:

```c run
#include <stdio.h>
#include <stdlib.h>

enum status { OK, NOT_A_NUMBER, TOO_SMALL, TOO_LARGE };

const char *status_text(enum status s) {
    switch (s) {
    case OK:
        return "all is well";
    case NOT_A_NUMBER:
        return "this is not a number";
    case TOO_SMALL:
        return "the number is too small";
    case TOO_LARGE:
        return "the number is too large";
    }
    return "unknown";
}

// Reads a percentage from text. Changes *percent only when it returns OK.
enum status parse_percent(const char *text, int *percent) {
    char *end;
    long value = strtol(text, &end, 10);
    if (end == text || *end != '\0') {
        return NOT_A_NUMBER;
    }
    if (value < 0) {
        return TOO_SMALL;
    }
    if (value > 100) {
        return TOO_LARGE;
    }
    *percent = value;
    return OK;
}

int main(void) {
    const char *inputs[] = {"80", "12x", "", "250", "-1"};
    for (int i = 0; i < 5; i++) {
        int percent = 0;
        enum status s = parse_percent(inputs[i], &percent);
        printf("'%s': %s, %d\n", inputs[i], status_text(s), percent);
    }
    return 0;
}
```

```output
'80': all is well, 80
'12x': this is not a number, 0
'': this is not a number, 0
'250': the number is too large, 0
'-1': the number is too small, 0
```

- `OK` is the first name, so its value is 0, and `if (status)` means "something went wrong".
- The result goes through a pointer, because the return value is taken by the status.
- The comment promises that `*percent` is untouched after an error. A caller can rely on the old value.
- The `switch` has no `default`. If somebody adds a fifth reason and forgets its text, the compiler warns.

`strtol` turns text into a number, and does it better than `atoi`, which returns 0 for rubbish. The 10 says that the
number is decimal. It gets the address of `end` and stores there where it stopped reading. If that is the beginning,
there was no number. If it is not at the final zero, something follows the number.

## Early returns, and what they forget

Checking first and leaving at once keeps a function flat. But as soon as it owns something, each `return` has to give
that back. Which one is wrong here?

```c crash mac=run
#include <stdio.h>
#include <stdlib.h>

int mirror(int count) {
    int *front = malloc(count * sizeof *front);
    if (front == NULL) {
        return 0;
    }
    int *back = malloc(count * sizeof *back);
    if (back == NULL) {
        free(front);
        return 0;
    }
    for (int i = 0; i < count; i++) {
        front[i] = i * i;
    }
    if (front[count - 1] > 50) {
        free(back);
        return 0;
    }
    for (int i = 0; i < count; i++) {
        back[i] = front[count - 1 - i];
    }
    printf("%d\n", back[0]);
    free(back);
    free(front);
    return 1;
}

int main(void) {
    printf("%d\n", mirror(5));
    printf("%d\n", mirror(9));
    return 0;
}
```

```
ERROR: LeakSanitizer: detected memory leaks
Direct leak of 36 byte(s) in 1 object(s) allocated from:
  #1 0x… in mirror main.c:5
```

<!-- mac: this program ends without a report. Apple's compiler does not look for memory that was never freed, and a check that passes does not mean that all of it was. -->

The third exit forgets `front`. You could repair that line. But the next person who adds a check has to know the whole
list of what is open at this point, and with four resources the list gets long. The first call was fine, too. Paths for
errors are hardly ever tested, so mistakes in them stay for years.

## One door

Here `goto` has its one good use. Put the cleaning up at the end, once, and let every error jump there:

```c run
#include <stdio.h>
#include <stdlib.h>

int mirror(int count) {
    int ok = 0;
    int *front = NULL;
    int *back = NULL;

    front = malloc(count * sizeof *front);
    if (front == NULL) {
        goto cleanup;
    }
    back = malloc(count * sizeof *back);
    if (back == NULL) {
        goto cleanup;
    }
    for (int i = 0; i < count; i++) {
        front[i] = i * i;
    }
    if (front[count - 1] > 50) {
        goto cleanup;
    }
    for (int i = 0; i < count; i++) {
        back[i] = front[count - 1 - i];
    }
    printf("%d\n", back[0]);
    ok = 1;

cleanup:
    free(back);
    free(front);
    return ok;
}

int main(void) {
    printf("%d\n", mirror(5));
    printf("%d\n", mirror(9));
    return 0;
}
```

```output
16
1
0
```

`cleanup:` is a **label**, a name for a place in the function, and `goto cleanup;` continues there. When all goes well,
the code runs into it by itself. So there is one exit for both cases.

Three things make it work:

1. All resources begin as `NULL`, at the top. `free(NULL)` does nothing, so the end needs no question about how far you
   got.
2. `ok` begins as failure and turns into success in the very last line before the label. Whoever forgets something
   reports an error too many, and not a success that is none.
3. The jumps only go forward, and only to the end.

For a file, the end says `if (f != NULL) { fclose(f); }`, because `fclose` does not accept `NULL`.

You may have heard that `goto` is forbidden. The warning is about jumps back and forth that nobody can follow. This
pattern is a different thing, and you will find it all over the source of Linux. If a function has one resource and two
exits, you do not need it.

There is another way without any `goto`: one function opens and closes, and calls a second one that does the work and
may return wherever it likes.

## Who reports?

A function deep inside your program finds that a line is broken. Should it print a message? Probably not. It does not
know whether anybody wants to read one, or in which language. Perhaps the caller tries a second file and all is well.

So divide the work. **The function that finds the error returns it. The function that knows what the user wanted reports
it.** Often that is `main`. On the way up, each level can add what it knows: the line number, then the name of the file.
The best messages say what was tried, with what, and why it failed:

```
cannot load "tuesday.csv": line 14: "abc" is not a number
```

Messages for people go to `stderr` and not to `stdout`:

```c
fprintf(stderr, "cannot load \"%s\": line %d: %s\n", path, line,
    status_text(s));
```

Both show up in your terminal. But when somebody sends the output of your program into a file or another program, only
`stdout` goes there. The message still reaches their eyes, and does not end up between the data. And let `main` return
something other than 0 after an error. That is how scripts, `make` and test systems find out.

## Errors and mistakes

A missing file is an **error**: it happens in a correct program, and you handle it. An index of -1 inside your own code
is a **mistake**: no correct program has it. Do not return a status for that. Stop, loudly, with `assert`, so that it is
found while you are still working on it. If you treat mistakes as errors, they are hidden, politely, until somebody else
finds them.

## Remember

- An `enum` with `OK` as 0 tells the caller what went wrong. The result goes through a pointer.
- Say what a function leaves unchanged when it fails.
- Several resources: begin with `NULL`, `goto cleanup`, one exit.
- Return errors where they are found. Report them where the purpose is known, on `stderr`.
- `assert` is for mistakes in the program, not for bad input.
