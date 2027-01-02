# Pipes

A child has its own memory. It can calculate something wonderful, and the parent will never see it. The exit code is
one small number, and a file on the disk would need a name, cleaning up, and a way to know when it is complete. For
two processes that run at the same time there is something better: a **pipe**. One end takes bytes in, at the other
end they come out in the same order.

<!-- windows: the system has other functions for this. What you run here is built with Cygwin, a library that came with the app and has those of Unix. Nothing looks for mistakes with memory in such a program. -->

## Two descriptors

```c run
#include <stdio.h>
#include <string.h>
#include <sys/wait.h>
#include <unistd.h>

int main(void) {
    int ends[2];
    if (pipe(ends) == -1) {
        perror("pipe");
        return 1;
    }
    pid_t child = fork();
    if (child == -1) {
        perror("fork");
        return 1;
    }
    if (child == 0) {
        close(ends[0]);
        const char *news = "the bread is ready";
        ssize_t written = write(ends[1], news, strlen(news));
        _exit(written == -1);
    }
    close(ends[1]);

    char buffer[100];
    ssize_t count = read(ends[0], buffer, sizeof buffer - 1);
    if (count == -1) {
        perror("read");
        return 1;
    }
    buffer[count] = '\0';
    printf("the child says: %s\n", buffer);
    close(ends[0]);
    waitpid(child, NULL, 0);
    return 0;
}
```

```output
the child says: the bread is ready
```

`pipe` fills an array with two descriptors: `ends[0]` for reading and `ends[1]` for writing. (Think of 0 as input and
1 as output, as always.) The pipe itself is a small buffer in the system, 64 kilobytes on Linux.

The order matters: first `pipe`, then `fork`. The child gets a copy of the table of descriptors, so both processes
have both ends. Then each closes the end that it does not use:

```
after pipe and fork                      after the closes

parent  reads ends[0] ◀─┐                parent  ends[0] ◀──┐
        writes ends[1] ─┤                                   │ pipe
                        │ pipe                              │
child   reads ends[0] ◀─┤                child   ends[1] ───┘
        writes ends[1] ─┘
```

Note that `read` waits. The parent may come to its `read` long before the child has written anything. It sleeps until
there is something. Two processes that exchange data through a pipe need no other signal to wait for each other.

## The end of a pipe

A file has an end. When does a pipe end? When **nobody can write to it any more**, that is, when the last copy of the
writing end has been closed. Then `read` returns 0.

This makes the closing a matter of life and death. Suppose the parent reads until the end, and has forgotten
`close(ends[1])`:

```c
char buffer[100];
while (read(ends[0], buffer, sizeof buffer) > 0) {   // never returns 0
}
```

The child writes, closes and ends. The parent goes on reading and waits for the end. But one writing end is still
open: its own. It waits for itself, forever. There is no message and no crash. The program just hangs, and this is the
most common mistake with pipes. If a program with pipes hangs, count the open writing ends.

The other direction is less friendly. If you write to a pipe that **nobody reads any more**, the system sends your
process a signal, `SIGPIPE`, which kills it. That is why `yes | head -1` stops, although `yes` prints forever. The
next lesson is about signals.

## Reading everything

More than one `write`, and a pipe is a stream like any other: the borders between the writes are gone. Two writes may
arrive in one read, and one write in two reads. So loop until 0, as you do for files:

```c run
#include <stdio.h>
#include <sys/wait.h>
#include <unistd.h>

int main(void) {
    int ends[2];
    if (pipe(ends) == -1) {
        perror("pipe");
        return 1;
    }
    pid_t child = fork();
    if (child == -1) {
        perror("fork");
        return 1;
    }
    if (child == 0) {
        close(ends[0]);
        dup2(ends[1], STDOUT_FILENO);
        close(ends[1]);
        execlp("seq", "seq", "1", "1000", (char *)NULL);
        _exit(127);
    }
    close(ends[1]);

    char buffer[256];
    ssize_t count = 0;
    long bytes = 0;
    long lines = 0;
    while ((count = read(ends[0], buffer, sizeof buffer)) > 0) {
        bytes += count;
        for (ssize_t i = 0; i < count; i++) {
            lines += buffer[i] == '\n';
        }
    }
    close(ends[0]);
    waitpid(child, NULL, 0);
    printf("%ld lines, %ld bytes\n", lines, bytes);
    return 0;
}
```

```output
1000 lines, 3893 bytes
```

Here the pipe meets the last lesson. The child makes its standard output the writing end, and then becomes `seq`, a
program that prints numbers. `seq` has no idea that somebody is listening. This is how an editor gets the messages of
the compiler.

Why does the child close `ends[1]` after the `dup2`? Number 1 is now a second copy of the same end. Both would be
closed anyway when `seq` ends. But a program that started children of its own would pass the extra copy on to them,
and then somebody would hold the pipe open without knowing it.

If you prefer lines and `fgets`, `fdopen(ends[0], "r")` makes a `FILE *` out of a descriptor. `fclose` then closes
both.

## First read, then wait

Predict what is wrong here:

```c
waitpid(child, NULL, 0);
while ((count = read(ends[0], buffer, sizeof buffer)) > 0) {
    ...
}
```

With ten lines it works. With a hundred thousand it hangs. The pipe holds 64 kilobytes. When it is full, `write` waits
until somebody reads. The child waits for the parent to read, and the parent waits for the child to end. Two that wait
for each other are in a **deadlock**. So: read until the end first, then `waitpid`.

The same happens when you talk with a program in both directions, with two pipes: you write a lot into the first,
while it is stuck writing into the second. Send little, or read and write in turns, or let one side go through a file.

## Two programs, one pipe

`seq 1000 | tail -2` in a shell: two children, one pipe between them, and a parent that only starts them.

```
         ┌──▶ child 1: dup2(ends[1], 1), becomes seq
parent ──┤                        │ pipe
         └──▶ child 2: dup2(ends[0], 0), becomes tail
```

The parent closes **both** ends, since it uses neither, and only then waits for the two. If it forgets, `tail` never
sees the end of its input. You will build that in the project of this stage.

## Remember

- `pipe(ends)` before `fork`. `ends[0]` reads, `ends[1]` writes.
- Everybody closes the ends that they do not use, at once. A forgotten writing end means that the reader waits
  forever.
- `read` returns 0 when the last writing end is closed. Borders between writes do not survive.
- First read everything, then `waitpid`.
- `dup2` an end to 0 or 1, and any program can take part without knowing it.
