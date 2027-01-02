# Project: a small shell

A shell looks like part of the computer. It is an ordinary program with a loop: read a line, start what it says, wait,
again. You have all the parts: `fork`, `execvp`, `waitpid`, `pipe` and `dup2`. This project puts them together. In the
end you will run real programs from your own shell, in the terminal of this app.

<!-- windows: the system has other functions for this. What you run here is built with Cygwin, a library that came with the app and has those of Unix. Nothing looks for mistakes with memory in such a program. -->

## The loop

```
┌─▶ read a line ─▶ cut it into words ─▶ is it built in? ── yes ─▶ do it ──┐
│                                             │ no                       │
│                                             ▼                          │
│                                      fork, exec, wait                  │
└────────────────────────────────────────────┴──────────────────────────┘
```

The words come from `strtok`, as in the job runner. A word is what stands between spaces. Real shells also know
quotes, `*` and variables. Each of those is a change of the **line** before anything is started, so it does not change
the rest.

## Why some commands are built in

Try this. A child changes its folder, as if `cd` were a program:

```c run
#include <stdio.h>
#include <string.h>
#include <sys/wait.h>
#include <unistd.h>

int main(void) {
    char before[1000];
    char after[1000];
    if (getcwd(before, sizeof before) == NULL) {
        return 1;
    }
    pid_t child = fork();
    if (child == -1) {
        perror("fork");
        return 1;
    }
    if (child == 0) {
        _exit(chdir("/") == -1);
    }
    waitpid(child, NULL, 0);
    if (getcwd(after, sizeof after) == NULL) {
        return 1;
    }
    printf("the shell has moved: %s\n",
        strcmp(before, after) == 0 ? "no" : "yes");
    return 0;
}
```

```output
the shell has moved: no
```

The folder in which a process works belongs to that process, like its variables. The child moved, and then it was
gone. So a shell has to call `chdir` **itself**. The same is true for `exit`: a child can only end itself. Everything
that changes the shell must happen inside of the shell. Everything else is a program.

## Two programs and a pipe

`printf "b\na\n" | sort` needs two children and one pipe. This is the sketch from the lesson about pipes, as code:

```c run
#include <stdio.h>
#include <stdlib.h>
#include <sys/wait.h>
#include <unistd.h>

// Starts a program with its input and output at the two descriptors. unused
// is a descriptor that it must not keep.
static pid_t start(char *words[], int in, int out, int unused) {
    pid_t child = fork();
    if (child == -1) {
        perror("fork");
        exit(1);
    }
    if (child == 0) {
        if (in != STDIN_FILENO) {
            dup2(in, STDIN_FILENO);
            close(in);
        }
        if (out != STDOUT_FILENO) {
            dup2(out, STDOUT_FILENO);
            close(out);
        }
        if (unused != -1) {
            close(unused);
        }
        execvp(words[0], words);
        perror(words[0]);
        _exit(127);
    }
    return child;
}

int main(void) {
    char *left[] = {"printf", "pear\\napple\\nfig\\n", NULL};
    char *right[] = {"sort", NULL};
    int ends[2];
    if (pipe(ends) == -1) {
        perror("pipe");
        return 1;
    }
    pid_t writer = start(left, STDIN_FILENO, ends[1], ends[0]);
    pid_t reader = start(right, ends[0], STDOUT_FILENO, ends[1]);
    close(ends[0]);
    close(ends[1]);
    waitpid(writer, NULL, 0);
    waitpid(reader, NULL, 0);
    return 0;
}
```

```output
apple
fig
pear
```

Look at three things.

**Who has which end?** The writer gets `ends[1]` as its output and closes `ends[0]`. The reader has it the other way
round. The parent closes both. If you comment out the parent's `close(ends[1])`, the program hangs: `sort` waits for
the end of its input, and as long as anybody could still write, there is no end.

**Both run at the same time.** The first is not finished when the second starts. Therefore a pipeline can work on more
data than fits into memory, and nothing is waiting on the disk in between.

**Wait at the very end.** Start both, close, then wait. If you waited for the writer first and it had more to say than
the pipe can hold, it would never end.

`start` with `STDIN_FILENO`, `STDOUT_FILENO` and `-1` is a plain command without a pipe. So one function does both
cases. That is the reason for its odd list of parameters.

## What a shell remembers

Every program ends with a number, and the shell keeps the last one. In `bash` you see it with `echo $?`. In yours
there will be a built-in command `status`. For a pipeline, the number of the **last** program counts. A program that
was killed by a signal gets 128 plus the number of the signal, and one that was not found gets 127.

## Ctrl and C

Press Ctrl and C while a program runs in your shell, and both are gone. The terminal sends `SIGINT` to all processes
in the foreground, and the shell is one of them. A shell ignores the signal for itself, and has to undo that in the
child, **before** `exec`, because an ignored signal stays ignored in the new program:

```c
signal(SIGINT, SIG_IGN);     // in the shell, once at the start
...
signal(SIGINT, SIG_DFL);     // in the child, before execvp
```

For ignoring and undoing, the simple `signal` function is good enough. This part is not tested in the exercise. Build
it in when the rest works, and try it with `sleep 30`.

## An order to build it

Do not write everything and then try it. After each step you have something that runs.

1. The loop, the words and a plain command. Try `echo hello`, and an empty line.
2. Keep the status, and add `status`. Try `false`, and a program that does not exist.
3. `exit`, then `cd`.
4. The pipe. First find the `|` among the words and put `NULL` in its place. Then the words before it are one command
   and the words behind it are another, in the same array. Try `seq 5 | tail -2`.

If it hangs, count the open ends of the pipe. If something is printed twice or in the wrong order, think of the buffer
before the `fork`.

## Where this leads

More than one pipe is the same thing in a loop: the reading end of one pipe is the input of the next command. `> file`
is an `open` and a `dup2` in the child. A `&` at the end means "do not wait". If you want to see how an operating
system looks from the inside, where `fork` and `pipe` are written, the teaching system xv6 and the book *Operating
Systems: Three Easy Pieces* are the way to go on. Both are free, and you find them among the optional tracks.

## Remember

- A shell is a loop: read, cut, built in or `fork` and `exec`, wait.
- What changes the shell itself must be built in: `cd` and `exit`.
- A pipeline: both children start, the parent closes both ends, then it waits for both.
- The status of a pipeline is the status of its last program. 127 is not found, 128 + N is killed by signal N.
- An ignored signal stays ignored after `exec`.
