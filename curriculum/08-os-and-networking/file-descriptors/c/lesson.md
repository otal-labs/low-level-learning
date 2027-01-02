# File descriptors

You know `fopen`, `fprintf` and `fclose`. They are made of something simpler. The operating system itself knows no
`FILE`. It knows small numbers, and four functions: open, read, write, close. Everything that a program exchanges with
the world goes through them: files, the terminal, pipes to other programs, and connections to the other side of the
earth. Learn them once, and the rest of this stage is variations.

<!-- windows: the system has other functions for this. What you run here is built with Cygwin, a library that came with the app and has those of Unix. Nothing looks for mistakes with memory in such a program. -->

## A number for an open file

```c run
#include <fcntl.h>
#include <stdio.h>
#include <unistd.h>

int main(void) {
    int out = open("note.txt", O_WRONLY | O_CREAT | O_TRUNC, 0644);
    if (out == -1) {
        perror("note.txt");
        return 1;
    }
    printf("the number is %d\n", out);
    if (write(out, "milk\nbread\n", 11) != 11) {
        perror("write");
    }
    close(out);

    int in = open("note.txt", O_RDONLY);
    char buffer[100];
    ssize_t count = read(in, buffer, sizeof buffer);
    printf("read %zd bytes\n", count);
    close(in);
    return 0;
}
```

```output mac=other
the number is 3
read 11 bytes
```

<!-- mac: now and then it is 4, when something of the system has taken 3 before your program begins. -->

The number is a **file descriptor**. It is an index into a table that the system keeps for your process. `open` always
takes the smallest free one. Why 3? Because three are in use when your program starts:

| Number | Name | Usually |
| --- | --- | --- |
| 0 | standard input | the keyboard |
| 1 | standard output | the terminal |
| 2 | standard error | the terminal too |

The second argument of `open` is a set of flags, joined with `|`, like the bits you know. `O_CREAT` creates the file
if it is not there, `O_TRUNC` empties it if it is, `O_APPEND` writes at the end. `fopen` with `"w"` uses just the
three flags of this program. With `O_CREAT` you need a third argument, the permissions, in base 8: `0644` lets you
read and write, and others read. If you forget it, the file gets whatever was lying around.

All of these functions return -1 if they fail and set `errno`, so `perror` tells you why.

## Bytes, and how many

`write(fd, address, count)` and `read(fd, address, size)` move bytes. There are no lines, no formats and no ending
zero. What `read` puts into the buffer is **no string**. If you want to print it with `%s`, you must add the zero
yourself, and have room for it.

The return value is the important part:

- greater than 0: so many bytes were moved
- 0, from `read`: the end. There is nothing more to read
- -1: an error

And now the sentence that most network bugs come from: **`read` and `write` may move fewer bytes than you asked for.**
That is no error. You ask for 4096, and get 700, because at this moment there are only 700. From a file on the disk
you nearly always get all of it, so a wrong program works for years. Then somebody connects it to a pipe or a network.

So a read of everything is always a loop:

```c run
#include <stdio.h>
#include <string.h>
#include <unistd.h>

// Writes everything, however many steps it takes. Returns 0, or -1 for an
// error.
static int write_all(int fd, const char *data, size_t size) {
    while (size > 0) {
        ssize_t written = write(fd, data, size);
        if (written == -1) {
            return -1;
        }
        data += written;
        size -= (size_t)written;
    }
    return 0;
}

int main(void) {
    char buffer[8];
    ssize_t count = 0;
    int reads = 0;
    while ((count = read(STDIN_FILENO, buffer, sizeof buffer)) > 0) {
        reads++;
        if (write_all(STDOUT_FILENO, buffer, (size_t)count) == -1) {
            perror("write");
            return 1;
        }
    }
    if (count == -1) {
        perror("read");
        return 1;
    }
    char report[40];
    int length = snprintf(report, sizeof report, "%d reads\n", reads);
    return write_all(STDOUT_FILENO, report, (size_t)length) == -1;
}
```

```input
one line, and another
```

```output
one line, and another
3 reads
```

`STDIN_FILENO` and `STDOUT_FILENO` are names for 0 and 1. 22 bytes went through a buffer of 8, in pieces of 8, 8 and
6. In the middle of `write_all`, `data` moves forward by what was written, and `size` shrinks. Look at that loop
closely. You will need it in every lesson from here on.

(In a terminal, `read` returns after each line, because the terminal hands over whole lines.)

## Why FILE exists

Each `read` and `write` is a **system call**: your program stops, the system takes over, does the work and comes back.
That takes hundreds of times longer than calling a function of your own. `printf` collects its text in a buffer and
calls `write` once for many lines. That is what a `FILE` is: a descriptor, a buffer and some notes. `fileno(stdout)`
is 1.

Never mix the two for the same file without care. This looks innocent:

```c run
#include <stdio.h>
#include <unistd.h>

int main(void) {
    printf("first\n");
    if (write(STDOUT_FILENO, "second\n", 7) != 7) {
        return 1;
    }
    return 0;
}
```

Run here, in a terminal, it prints them in order. With its output going into a file, `second` comes first. `printf`
only put its line into the buffer, and `write` went straight past it. Call `fflush(stdout)` in between.

## Sending output somewhere else

`ls > files.txt` writes the list into a file. `ls` does not know anything about it. It writes to number 1, as always.
The shell has changed what number 1 **is**. That is done with `dup2(from, to)`: make `to` mean the same as `from`.

```memory
{"steps": [
  {"title": "before", "areas": [
    {"cells": [{"label": "0", "to": "keyboard"}, {"label": "1", "to": "terminal"}, {"label": "2", "to": "terminal"}, {"label": "3", "to": "files.txt"}]},
    {"cells": [{"value": "keyboard"}, {"value": "terminal"}, {"value": "files.txt"}]}]},
  {"title": "after `dup2(3, 1)`", "areas": [
    {"cells": [{"label": "0", "to": "keyboard"}, {"label": "1", "to": "files.txt"}, {"label": "2", "to": "terminal"}, {"label": "3", "to": "files.txt"}]},
    {"cells": [{"value": "keyboard"}, {"value": "terminal"}, {"value": "files.txt"}]}]}
]}
```

The right moment is the gap between `fork` and `exec`. A new program keeps the table of its process:

```c run
#include <fcntl.h>
#include <stdio.h>
#include <sys/wait.h>
#include <unistd.h>

int main(void) {
    pid_t child = fork();
    if (child == -1) {
        perror("fork");
        return 1;
    }
    if (child == 0) {
        int out = open("sum.txt", O_WRONLY | O_CREAT | O_TRUNC, 0644);
        if (out == -1 || dup2(out, STDOUT_FILENO) == -1) {
            perror("sum.txt");
            _exit(1);
        }
        close(out);
        execlp("expr", "expr", "20", "+", "3", (char *)NULL);
        _exit(127);
    }
    waitpid(child, NULL, 0);

    FILE *in = fopen("sum.txt", "r");
    int sum = 0;
    if (in == NULL || fscanf(in, "%d", &sum) != 1) {
        printf("no sum\n");
        return 1;
    }
    fclose(in);
    printf("the file says %d\n", sum);
    return 0;
}
```

```output
the file says 23
```

(`execlp` is `execvp` with the arguments as a list.) `expr` printed 23 to its standard output, and it landed in the
file. After the `dup2`, number 3 is not needed any more, so it is closed.

Now you can read the strange `2>&1` from the shell: make 2 mean the same as 1. And you know why errors go to number 2:
they still appear on the screen when the results go into a file.

## Give them back

A process may have only so many open files, often 1024. A server that forgets `close` runs for two days and then
cannot open anything: `Too many open files`. Each `open` needs its `close`, like `malloc` and `free`. No sanitizer
reports it, but you can look: on Linux, `ls -l /proc/1234/fd` lists the open descriptors of process 1234.

## Remember

- A descriptor is a small number for something open. 0, 1 and 2 are input, output and errors.
- `read` returns how many bytes came, 0 at the end, -1 for an error. The bytes are no string.
- Fewer bytes than asked is normal. Read and write in a loop.
- `dup2(fd, 1)` between `fork` and `exec` sends a program's output elsewhere.
- Close what you open. Do not mix `printf` and `write` without `fflush`.
